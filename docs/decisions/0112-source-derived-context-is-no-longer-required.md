---
number: 0112
title: source 단계의 derived_context를 필수 필드에서 뺀다
date: 2026-12-19
status: accepted
---

# source 단계의 derived_context를 필수 필드에서 뺀다

## 맥락

주간 harness가 upstream 기준 커밋을 6244e21에서 7f432b4로 옮기는 회차에서 규칙 명세 셋(`frontmatter-schema.md`, `wiki-graph-policy.md`, `wiki-artifact-schema.md`)이 바뀐 것으로 판정됐다. `pin 판정`은 `유지`다.

upstream은 2026-12-18에 `derived_context`를 손으로 채우는 규칙을 폐지했다. 근거는 실측이다. 손으로 채운 값과 정방향 관계(`source_refs`, `derived_from`)에서 계산한 역방향의 일치율이 58-71%에 그쳤고 sources 299개 중 153개가 빈 목록이었다. 그래서 source 단계에서 필수이던 것을 선택으로 바꾸고, 역방향은 커밋 뒤 계산 인덱스가 정방향에서 만들도록 했다. 기존 값은 지우지 않는다. upstream의 `lint-frontmatter.sh`도 같은 날 이 검사를 뺐다.

같은 회차에 `workflow` 값의 뜻이 "그 문서를 만든 절차서의 이름"으로 좁혀졌다. 기존 값의 일괄 재분류와 값 검사는 하지 않는다고 upstream이 밝혔으므로 검사 규칙은 달라지지 않는다.

## 결정

**lint의 단계별 필수 필드에서 `derived_context`를 뺀다.** 대상은 세 곳이다.

- `internal/lint/lint.go`의 `RequiredFields`. `source` 단계는 `source_refs`, `derived_from`만 요구한다. 그 결과 `rules show`와 위반 보고에서도 사라진다.
- `internal/eject/linter.go`가 내보내는 파이썬 린터의 `required_fields`. 내보낸 린터와 Go 린터가 같은 판정을 내야 하기 때문이다.
- `harness/parity/normalize.go`의 upstream 메시지 대응표. upstream이 이 메시지를 더 내지 않는다.

**`promote`가 `derived_context`를 쓰는 동작은 바꾸지 않는다.** upstream이 금지한 것은 손으로 채우는 운용이고, 값이 있는 문서를 지우라는 것이 아니다. engram의 `promote`는 도구가 원자적으로 쓰므로 어긋날 길이 사람 손과 다르다. `derived_context` 속성의 on/off 설정과 고아 판정에서 관계 필드로 세는 것도 그대로 둔다. 쓰는 것 자체를 접을지는 upstream 계산 인덱스에 해당하는 것을 engram이 가질 때 따로 결정한다.

**`workflow` 값의 뜻 변경은 반영하지 않는다.** 값 검사가 없고 engram의 `workflow` 속성도 열린 문자열이라 구현이 바뀔 것이 없다.

## 확인

- `go test ./...` 전체 통과. 골든 스냅샷(`TestLintGolden`, `harness/examples`)을 `-update`로 다시 만들었고 diff는 없었다. 견본이 `derived_context: []`를 모두 갖고 있어 필수에서 빠져도 판정이 같다.
- `ENGRAM_UPSTREAM=~/Git/llm-wiki go test -count=1 ./harness/parity/ ./harness/pin/ -v` 통과.
- `upstream-sync.py --check` 마지막 줄 `pin 판정: 유지`.
