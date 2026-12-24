package pin

import (
	"strings"
	"time"
)

// 끝난 일의 완료 기록(close), 추정 기한(due_guess), 비슷한 일(similar), 삭제 이유와 합치기다.
// upstream 의 apply.py, pinlib.py, derive.py 를 옮겼다.
//
// 결과 찾기 회차(via close, close_mark)와 위키 초안 완료 표시(wiki_mark)는 옮기지 않는다.
// 둘 다 운영자 기계의 예약 작업이 전제다(ADR 0113).

const (
	closeAskDays       = 7
	closeWeekCount     = 5
	closeQuestion      = "어떻게 끝났나요?"
	dueGuessReasonMax  = 40
	similarDoneDays    = 14
	similarSameReason  = "같은 근거 문장"
	wikiMarkOff        = "off"
	wikiMarkOn         = "on"
	closeStateNoted    = "noted"
	closeStateFound    = "found"
	closeStateAsk      = "ask"
	closeStateNone     = "none"
	closeStateSkip     = "skip"
	rejectReasonMerged = "merged"
)

var (
	dueGuessKeys  = []string{"date", "reason", "basis"}
	dueGuessBases = []string{"text", "size"}
	// deleteWhys는 삭제 이유다: 하지 않기로 함, 중복, 다른 담당자.
	deleteWhys = []string{"dropped", "dup", "other_owner"}
	// closeStateKeys는 close 칸에 state, date 말고 더 있는 칸이다.
	closeStateKeys = map[string][]string{
		closeStateNoted: {"note"}, closeStateFound: {"path", "quote", "by"},
		closeStateAsk: {}, closeStateNone: {}, closeStateSkip: {},
	}
	closeFoundBy = []string{"code", "model"}
)

// ---------------------------------------------------------------------------
// 설정과 판정
// ---------------------------------------------------------------------------

// closeSettings는 config.close_check 를 기본값까지 채운 값이다. 설정이 없으면(꺼짐) nil 이다.
//
// upstream 은 works 가 없으면 운영자의 프로젝트 셋을 쓴다. engram 은 그 위키의 모든 프로젝트다.
func closeSettings(cfg obj) obj {
	block := asObj(cfg["close_check"])
	if block == nil {
		return nil
	}
	works := block["works"]
	if works == nil {
		all := []any{}
		for _, w := range asList(cfg["works"]) {
			all = append(all, asObj(w)["id"])
		}
		works = all
	}
	askDays, ok := block["ask_days"]
	if !ok {
		askDays = closeAskDays
	}
	mark, ok := block["wiki_mark"]
	if !ok {
		mark = wikiMarkOff
	}
	return obj{"since": block["since"], "ask_days": askDays, "works": works, "wiki_mark": mark}
}

// doneRecord는 끝난 일의 완료 기록이 있는지 본다. close 칸이 있으면 그것만 보고(noted, found),
// 칸이 없는 옛 항목은 완료로 바꾸며 쓴 메시지를 읽는다. 진행 중에 남긴 메모는 완료 기록이 아니다.
func doneRecord(item obj) bool {
	if str(item["status"]) != "done" {
		return false
	}
	if c, ok := item["close"]; ok && c != nil {
		state := str(asObj(c)["state"])
		return state == closeStateNoted || state == closeStateFound
	}
	var last obj
	for _, c := range asList(item["changes"]) {
		co := asObj(c)
		if str(co["field"]) == "status" && str(co["to"]) == statusLabels["done"] {
			last = co
		}
	}
	return last != nil && truthy(last["note"])
}

func checkClose(v any) bool {
	c := asObj(v)
	if c == nil {
		return false
	}
	extra, ok := closeStateKeys[str(c["state"])]
	if !ok || !isDate(c["date"]) || !keysEqual(c, append([]string{"state", "date"}, extra...)) {
		return false
	}
	for _, k := range extra {
		if !isStr(c[k]) || strings.TrimSpace(str(c[k])) == "" {
			return false
		}
		if k == "by" && !contains(closeFoundBy, str(c[k])) {
			return false
		}
	}
	return true
}

