---
number: 0111
title: Pin이 upstream의 항목 중요도(set_importance, set_work_importance)를 따라가고 미리알림 우선순위 연동은 옮기지 않는다
date: 2026-12-06
status: accepted
---

# Pin이 upstream의 항목 중요도(set_importance, set_work_importance)를 따라가고 미리알림 우선순위 연동은 옮기지 않는다

## 맥락

[0107](0107-harness-judges-pin-surfaces-and-pulls-only-the-page.md)에 따라 주간 harness가 upstream Pin의 표면을 견본에 돌려 판정했다. lock ba90fd0에서 570e063 사이에 `pin 판정: PR`이 나왔고 바뀐 표면은 화면, 상태 형태, 상태 값, 상수, 화면 요청, 규칙 문서다. 게이트의 지문은 같았으나 견본 여덟 회차 전부가 상태의 `importance` 칸 때문에 어긋났고 요청 경로별 허용 연산 표도 달라졌다.

upstream이 더한 것은 항목의 사람이 정한 중요도다. `level`은 `high`(높음), `normal`(보통), `low`(낮음)이고 저장하는 `basis`는 `human` 하나다. 값이 없는 일의 중요도는 프로젝트 기본값(`config.works[].importance`)이고 그것도 없으면 보통이다. 이 둘은 원장에 쓰지 않는 파생값이며 상태에서 `basis`가 `rule`(프로젝트 기본값)이나 `none`(근거 없음)으로 나온다.

## 결정

**중요도 두 연산과 상태 칸은 Go 구현을 upstream에 맞춘다.** [spec-map 4.10](../spec-map.md)의 "같은 것"에 든다.

- `internal/pin/apply.go`: `set_importance`(`web`, `command`)는 `{level}` 또는 `{clear: true}`만 받는다. 값이 같으면 변경 없음이고 변경 이력에 `importance` 칸을 남기며 마지막 기록은 움직이지 않는다. `set_work_importance`(`command`만)는 `{work, level}` 또는 `{work, clear: true}`를 받아 `pin/config.json`을 고친다.
- `internal/pin/consts.go`, `check.go`, `derive.go`: 선택 칸 `importance`, 변경 이력 칸 이름, 허용 연산 표, 화면 요청 때 `base_rev`가 필요한 연산, 설정의 `works[].importance` 검사, 상태의 항목별 `importance`.
- 화면은 `--pull-page`로 가져왔다. 가져온 화면에는 항목 상세의 중요도 상자, 새 일 제안 카드의 중요도 줄, 정체 탭의 중요도 4분면, 단축키가 들어 있다.

**미리알림 우선순위 연동은 옮기지 않는다.** upstream은 미리알림의 우선순위를 사람이 정한 중요도로 읽고 쓴다(`reminders` 경로의 `set_importance`, `config.reminder_write.priority`, 미리알림 헬퍼 5판). engram은 미리알림을 다루지 않는다([0102](0102-engram-stays-in-maintenance-and-adapts-to-the-learner-toolchain.md)). `reminders` 경로 자체가 engram에 없으므로 이 연산은 나올 수 없다.

## 확인

- `go test ./...` 전체 통과. 허용 연산 표 크기 시험(`TestOpsTablesMatchUpstreamShape`)은 web 19, command 21로 고쳤다.
- 견본에 아홉째 회차 `09-importance.json`을 더했다. 값 설정, 같은 값, 지움, 잘못된 값과 남는 인자, 항목 없음, 화면 요청의 `base_rev` 누락과 충돌, 추출 경로 거절, 프로젝트 기본값 설정과 지움, 없는 프로젝트, 화면 경로의 `set_work_importance` 거절을 지난다. 앞 여덟 회차는 이 연산을 지나지 않아 새 어긋남을 못 잡는다.
- `ENGRAM_UPSTREAM=~/Git/llm-wiki go test ./harness/parity/ ./harness/pin/ -v` 통과. TestPinParity 아홉 회차와 TestPinSurface 포함.
- `TestPinPageInChrome`이 `PASS`.
- `upstream-sync.py --check` 마지막 줄이 `pin 판정: 유지`.

## 대안

**`engram pin list`에 중요도 열을 더한다.** upstream `pin.py list`는 열을 더했다. engram의 `list`는 형식이 다르고(`ListItem`) 하네스가 견주는 대상이 아니다. 화면이 중요도를 보이므로 이번에는 더하지 않는다.

**미리알림 연동을 빈 껍데기로 옮긴다.** 입력 경로가 없어 시험할 수 없는 코드가 된다.
