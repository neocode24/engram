package pin

import (
	"encoding/json"
	"testing"
	"time"
)

func stateAt(t *testing.T, wiki string, now time.Time) map[string]any {
	t.Helper()
	data, err := State(wiki, now)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func closingCount(st map[string]any) int {
	n := 0
	asks, _ := st["asks"].([]any)
	for _, a := range asks {
		if a.(map[string]any)["kind"] == "closing" {
			n++
		}
	}
	return n
}

func applyOK(t *testing.T, wiki string, req obj) Result {
	t.Helper()
	sum, err := Apply(wiki, []any{req}, t0)
	if err != nil {
		t.Fatal(err)
	}
	return sum.Results[0]
}

// 결과 찾기 회차가 없으므로, 설정을 켜면 확인한 적 없고 메시지 없이 끝난 일을 바로 묻는다.
// 묻는 기간이 지나면 사라지고, 답하면 사라진다. 설정 뒤에 만든 프로젝트도 묻는다.
func TestCloseCheckAsksWithoutResultFinder(t *testing.T) {
	wiki := newTestWiki(t)
	if r := applyOK(t, wiki, obj{"op": "set_close_check", "args": obj{"since": "2026-11-01"}}); r.Result != "applied" {
		t.Fatalf("설정이 거절됐습니다: %+v", r)
	}
	if st := stateAt(t, wiki, t0); st["close_weeks"] == nil {
		t.Fatal("설정을 켰는데 상태에 close_weeks 가 없습니다")
	}
	add := applyOK(t, wiki, obj{"op": "add", "args": obj{"title": "견적서 보내기"}})
	// 설정 뒤에 만든 프로젝트.
	if r := applyOK(t, wiki, obj{"op": "set_work", "item": add.Item, "args": obj{"new": obj{"name": "견적", "desc": "견적 처리"}}}); r.Result != "applied" {
		t.Fatalf("프로젝트 만들기가 거절됐습니다: %+v", r)
	}
	if r := applyOK(t, wiki, obj{"op": "set_status", "item": add.Item, "args": obj{"status": "done"}}); r.Result != "applied" {
		t.Fatalf("완료가 거절됐습니다: %+v", r)
	}
	if n := closingCount(stateAt(t, wiki, t0)); n != 1 {
		t.Fatalf("마무리 확인 질문이 %d개입니다(1개여야 합니다)", n)
	}
	if n := closingCount(stateAt(t, wiki, t0.AddDate(0, 0, 8))); n != 0 {
		t.Fatalf("묻는 기간이 지났는데 질문이 %d개 남았습니다", n)
	}
	if r := applyOK(t, wiki, obj{"op": "close_check", "item": add.Item, "args": obj{"answer": "none"}}); r.Result != "applied" {
		t.Fatalf("답이 거절됐습니다: %+v", r)
	}
	if n := closingCount(stateAt(t, wiki, t0)); n != 0 {
		t.Fatalf("답한 뒤에도 질문이 %d개입니다", n)
	}
}

// 메시지를 남기며 끝낸 일은 다시 묻지 않는다. 설정이 없으면 아무것도 묻지 않는다.
func TestCloseCheckSkipsRecordedAndOffByDefault(t *testing.T) {
	wiki := newTestWiki(t)
	add := applyOK(t, wiki, obj{"op": "add", "args": obj{"title": "견적서 보내기"}})
	applyOK(t, wiki, obj{"op": "set_status", "item": add.Item, "args": obj{"status": "done"}})
	st := stateAt(t, wiki, t0)
	if closingCount(st) != 0 || st["close_weeks"] != nil || st["close_found"] != nil {
		t.Fatalf("설정이 없는데 마무리 확인이 보입니다: %v %v", st["asks"], st["close_weeks"])
	}
	applyOK(t, wiki, obj{"op": "set_status", "item": add.Item, "args": obj{"status": "todo"}})
	applyOK(t, wiki, obj{"op": "set_status", "item": add.Item, "args": obj{"status": "done", "note": "메일로 보냈다"}})
	applyOK(t, wiki, obj{"op": "set_close_check", "args": obj{"since": "2026-11-01"}})
	if n := closingCount(stateAt(t, wiki, t0)); n != 0 {
		t.Fatalf("완료 기록이 있는 일을 %d건 묻습니다", n)
	}
}

// 한 주는 일요일에 시작해 토요일에 끝난다. 화면의 이번 주와 upstream derive.week_end 가 같은 범위다.
func TestWeekEndsOnSaturday(t *testing.T) {
	for today, want := range map[string]string{
		"2026-12-20": "2026-12-26", // 일요일: 새 주의 첫날
		"2026-12-24": "2026-12-26",
		"2026-12-26": "2026-12-26", // 토요일: 그날이 끝
		"2026-12-27": "2027-01-02",
	} {
		if got := weekEnd(parseDate(today)).Format("2006-01-02"); got != want {
			t.Errorf("%s 의 주 끝이 %s 입니다(%s 이어야 합니다)", today, got, want)
		}
	}
}

func TestWikiMarkCannotBeTurnedOn(t *testing.T) {
	wiki := newTestWiki(t)
	r := applyOK(t, wiki, obj{"op": "set_close_check", "args": obj{"since": "2026-11-01", "wiki_mark": "on"}})
	if r.Result != "rejected" || r.Code != "bad_args" {
		t.Fatalf("wiki_mark on 을 받았습니다: %+v", r)
	}
}