// cleanDueGuess는 추정 기한 {date, reason, basis}를 정리한다. 형식이 틀리면 nil 이다.
func cleanDueGuess(raw any) obj {
	ro := asObj(raw)
	if ro == nil || !keysEqual(ro, dueGuessKeys) || !isDate(ro["date"]) || !contains(dueGuessBases, str(ro["basis"])) || !isStr(ro["reason"]) {
		return nil
	}
	reason := strings.TrimSpace(headRunes(normalizeSpace(str(ro["reason"])), dueGuessReasonMax))
	if reason == "" {
		return nil
	}
	return obj{"date": ro["date"], "reason": reason, "basis": ro["basis"]}
}

func setNoted(item, req obj, note string) {
	item["close"] = obj{"state": closeStateNoted, "date": dayOf(req), "note": note}
}

func isDeletingItem(item obj) bool {
	return str(asObj(item["reminder"])["write_pending"]) == "delete"
}

// ---------------------------------------------------------------------------
// 비슷한 일
// ---------------------------------------------------------------------------

// sameEvidenceItem은 같은 문서의 인용이 같거나 한쪽이 다른 쪽을 포함하는 다른 일이다.
// 대상은 열린 일과 similarDoneDays 일 안에 완료한 일이다. 여럿이면 인용이 완전히 같은 것,
// 열린 일, 번호가 앞선 것 순으로 하나를 고른다.
func (l *Ledger) sameEvidenceItem(itemID string, evidence []any, day string) string {
	type hit struct {
		partial, done bool
		id            string
	}
	less := func(a, b hit) bool {
		if a.partial != b.partial {
			return b.partial
		}
		if a.done != b.done {
			return b.done
		}
		return a.id < b.id
	}
	var best *hit
	for _, iid := range sortedKeys(l.items) {
		other := l.items[iid]
		done := str(other["status"]) == "done"
		if iid == itemID || isDeletingItem(other) || (done && daysInt(parseDate(day), str(other["closed_at"])) > similarDoneDays) {
			continue
		}
		for _, e := range asList(other["evidence"]) {
			theirs := normalizeSpace(str(asObj(e)["quote"]))
			for _, m := range evidence {
				mo := asObj(m)
				quote := normalizeSpace(str(mo["quote"]))
				if str(mo["path"]) != str(asObj(e)["path"]) || !(strings.Contains(theirs, quote) || strings.Contains(quote, theirs)) {
					continue
				}
				h := hit{partial: quote != theirs, done: done, id: iid}
				if best == nil || less(h, *best) {
					best = &h
				}
			}
		}
	}
	if best == nil {
		return ""
	}
	return best.id
}

// extractSimilar는 추출이 add 에 실은 args.similar {other, kind, reason}를 읽는다.
// (쓸 값, 버린 까닭). 형식이 틀려도 add 는 거절하지 않는다.
func (l *Ledger) extractSimilar(itemID string, raw any) (obj, string) {
	ro := asObj(raw)
	if ro == nil || !keysEqual(ro, []string{"other", "kind", "reason"}) || !isStr(ro["other"]) || !isStr(ro["kind"]) || !isStr(ro["reason"]) {
		return nil, "형식 오류"
	}
	other, kind, reason := str(ro["other"]), str(ro["kind"]), normalizeSpace(str(ro["reason"]))
	if kind != "before" && kind != "related" {
		return nil, "kind가 허용 값이 아님"
	}
	if reason == "" {
		return nil, "이유 없음"
	}
	if _, ok := l.items[other]; !ok {
		// 같은 묶음에서 앞에 나온 add 의 요청 id 일 수 있다.
		found := ""
		for _, r := range l.logRecords {
			if str(r["id"]) == other && str(r["op"]) == "add" && str(r["via"]) == "extract" && str(r["result"]) == "applied" {
				found = str(r["item"])
				break
			}
		}
		other = found
		if other != "" && kind != "before" {
			return nil, "함께 올라온 일과는 before만 받음"
		}
	}
	target, ok := l.items[other]
	if other == itemID || !ok || isDeletingItem(target) {
		return nil, "상대 일이 없음"
	}
	return obj{"kind": kind, "other": other, "reason": reason, "by": "model"}, ""
}

