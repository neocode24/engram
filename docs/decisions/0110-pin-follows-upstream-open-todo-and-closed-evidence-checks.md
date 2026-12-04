---
number: 0110
title: Pin이 upstream의 남은 일 절 검사, 닫힌 항목 인용 거절, 맞음 요청의 base_rev 처리를 따라가고 Pin 대화 세션 검사는 옮기지 않는다
date: 2026-12-04
status: accepted
---

# Pin이 upstream의 남은 일 절 검사, 닫힌 항목 인용 거절, 맞음 요청의 base_rev 처리를 따라가고 Pin 대화 세션 검사는 옮기지 않는다

## 맥락

[0107](0107-harness-judges-pin-surfaces-and-pulls-only-the-page.md)에 따라 주간 harness가 upstream Pin의 표면을 견본에 돌려 판정했다. lock b3c3092에서 6f09f3d 사이에 `pin 판정: PR`이 나왔고 바뀐 표면은 화면, 화면 요청, 규칙 문서 셋이다. 상태 형태, 상태 값, 게이트, 상수의 지문은 같았다. 그러나 `harness/pin`의 견본은 아래 가지를 지나지 않아 지문이 같다는 사실이 동작이 같다는 뜻이 아니었다.

`harness/upstream/pin-rules.md`가 바뀐 것은 세 곳이다.

- 세션 초안(`inbox/agent-session/`) 가운데 `## 남은 일` 절이 있는 문서는 그 절의 취소선 없는 줄에서만 새 항목을 낸다. 다른 절의 인용, 취소선 줄의 인용, `(사용자 답 없음)`이 붙은 줄의 인용으로 낸 `add`는 `not_open_todo`로 거절한다. 절이 없는 문서와 다른 경로의 문서는 지금대로 읽는다.
- 닫힌 항목(완료했거나 `pin/archive/`로 간 항목)의 근거와 같은 인용(경로가 같고 공백을 정규화한 문장이 같은 것)으로 낸 `add`는 `closed_evidence`로 거절한다. 열린 항목과 같은 인용은 거절하지 않는다.
- Pin 대화 회수 문서는 새 일 재추출 대상이 아니며 `pin_thread_session`, `pin_thread_mixed`, `pin_thread_unknown`으로 거절한다.

upstream 코드에는 규칙 문서에 없는 변경이 하나 더 있다. 화면에서 상태 제안의 `맞음`을 누르면 안쪽 `set_status`가 화면 요청의 `base_rev` 검사(`base_rev_missing`)에 걸리는 결함을, 지금 `rev`를 넘겨 고쳤다.

## 결정

**앞의 둘과 `base_rev` 처리는 Go 구현을 upstream에 맞춘다.** [spec-map 4.10](../spec-map.md)의 "같은 것"(거절 코드와 사유 문장)에 든다. 일부러 달리할 이유가 없다.

- `internal/pin/apply.go`: `closedEvidenceHit`, `guardOpenTodo`, `openTodoLines`를 더하고 `opAdd`가 `via: extract`일 때 부른다. 순서는 `previously_rejected`, `closed_evidence`, `not_open_todo` 다음 이어지는 근거 대조다. `맞음`이 status 제안을 수락할 때 안쪽 `set_status`에 지금 `rev`를 싣는다.
- 화면은 `--pull-page`로 가져왔다. 가져온 화면의 CSP 해시는 임베드한 파일에서 계산하므로 손댄 것이 없다.

**Pin 대화 세션 검사(`guard_pin_thread`)는 옮기지 않는다.** 이 검사는 운영자 기계의 `threads.json`과 Hermes 세션 DB를 읽어 어느 세션이 Pin 대화에서 나왔는지 판정한다. engram에는 두 파일이 모두 없고 Hermes 연동은 [0102](0102-engram-stays-in-maintenance-and-adapts-to-the-learner-toolchain.md)에 따라 옮기지 않는다. upstream도 `session_lookup`이 없으면 이 검사를 건너뛰므로(순수 fixture) 같은 조건이다. 거절 코드 세 개(`pin_thread_*`)는 engram에서 나오지 않는다. 화면의 Hermes 단추는 `SOURCES`에 `hermes`가 있을 때만 보이고 engram의 가져온 화면은 `SOURCES=['wiki']`이므로 `open_thread` 요청도 나오지 않는다.

**`scripts/check-adr.py`의 링크 검사에서 `harness/upstream/`을 뺀다.** 새 규칙 문장이 upstream 저장소 기준 상대 링크(`../agents/workflows/...`)를 담고 있어 사본에서 깨진 링크로 잡혔다. 사본은 손으로 고치지 않으므로(`pin-rules.md` 머리말) 링크를 지울 수 없고, 대상은 비공개 upstream에만 있다. `private/`를 빼는 것과 같은 사유다.

**견본에 일곱째와 여덟째 회차를 더한다.**

- `07-closed-and-open-todo.json`: 남은 일 절의 열린 줄(받음), 취소선 줄, `(사용자 답 없음)` 줄, 다른 절의 인용(거절), 절이 없는 초안(받음), 닫힌 항목과 같은 인용(거절), 열린 항목과 같은 인용(받음). 이를 위해 견본 위키에 세션 초안 하나와 절 없는 초안 하나를 더했다.
- `08-accept-status-proposal.json`: 화면에서 status 제안을 `맞음`으로 수락한다.

앞 여섯 회차는 이 가지를 지나지 않아 어긋남을 못 잡는다. 수정을 되돌린 Go로 돌렸더니 07은 `not_open_todo`와 `closed_evidence` 일곱 요청에서, 08은 `base_rev_missing`으로 upstream과 결과가 달랐다.

## 확인

- `go test ./...` 전체 통과.
- `ENGRAM_UPSTREAM=~/Git/llm-wiki go test ./harness/parity/ ./harness/pin/ -v` 통과. TestPinParity 여덟 회차와 TestPinSurface 포함.
- `TestPinPageInChrome`이 `PASS`.
- `upstream-sync.py --check` 마지막 줄이 `pin 판정: 유지`.

## 대안

**`pin_thread_*` 검사를 Go로 옮긴다.** 입력(`threads.json`, 세션 DB)이 engram에 없어 시험할 수 없는 코드가 된다. 옮긴 척하는 쪽이 더 나쁘다.

**견본 여섯 회차의 요청을 고쳐 새 가지를 넣는다.** 앞 회차의 원장 상태에 뒤 회차가 기대고 있어 기존 기대값이 함께 바뀐다. 회차를 더하는 쪽이 기존 기대값을 건드리지 않는다.
