---
number: 0113
title: Pin이 upstream의 마무리 확인, 추정 기한, 비슷한 일, 삭제 이유를 따라가고 결과 찾기와 위키 표시는 옮기지 않는다
date: 2026-12-24
status: accepted
---

# Pin이 upstream의 마무리 확인, 추정 기한, 비슷한 일, 삭제 이유를 따라가고 결과 찾기와 위키 표시는 옮기지 않는다

## 맥락

[0107](0107-harness-judges-pin-surfaces-and-pulls-only-the-page.md)에 따라 주간 harness가 upstream Pin의 표면을 견본에 돌려 판정했다. lock 7f432b4에서 51575ce 사이에 `pin 판정: PR`이 나왔고 바뀐 표면은 화면, 상태 형태, 상태 값, 게이트, 상수, 화면 요청, 규칙 문서다.

upstream이 더한 것은 다섯이다. 끝난 일에 어떻게 끝났는지 남기는 마무리 확인, 날짜를 특정할 수 없는 일의 추정 기한, 새 일 제안에 싣는 비슷한 일, 삭제 이유와 합치기, 그리고 끝난 일의 위키 초안 완료 표시다. 앞의 셋과 삭제 이유는 원장과 화면만으로 돈다. 마무리 확인의 결과 찾기와 위키 표시는 운영자 기계의 예약 작업이 전제다.

## 결정

**원장과 화면으로 도는 것은 Go 구현을 upstream에 맞춘다.**

- 선택 칸 `close`, `due_guess`. 연산 `close_check`(`web`, `command`)와 `set_close_check`(`command`만).
- `delete`의 이유 `why`와 남길 일 `keep`. `keep`이 있으면 근거, 언급, 기한, 관계, 하위 항목, 기다리던 일을 옮기고 `rejections.jsonl`에 `reason: merged`로 적는다.
- 새 일 제안의 `args.similar`. 추출이 낸 `before`, `related`와 코드가 판정하는 같은 근거 문장이다.
- 상태의 `due_guess`, `similar`, `off_days`, `close_found`, `close_weeks`.
- 화면은 `--pull-page`로 가져왔다.

**결과 찾기 회차(`close` 경로의 `close_mark`)는 옮기지 않는다.** upstream은 정해진 요일에 에이전트가 문서에서 결과 문장을 찾고, 못 찾은 일만 `ask`로 표시해 화면이 묻는다. engram에는 그 회차가 없다. 회차가 없는 채로 upstream 규칙을 그대로 옮기면 `ask`가 생기지 않아 마무리 확인 질문이 한 번도 뜨지 않는다. 그래서 engram은 **확인한 적 없고 완료 기록도 없는 끝난 일을 바로 묻는다.** 결과를 못 찾은 것과 같이 다룬다. 묻는 기간(`ask_days`, 기본 7일)은 완료일부터 센다.

**위키 초안 완료 표시(`wiki_mark`)는 옮기지 않는다.** upstream은 동기화 서비스의 백업 단계가 `inbox/` 초안에 표시를 쓴다. engram은 `pin/` 밖의 문서를 Pin이 고치지 않는다. 설정 값은 `off`만 받고 `on`은 `bad_args`로 거절한다. 표시가 생기지 않으므로 표시 글을 근거로 한 새 일을 거절하는 `pin_marked`도 옮기지 않는다.

**묻는 프로젝트의 기본값은 그 위키의 모든 프로젝트다.** upstream은 운영자의 프로젝트 셋을 쓴다. `works`를 정하지 않으면 설정에 적지 않는다. 새 위키는 프로젝트가 0개라, 켤 때의 목록을 적으면 나중에 만든 프로젝트를 묻지 않는다. 미분류는 upstream과 같이 묻지 않는다.

**평일 공휴일 원천을 두지 않는다.** 상태의 `off_days`는 빈 목록이고 화면의 날짜 버튼은 주말만 쉬는 날로 본다.

## 확인

- `go test ./...` 전체 통과. 허용 연산 표 크기 시험은 web 20, command 23으로 고쳤다.
- 견본에 세 회차를 더했다. `10-close-check.json`은 설정의 거절과 적용, 완료가 아닌 일, 메시지, 기록 없음, 기록 아님, 다시 열기를 지난다. `11-guess-similar-delete.json`은 추정 기한과 비슷한 일의 받는 모양과 버리는 모양을, `12-estimate-delete-merge.json`은 `update_ai`의 추정 기한과 삭제 이유, 합치기를 지난다.
- 하네스는 마무리 확인 질문(`kind: closing`)을 견주지 않는다. 위의 일부러 달리한 점이다. 그 동작은 `internal/pin/close_test.go`가 본다.
- `TestPinPageInChrome`이 `PASS`. 새 화면은 새 일 제안을 줄에서 답을 선택한 뒤 보내기로 보내므로 `browser/probe.mjs`를 그 순서로 고쳤다.
- `upstream-sync.py --check` 마지막 줄이 `pin 판정: 유지`.

## 대안

**마무리 확인을 통째로 옮기지 않는다.** 가져온 화면에는 마무리 확인 줄과 마무리 현황 카드가 들어 있다. 설정을 받지 않으면 그 화면은 영영 비고, 끝난 일의 결과를 남기는 길은 완료할 때의 메모 하나로 남는다.

**결과 찾기를 에이전트 스킬에 맡긴다.** 에이전트가 `close_mark`를 낼 경로가 필요하고 인용 대조 넷을 옮겨야 한다. 예약 작업이 없는 사용자에게는 언제 돌지 정해지지 않는다.

**`set_close_check` 없이 늘 켠다.** upstream 규칙은 설정이 없으면 묻지 않는 것이다. 갱신한 위키의 옛 완료 항목이 한꺼번에 질문으로 뜬다.