// similarOfNewItem은 새 일 제안에 실을 비슷한 일 하나와 결과 메시지에 덧붙일 글이다.
// 같은 근거 문장(코드)이 있으면 그것, 없으면 추출이 낸 것이다.
func (l *Ledger) similarOfNewItem(req, item obj) (obj, string) {
	var given obj
	dropped := ""
	if raw := asObj(req["args"])["similar"]; raw != nil {
		given, dropped = l.extractSimilar(str(item["id"]), raw)
	}
	if same := l.sameEvidenceItem(str(item["id"]), asList(item["evidence"]), dayOf(req)); same != "" {
		given = obj{"kind": "same", "other": same, "reason": similarSameReason, "by": "code"}
	}
	if dropped != "" {
		dropped = " (similar 버림: " + dropped + ")"
	}
	return given, dropped
}

// ---------------------------------------------------------------------------
// 삭제 이유와 합치기
// ---------------------------------------------------------------------------

// deleteChoice는 사람의 delete 가 실은 이유 {why?, keep?}다. keep 은 why 가 dup 일 때만 쓴다.
func (l *Ledger) deleteChoice(req, item obj) (obj, *Reject) {
	args := asObj(req["args"])
	out := obj{}
	for _, k := range []string{"why", "keep"} {
		if args[k] != nil {
			out[k] = args[k]
		}
	}
	if len(out) == 0 {
		return out, nil
	}
	if !humanVia(str(req["via"])) {
		return nil, reject("bad_args", "삭제 이유(why, keep)는 사람이 냅니다. %s 요청에는 쓸 수 없습니다", str(req["via"]))
	}
	if !isStr(out["why"]) || !contains(deleteWhys, str(out["why"])) {
		return nil, reject("bad_args", "why는 %s 중 하나입니다", pyTuple(deleteWhys))
	}
	if raw, ok := out["keep"]; ok {
		if str(out["why"]) != "dup" {
			return nil, reject("bad_args", "keep은 why가 dup일 때만 씁니다")
		}
		keep, found := l.items[str(raw)]
		if !found || !isStr(raw) || str(keep["id"]) == str(item["id"]) || isDeletingItem(keep) {
			return nil, reject("bad_args", "남길 일은 삭제 중이 아닌 다른 일이어야 합니다: %v", raw)
		}
	}
	return out, nil
}

// chainHas는 start 에서 step 이 가리키는 곳을 따라가면 target 이 나오는지 본다.
func (l *Ledger) chainHas(start, target string, step func(obj) string) bool {
	seen := map[string]bool{}
	for cursor := start; cursor != "" && !seen[cursor]; {
		if cursor == target {
			return true
		}
		seen[cursor] = true
		it, ok := l.items[cursor]
		if !ok {
			it = l.archived[cursor]
		}
		cursor = step(it)
	}
	return false
}

func waitsOn(item obj) string {
	wait := asObj(item["wait"])
	if str(item["status"]) == "waiting" && str(wait["reason"]) == "prior" {
		return str(wait["on"])
	}
	return ""
}

func parentOf(item obj) string { return str(item["parent"]) }

// absorb는 합치기다. 없어질 일의 근거, 언급, 기한, 관계, 하위 항목, 기다리던 일을 남을 일로
// 옮기고 옮긴 건수를 돌려준다. 제목, 담당, 프로젝트, 맥락, 상태, 중요도는 옮기지 않는다.
// 자기 자신을 가리키게 되거나 순환하는 것은 removeItem 의 삭제 규칙에 맡긴다.
func (l *Ledger) absorb(req, gone, keep obj) obj {
	gid, kid := str(gone["id"]), str(keep["id"])
	note := gid + " 합침"
	haveEv, haveMn := len(asList(keep["evidence"])), len(asList(keep["mentions"]))
	var evidence, mentions []obj
	for _, e := range asList(gone["evidence"]) {
		evidence = append(evidence, cloneObj(asObj(e)))
	}
	for _, m := range asList(gone["mentions"]) {
		mentions = append(mentions, cloneObj(asObj(m)))
	}
	l.mergeEvidenceAndMentions(keep, evidence, mentions)
	waiters, children := []any{}, []any{}
	movedDue, movedRelations := false, 0
	unlocked := !contains(strList(keep["locked"]), "due")
	goneDue, goneGuess := asObj(gone["due"]), asObj(gone["due_guess"])
	switch {
	case goneDue != nil && asObj(keep["due"]) == nil && unlocked:
		keep["due"] = cloneObj(goneDue)
		delete(keep, "due_guess")
		recordChange(keep, req, "due", nil, goneDue["date"], note)
		if contains(strList(gone["locked"]), "due") {
			lock(keep, "due") // 사람이 정한 기한은 옮겨도 사람이 정한 것이다
		}
		if start := str(gone["start"]); start != "" {
			keep["start"] = start
			recordChange(keep, req, "start", nil, start, note)
		}
		movedDue = true
	case goneGuess != nil && asObj(keep["due"]) == nil && unlocked && !has(keep, "due_guess") && str(keep["status"]) != "done":
		keep["due_guess"] = cloneObj(goneGuess)
	}
	for _, rel := range l.relations {
		a, b := str(rel["from"]), str(rel["to"])
		if (a != gid && b != gid) || a == kid || b == kid {
			continue
		}
		other := a
		if a == gid {
			other = b
		}
		linked := false
		for _, r := range l.relations {
			x, y := str(r["from"]), str(r["to"])
			if (x == kid && y == other) || (x == other && y == kid) {
				linked = true
				break
			}
		}
		if linked {
			continue
		}
		if a == gid {
			rel["from"] = kid
		} else {
			rel["to"] = kid
		}
		movedRelations++
		if _, ok := l.items[other]; ok {
			l.mark(other)
		}
	}
	for _, oid := range sortedKeys(l.items) {
		other := l.items[oid]
		if oid == gid || oid == kid {
			continue
		}
		touched := false
		if waitsOn(other) == gid && !l.chainHas(kid, oid, waitsOn) {
			asObj(other["wait"])["on"] = kid
			waiters = append(waiters, oid)
			touched = true
		}
		if parentOf(other) == gid && !l.chainHas(kid, oid, parentOf) {
			other["parent"] = kid
			children = append(children, oid)
			touched = true
		}
		if touched {
			l.changed(other)
		}
	}
	l.changed(keep)
	return obj{
		"evidence": len(asList(keep["evidence"])) - haveEv, "mentions": len(asList(keep["mentions"])) - haveMn,
		"due": movedDue, "relations": movedRelations, "waiters": waiters, "children": children,
	}
}

// ---------------------------------------------------------------------------
// 마무리 확인 연산
// ---------------------------------------------------------------------------

// opCloseCheck는 마무리 확인에 대한 사람의 답이다. args {answer: note, note} | {answer: none} |
// {answer: not_found}. 완료인 일만 받고 base_rev 가 없다.
func (l *Ledger) opCloseCheck(req obj) (outcome, *Reject) {
	item, rj := l.requireItem(req)
	if rj != nil {
		return outcome{}, rj
	}
	id := str(item["id"])
	if str(item["status"]) != "done" {
		return outcome{}, reject("not_done", "%s 일은 완료가 아닙니다", id)
	}
	args := asObj(req["args"])
	answer := str(args["answer"])
	want := []string{"answer"}
	if answer == "note" {
		want = []string{"answer", "note"}
	}
	if (answer != "note" && answer != "none" && answer != "not_found") || !keysEqual(args, want) {
		return outcome{}, reject("bad_args", "close_check는 {answer: note, note}, {answer: none}, {answer: not_found} 중 하나입니다")
	}
	current := asObj(item["close"])
	var message string
	switch answer {
	case "note":
		noteAny, rj := cleanNote(req)
		if rj != nil {
			return outcome{}, rj
		}
		if noteAny == nil {
			return outcome{}, reject("bad_args", "완료 기록 메시지가 비었습니다")
		}
		note := noteAny.(string)
		if str(current["state"]) == closeStateNoted && str(current["note"]) == note {
			return outcome{item: id, msg: "같은 완료 기록 메시지입니다", noop: true}, nil
		}
		addNoteLine(item, req, note) // 끝난 일의 완료 기록은 일이 진척된 기록이 아니라 마지막 기록을 옮기지 않는다
		setNoted(item, req, note)
		message = "완료 기록 메시지를 남김"
	case "none":
		if str(current["state"]) == closeStateNone {
			return outcome{item: id, msg: "이미 기록 없음입니다", noop: true}, nil
		}
		item["close"] = obj{"state": closeStateNone, "date": dayOf(req)}
		message = "기록 없음"
	default:
		if str(current["state"]) != closeStateFound {
			return outcome{item: id, msg: "찾은 기록이 없습니다", noop: true}, nil
		}
		item["close"] = obj{"state": closeStateAsk, "date": dayOf(req)}
		message = "기록 아님: 다시 묻습니다"
	}
	l.changed(item)
	return outcome{item: id, msg: message}, nil
}

// opSetCloseCheck는 마무리 확인 설정이다. args {since, ask_days?, works?, wiki_mark?}. 사람(command)만 낸다.
func (l *Ledger) opSetCloseCheck(req obj) (outcome, *Reject) {
	args := asObj(req["args"])
	block := asObj(l.config["close_check"])
	merged := obj{}
	for k, v := range block {
		merged[k] = v
	}
	for k, v := range args {
		merged[k] = v
	}
	if !keysSubset(args, []string{"since", "ask_days", "works", "wiki_mark"}) || (!has(args, "since") && !has(args, "wiki_mark")) || !isDate(merged["since"]) {
		return outcome{}, reject("bad_args", "set_close_check는 since(YYYY-MM-DD)가 필요하고(설정이 있으면 wiki_mark만 바꿀 수 있습니다) ask_days, works, wiki_mark를 더 받습니다")
	}
	if v, ok := args["wiki_mark"]; ok {
		if v != wikiMarkOn && v != wikiMarkOff {
			return outcome{}, reject("bad_args", "wiki_mark는 on 또는 off입니다")
		}
		if v == wikiMarkOn {
			return outcome{}, reject("bad_args", "engram은 위키 초안에 완료 표시를 하지 않습니다. wiki_mark는 off만 받습니다")
		}
	}
	before := closeSettings(l.config)
	next := cloneObj(l.config)
	next["close_check"] = merged
	after := closeSettings(next)
	if n, ok := toInt(after["ask_days"]); !isInt(after["ask_days"]) || !ok || n < 1 {
		return outcome{}, reject("bad_args", "ask_days는 1 이상의 정수입니다(기본 %d)", closeAskDays)
	}
	have := l.workIDs()
	list, isList := after["works"].([]any)
	seen := map[string]bool{}
	for _, w := range list {
		s, ok := w.(string)
		if !ok || seen[s] {
			isList = false
			break
		}
		seen[s] = true
	}
	if !isList {
		return outcome{}, reject("bad_args", "works는 겹치지 않는 프로젝트 id 목록입니다")
	}
	works := strList(after["works"])
	var unknown []string
	for _, w := range works {
		if !have[w] || w == Unsorted {
			unknown = append(unknown, w)
		}
	}
	if len(unknown) > 0 {
		return outcome{}, reject("bad_args", "works에 config에 없는 프로젝트가 있습니다: %s", pyList(unknown))
	}
	if before != nil && jsonEqual(after, before) && (!has(args, "works") || has(block, "works")) {
		return outcome{msg: "마무리 확인 설정이 같습니다", noop: true}, nil
	}
	if !has(block, "wiki_mark") && !has(args, "wiki_mark") {
		delete(after, "wiki_mark")
	}
	// works 를 정하지 않았으면 적지 않는다. 새 위키는 프로젝트가 0개라, 지금 목록을 적으면 나중에 만든 프로젝트를 영영 묻지 않는다.
	if _, ok := merged["works"]; !ok || merged["works"] == nil {
		delete(after, "works")
	}
	l.config["close_check"] = after
	l.configDirty = true
	names := strings.Join(works, ", ")
	if names == "" {
		names = "없음"
	}
	if _, listed := merged["works"]; !listed || merged["works"] == nil {
		names = "전체" // 정하지 않았으면 나중에 만드는 프로젝트까지 묻는다
	}
	mark := ""
	if v, ok := after["wiki_mark"]; ok {
		mark = ", 위키 표시 " + str(v)
	}
	days, _ := toInt(after["ask_days"])
	return outcome{msg: "마무리 확인 " + str(after["since"]) + "부터, " + itoa(days) + "일, 프로젝트 " + names + mark}, nil
}

// ---------------------------------------------------------------------------
// 상태. 만료는 저장하지 않고 여기서 날짜로 계산한다.
// ---------------------------------------------------------------------------

// closeWeekStart는 그 날이 든 주의 일요일이다. upstream 의 마무리 현황 주 단위다.
func closeWeekStart(day time.Time) time.Time {
	return day.AddDate(0, 0, -int(day.Weekday()))
}

// askedAbout은 마무리 확인을 묻는 일인지 본다: 설정의 시작일 이후에 끝났고 묻는 프로젝트다.
func askedAbout(item, st obj) bool {
	return str(item["closed_at"]) >= str(st["since"]) && contains(strList(st["works"]), str(item["work"]))
}

func withinAsk(day string, today time.Time, st obj) bool {
	n, _ := toInt(st["ask_days"])
	return daysInt(today, day) <= n
}

// closingAsks는 마무리 확인 질문이다.
//
// upstream 은 결과 찾기 회차가 ask 로 표시한 일만 묻는다. engram 에는 그 회차가 없으므로
// 확인한 적이 없고 완료 기록도 없는 일을 바로 묻는다(회차가 결과를 못 찾은 것과 같다, ADR 0113).
func (l *Ledger) closingAsks(today time.Time) []any {
	st := closeSettings(l.config)
	if st == nil {
		return nil
	}
	var out []any
	for _, iid := range sortedKeys(l.items) {
		it := l.items[iid]
		if str(it["status"]) != "done" || isDeletingItem(it) || !askedAbout(it, st) {
			continue
		}
		c := asObj(it["close"])
		var since string // 묻기 시작한 날
		switch {
		case str(c["state"]) == closeStateAsk:
			since = str(c["date"])
		case c == nil && !doneRecord(it):
			since = str(it["closed_at"])
		default:
			continue
		}
		if !withinAsk(since, today, st) {
			continue
		}
		out = append(out, obj{"id": "closing:" + iid, "kind": "closing", "items": []any{iid}, "actions": []any{}, "question": closeQuestion})
	}
	return out
}

func (l *Ledger) closeFound(today time.Time, st obj, shown map[string]bool) []any {
	out := []any{}
	for _, iid := range sortedKeys(l.items) {
		c := asObj(l.items[iid]["close"])
		if shown[iid] && str(c["state"]) == closeStateFound && withinAsk(str(c["date"]), today, st) {
			out = append(out, obj{"item": iid, "quote": c["quote"], "from": docTitle(l.Wiki, str(c["path"]))})
		}
	}
	return out
}

// closeWeeks는 최근 5주의 [주 시작 일요일, 완료 기록 있음, 기록 없음, 미확인]이다.
// 셋의 합은 그 주에 완료한 일(보관 포함)의 수다.
func (l *Ledger) closeWeeks(today time.Time, st obj) []any {
	var starts []string
	rows := map[string]*[3]int{}
	for n := closeWeekCount - 1; n >= 0; n-- {
		s := closeWeekStart(today).AddDate(0, 0, -7*n).Format("2006-01-02")
		starts = append(starts, s)
		rows[s] = &[3]int{}
	}
	var all []obj
	for _, id := range sortedKeys(l.items) {
		all = append(all, l.items[id])
	}
	for _, id := range sortedKeys(l.archived) {
		all = append(all, l.archived[id])
	}
	for _, it := range all {
		if str(it["status"]) != "done" {
			continue
		}
		row := rows[closeWeekStart(parseDate(str(it["closed_at"]))).Format("2006-01-02")]
		if row == nil {
			continue
		}
		c := asObj(it["close"])
		day := str(c["date"])
		if day == "" {
			day = str(it["closed_at"])
		}
		switch {
		case doneRecord(it):
			row[0]++
		case askedAbout(it, st) && (c == nil || str(c["state"]) == closeStateAsk) && withinAsk(day, today, st):
			row[2]++
		default:
			row[1]++
		}
	}
	out := make([]any, len(starts))
	for i, s := range starts {
		out[i] = []any{s, rows[s][0], rows[s][1], rows[s][2]}
	}
	return out
}
