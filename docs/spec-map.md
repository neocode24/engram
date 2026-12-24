# 규칙 명세 대응 표

> upstream 위키의 규칙 명세가 engram의 무엇이 되었는지를 적은 문서다. 4.1부터 4.7까지가 upstream이 계약 파일로 선언한 일곱이고, 4.9가 그 선언 밖의 규범 문서다. 4.10은 일곱에 들지 않는 할 일 원장 규칙이다. 명세 사본은 [harness/upstream/](../harness/upstream/)에 고정되어 있다. 이 문서를 읽으면 각 규칙이 코드로 강제되는지, 설정으로 열려 있는지, 사람에게 남아 있는지를 한 번에 알 수 있다.

## 1. 이 문서가 답하는 것

이 문서는 세 종류의 독자를 상정한다.

강의에서 이 체계를 설명하는 사람에게는 **정확한 근거 목록**을 준다. "연결 없는 문서는 승급이 거절된다"고 말할 때 그 규칙이 어느 명세의 어느 줄에서 왔고 코드의 어느 규칙 ID로 판정되는지를 이 문서에서 바로 찾을 수 있다. 슬라이드 한 장을 만들 때 원전 인용이 필요한 사람을 위한 색인이다.

저장소를 처음 열어 "이게 뭘 하는 도구인가"를 3분에 알고 싶은 사람에게는 **차별점의 실체**를 준다. 다른 노트 도구와 다른 점이 기능이 아니라 강제에 있다면, 무엇을 강제하고 무엇을 강제하지 않는지가 곧 이 도구의 정체성이다. 3절의 세 방향 표와 5절의 승급 규칙 분석이 그 질문에 답한다.

새 규칙을 추가하려는 사람에게는 **갈림길의 판단 기준**을 준다. 새 규칙이 결정론적으로 판정 가능하면 코드로, 위키마다 다르게 정할 성격이면 설정으로, 판단이 필요하면 문서와 검토 절차로 간다. 4절의 대응표는 지금까지 그 판단이 어떻게 내려졌는지의 전례 모음이어서, 자기 규칙을 어디에 둘지 정할 때 비교할 수 있다.

## 2. 명세는 engram의 기능이 아니라 사양서다

가장 먼저 오해를 끊는다. **engram을 써도 명세 파일은 하나도 생기지 않는다.** `engram init`을 돌려면 다음이 만들어진다. 임시 디렉토리에서 실제로 실행해 확인한 목록이다.

```
$ engram init wiki
inbox/       sources/     context/     archive/
engram.yaml  index.md     .gitignore
```

`meta/` 디렉토리는 없다. engram 사용자는 명세를 평생 보지 않는다.

upstream에서 명세는 사람과 스크립트가 읽는 운용 문서였다. `meta/` 아래 마크다운으로 두고, 사람은 읽고 지켰고, shell과 python 스크립트는 자기 안에 하드코딩한 규칙으로 검사했다. 동등성 검증에서 실측한 바에 따르면 upstream의 lint 스크립트는 명세를 읽지 않고 허용값과 필수 필드를 스크립트 본문에 박아 두었다. 그래서 명세와 스크립트가 어긋나는 지점이 있었다.

engram은 같은 규칙을 두 곳으로 옮겼다. **결정론적으로 판정되는 규칙은 Go 코드**(`internal/lint`, `internal/cli`의 게이트)가 강제하고, **위키마다 다르게 정하는 값은 `engram.yaml`**이 담는다. 명세 사본 자체는 `harness/upstream/`에 원본 커밋 해시와 함께 고정되어 있으며 이 문서 7절의 동기화 대상이다. 산출물 위키에는 따라오지 않는다.

## 3. 규칙이 갈라지는 세 방향

| 방향 | 무엇 | 어긴 결과 |
|---|---|---|
| 코드로 강제 | lint 규칙 20종과 승급 게이트 | 종료 코드 1. 승급이 막힌다 |
| 설정으로 열어 둠 | `engram.yaml`의 속성과 임계값 | 위키마다 다르게 정한다 |
| 사람과 에이전트에 남김 | 판단이 필요한 것 | 도구가 관여하지 않는다 |

가르는 기준은 한 문장이다. **같은 입력에 같은 출력이 나오는가.** 결정론적으로 판정되는 것만 코드가 강제한다. 이 선은 [ADR 0014](decisions/0014-llm-boundary-agent-drives-binary.md)가 LLM 경계를 긋던 기준과 같다. 결정론적 연산은 바이너리가, 판단은 사람이나 에이전트가 맡는다.

설정 속성은 이 분류의 완충지대다. `sensitivity` 같은 축은 값의 종류는 코드가 검사하지만 그 값을 무엇으로 정할지는 사람의 판단이다. 그래서 축은 "켜고 끈다"로만 코드가 관여하고 값 자체는 문서를 쓰는 사람이 정한다.

## 4. 명세 7종 대응표

lint 규칙 20종은 이 절 전체에서 각각 정확히 한 번씩 등장한다. 규칙 ID는 `internal/lint/lint.go`에 실재하는 값만 쓴다.

### 4.1 frontmatter-schema.md

**이 명세가 선언하는 것.** 프론트매터를 기계가 읽는 제어면으로 삼는다. 단계(inbox, source, context)별 필수 필드를 정의하고, 필드별 의미와 허용값을 표로 정의한다. 날짜를 `created`, `sourced_at`, `updated` 셋으로 나누고 `sources/`에는 `updated`를 쓰지 않는다고 못 박는다. 검색 시스템의 인덱싱 자격을 `artifact_stage`와 `indexable`로 판정하라고 지시한다.

**코드로 강제하는 것.**

| 규칙 ID | 등급 | 판정 |
|---|---|---|
| `frontmatter.missing` | error | 프론트매터 블록이 아예 없음 |
| `frontmatter.unclosed` | error | 여는 `---`은 있으나 닫는 `---`이 없음 |
| `frontmatter.yaml` | error | 프론트매터 YAML 문법 오류 |
| `frontmatter.missing-field` | error | 단계별 필수 필드 누락 |
| `schema.allowed-value` | error | `artifact_stage`, `status`, `scope`, `sensitivity`, `trigger_mode` 값이 허용 집합 밖 |
| `schema.axis-off` | error | 설정이 끈 속성가 문서에 있음 |
| `schema.indexable-stage` | error 또는 warn | 단계와 `indexable` 값의 정합. `inbox`에서 `false`가 아니면 error, `source`와 `context`에서 단계 기본값에서 벗어나면 warn. `archive`는 검사하지 않는다([0071](decisions/0071-lint-checks-indexable-stage-and-deprecated-fields.md)) |
| `schema.deprecated-field` | error | `deprecated_fields`에 적은 폐기 필드가 프론트매터에 있음([0071](decisions/0071-lint-checks-indexable-stage-and-deprecated-fields.md)) |
| `sources.updated` | error | `sources/` 문서가 `updated` 필드를 가짐. 원본 보존 계약이 깨진 흔적이므로 승급을 막는다([0073](decisions/0073-provenance-must-not-be-empty.md)) |

`promote`와 `new`는 이 명세의 단계별 필드를 채워 쓴다. 채우는 값의 진실원은 `internal/wiki`의 단계별 초기값이다.

**설정으로 열어 둔 것.** 속성 14종의 on/off(`axes`), 문서 종류 집합(`types`), 문서가 아닌 파일 목록(`ignore_files`, 기본 `README.md`), 폐기한 프론트매터 키 목록(`deprecated_fields`, 기본 빈 목록). 꺼진 축의 필수성은 사라지고 `schema.axis-off`가 오히려 그 필드의 존재를 잡는다. 필수 필드 검사가 명세의 단계별 표를 그대로 옮기지 않고 프리셋에 따라 변형되는 것이 이 대응이다. 날짜 필드의 이름과 형식은 설정 키가 없이 코드에 고정되어 있다.

**미반영.** 설계 문서용 선택 필드 여섯(`architecture_state`, `baseline`, `entity_types`, `domain`, `layer`, `biz_codes`, 2026-11-11)과 그 검사 셋이다. 폐쇄 집합 하나와 조건부 필수 둘이며 upstream 스크립트는 위반을 FAIL로 낸다. engram은 이 키를 모르는 키로 지나친다. 이유와 결정할 시점은 6절과 [0103](decisions/0103-upstream-design-state-fields-are-recorded-as-unimplemented.md)에 있다.

**사람에게 남긴 것.** 검토 상태(review state)의 운용, `meta/templates/`의 템플릿 관리(Template Rule), "indexable: true인데 restricted인 문서 찾기" 같은 검토 뷰의 구성이다. engram에는 검토 상태 속성이 없다.

### 4.2 wiki-artifact-schema.md

**이 명세가 선언하는 것.** 채널, 계기, 워크플로, 단계 네 속성으로 산출물을 분류하라고 정한다. 폴더를 늘리는 대신 축 값을 조합하라는 것이 핵심 주장이다. artifact 유형별 기본 위치와 인덱싱 기본값을 표로 정의하고, 품질 단계(inbox, source, context)를 나눈다.

**코드로 강제하는 것.**

| 규칙 ID | 등급 | 판정 |
|---|---|---|
| `location.stage-agreement` | error 또는 warn | 문서가 놓인 최상위 디렉토리와 `artifact_stage` 값이 어긋남. `context`를 선언했는데 `context/`에 없으면 `error`, 그 밖의 불일치는 `warn`([ADR 0035](decisions/0035-stage-mismatch-severity-by-direction.md)) |

이 규칙이 이 명세의 "유형별 기본 위치" 표를 판정으로 바꾼 것이다. 등급이 방향으로 갈리는 이유는 해악이 다르기 때문이다. `context`를 선언하고 `context/` 밖에 있는 문서는 검수된 지식의 필드 집합과 색인 자격을 얻어 게이트를 우회한다. 반대 방향은 필수 필드가 느슨하게 검사될 뿐 아무 관문도 지나치지 않는다. 단계와 디렉토리의 대응 표는 `internal/wiki`가 단일 진실원이고 lint는 그것을 읽는다([ADR 0031](decisions/0031-location-must-agree-with-stage.md)).

**설정으로 열어 둔 것.** `page_dirs`(단계별 디렉토리 이름), `root_files`, `source_channel`, `trigger_mode`, `workflow` 축. 셋은 개방 집합이라 `engram.yaml`의 폐쇄 집합에 담지 않고 축 on/off만 둔다. `types` 집합은 위키별로 정의한다.

**사람에게 남긴 것.** `sources/manifests/`, `context/decisions/` 같은 하위 디렉토리 구조. engram은 단계 디렉토리 아래를 사용자가 나누는 자유로 둔다. `moc` 유형과 `index` 단계는 6절에서 다룬다.

### 4.3 promotion-rules.md

**이 명세가 선언하는 것.** 승급 기준과 승급 금지 기준을 각각 다섯 줄과 네 줄로 적고, 승급 문서가 갖춰야 할 출력물 다섯을 적는다. 초안이 `inbox/`를 떠나는 조건(`Inbox Exit` 절)도 적는다. 전문은 5절에서 분석한다.

**코드로 강제하는 것.**

| 규칙 ID | 등급 | 판정 |
|---|---|---|
| `gate.min-wikilinks` | reject | context 문서의 고유 위키링크 수가 `min_wikilinks` 미달 |

`promote`와 `new`는 이 판정을 승급 시점에 직접 돌리고 거절하면 종료 코드 1로 끝낸다. `lint.EvaluateGate`가 단일 진실원이라 커맨드로 통과한 문서를 lint가 다시 거절하지 않는다. `new`는 승급 문서의 절 골격을 "결론, 맥락, 현재 이해, 근거, 관련 링크" 순서로 만들어 두는데, 이 명세의 출력물 목록을 절 제목으로 옮긴 것이다. 골격은 비워 둔다. 내용을 지어내지 않는다.

**설정으로 열어 둔 것.** `min_wikilinks`. 0으로 두면 게이트가 꺼진다.

**사람에게 남긴 것.** 승급 기준 다섯 줄과 금지 기준 네 줄의 판단 전부. "재발할 질문에 답하는가", "결론이 재사용할 만큼 안정적인가"는 코드가 판정할 수 없어 검토자의 몫으로 남는다. 골격의 절을 채우는 일도 사람과 에이전트가 한다.

**미반영.** `Inbox Exit` 절(2026-09-13)이 초안이 `inbox/`를 떠나는 사건을 셋으로 정한다. 승급 커밋에서 초안을 `archive/<channel>/`로 함께 옮기는 것, 사람이 `exports/docs/`나 맞는 채널로 재배치하는 것, 사람이 승급하지 않기로 하고 지우는 것이다. 나이 기한은 없다. 이 절은 `sources/`와 `context/` 문서의 `source_refs`나 `derived_from`이 아직 존재하는 `inbox/` 경로를 가리키면 lint가 실패해야 한다고 적는다. engram은 이 검사를 옮기지 않았다. 이유와 결정할 시점은 6절과 [0101](decisions/0101-upstream-inbox-exit-rule-is-recorded-as-unimplemented.md)에 있다.

### 4.4 wiki-graph-policy.md

**이 명세가 선언하는 것.** 관계 필드 여섯(`source_refs`, `derived_from`, `derived_context`, `related`, `supersedes`, `superseded_by`)과 그 방향을 정의한다. 단계별 링크 요구사항을 정하고, context 단계는 인접 문서가 있으면 `related`를 요구하며, MOC 작성 규칙을 둔다. 링크는 의미 있을 때만 걸라고 못 박는다.

**코드로 강제하는 것.**

| 규칙 ID | 등급 | 판정 |
|---|---|---|
| `link.broken` | warn | 위키링크가 가리키는 문서가 위키에 없음 |
| `graph.orphan` | warn | 들어오는 관계와 나가는 관계가 모두 없음. `inbox` 문서는 기본 범위에서 판정하지 않는다([0091](decisions/0091-metrics-count-only-what-the-user-can-act-on.md)) |
| `graph.empty-provenance` | warn | `context` 문서의 `source_refs`가 빈 배열. 키가 없으면 `frontmatter.missing-field`가 잡는다([0073](decisions/0073-provenance-must-not-be-empty.md)) |

고아 판정은 관계 필드(`derived_from`, `derived_context`, `source_refs`)를 위키링크와 같은 기준으로 센다. `promote`가 `sources/` 문서에서 파생을 만들 때 `derived_from`과 `derived_context`를 양방향으로 기록하므로([ADR 0022](decisions/0022-promote-moves-inbox-derives-sources.md)), 파이프라인의 산출물을 검사기가 못 보면 안 된다. `source_refs`도 같은 자리에서 채운다([0073](decisions/0073-provenance-must-not-be-empty.md)).

**설정으로 열어 둔 것.** `related`, `source_refs`, `derived_from`, `derived_context` 속성의 on/off. `derived_context`는 source 단계의 필수 필드가 아니다. upstream이 2026-12-18에 손으로 채우는 규칙을 폐지했고 역방향은 계산해서 얻는다([0112](decisions/0112-source-derived-context-is-no-longer-required.md)). `promote`가 값을 쓰는 동작은 그대로다.

**사람에게 남긴 것.** 링크를 걸 만한 의미가 있는지의 판단, MOC를 만들고 갱신하는 시점, `supersedes`와 `superseded_by`는 속성에 없어서 6절의 미이행 항목이다.

### 4.5 taxonomy.md

**이 명세가 선언하는 것.** 입력 채널, 지식 유형, 민감도, 스코프의 초기 분류를 정의한다. 오직 `public-reference`와 안전한 `internal` 자료만 승급 후보로 삼으라고 적혀 있다. 캡처 시점에 스코프를 억지로 분류하지 말고 모르면 `unknown`을 쓰라고 한다.

**코드로 강제하는 것.**

| 규칙 ID | 등급 | 판정 |
|---|---|---|
| `taxonomy.forms` | error | `form` 값이 `forms` 폐쇄 집합에 없음 |
| `taxonomy.topics` | warn | `topics` 값이 설정에 정의되지 않음. 개방 집합이라 경고만 |

승급 후보 제한도 코드가 읽는다. `sensitivity` 축이 켜져 있고 값이 `restricted`나 `private-local-only`이면 `promote`와 `new`가 `context` 승급을 거절한다([0069](decisions/0069-secrets-and-sensitivity-block-promotion-and-export.md)). `--to sources`는 막지 않는다. 노출 판정에서 이미 닫혀 있다.

**설정으로 열어 둔 것.** `topics`(개방 집합), `forms`(폐쇄 집합), `types` 집합. 미정의 값이 오류냐 경고냐로 갈리는 것이 두 집합의 차이고, 이 구분이 이 명세의 "초기 분류"가 위키마다 자라는 방식이다. 민감도와 스코프의 허용 집합은 `engram.yaml` 키가 없이 코드에 고정되어 있다.

**사람에게 남긴 것.** 무엇이 민감한가의 판단. 문서에 어떤 민감도 값을 붙일지 정하는 일은 여전히 사람의 몫이고, 코드는 확정된 값만 읽는다. "오직 public-reference와 안전한 internal만 승급 후보"라는 문장의 값 경계를 코드가 읽을 뿐 값 자체를 정하지 않는다. 스코프 미결정을 `unknown`으로 남기는 관행은 코드가 값으로 허용하는 것일 뿐 검사 대상이 아니다.

### 4.6 ingest-rules.md

**이 명세가 선언하는 것.** 기본 입력 절차 여섯 단계를 정한다. 채널을 식별하고, 원본을 `sources/`에 보존하고, 처리 노트를 `inbox/`에 만들고, 남을 사실을 뽑고, 중복과 충돌을 확인하고, 승급 대상과 제목을 제안한다. 채널별로 남길 메타데이터를 정하고, 음성 원본은 커밋하지 말고 전사와 요약만 남기라고 정한다.

**코드로 강제하는 것.** 문서 단위 규칙은 없다. 절차의 두 단계가 커맨드로 굳어 있다. `capture`가 검증 없이 `inbox/`에 받는 3단계이고, `source`가 원본 필드를 확정해 `sources/`에 두는 2단계다. 나머지 단계는 판단을 포함하므로 커맨드가 대신할 수 없다.

**lint의 기본 판정 범위도 이 명세를 따른다.** `lint`는 기본으로 `inbox/` 문서의 스키마 판정을 하지 않고 `--include-inbox`로 연다([0070](decisions/0070-lint-skips-inbox-by-default.md)). 붙여 넣는 시점에 스키마를 요구하면 이 명세의 capture-first와 충돌하기 때문이다. 관문은 승급 시점의 한 번뿐이다. 고아 판정도 같은 이유로 `inbox` 문서를 기본 범위에서 뺀다([0091](decisions/0091-metrics-count-only-what-the-user-can-act-on.md)). 갓 받은 자료가 아무 데도 안 이어진 것은 정상이기 때문이다. `link.broken`은 어느 쪽이든 `inbox`를 본다.

**설정으로 열어 둔 것.** `source_channel` 속성. `source`의 `--channel` 플래그가 이 값을 받는다. 문서 종류 집합(`types`)도 위키별로 넓힐 수 있다.

**`sources/`는 원본과 정제본을 함께 담는다.** 이 명세가 원본 보존(2단계)과 처리 노트 작성(3단계)을 나눠 놓았지만, 실물에서는 정제된 요약도 `sources/`에 남는다. upstream `sources/README.md`가 그 성격을 "지식 문서일 필요가 없다. 승급된 context 를 나중에 검증하기 위해 존재한다"고 적었다. engram은 디렉토리를 나누지 않고 `type`으로 가른다. `source-raw`가 원문 그대로이고 `source-summary`가 정제본이다([ADR 0051](decisions/0051-sources-holds-originals-and-refined-summaries.md)).

**사람에게 남긴 것.** 6단계 중 판단 단계 전부(남을 사실 뽑기, 중복 확인, 승급 대상 제안). 채널별 메타데이터 선호(Teams는 회의 제목과 참가자, Slack은 스레드와 permalink)도 남아 있다. 원본 음성을 보존할지 결정하는 일과 `sources/raw-private/` 운용도 이 명세의 범위다. upstream이 `inbox/<channel>/` 하위 디렉토리를 만드는 것과 달리 engram은 채널을 플래그 값으로만 남긴다.

### 4.7 security-rules.md

**이 명세가 선언하는 것.** 커밋 금지 항목(자격증명, API 토큰, 개인 키, 세션 쿠키, 불필요한 개인 식별 정보, 통제 안 된 원본 반출, 편집 없는 고객 민감 정보)을 나열한다. 민감 원본은 gitignore 된 `sources/raw-private/`에 두라고 하고, Git에 올라가지 않는 경로(`private/`, `sources/raw-private/`, `.local/`)는 개인 클라우드로 미러링하지 말라고 정한다. 2026-09-25 개정으로 미러는 `sensitivity` 값으로 거르지 않는다. 미러되는 파일이 이미 비공개 저장소에 있어 노출 범위가 넓어지지 않는다는 판단이다. engram은 미러를 다루지 않으므로 이 개정은 코드에 닿지 않는다.

**코드로 강제하는 것.** 2026-08-19까지 없었다. 이 명세는 engram이 가장 적게 옮긴 명세였다. [0069](decisions/0069-secrets-and-sensitivity-block-promotion-and-export.md)가 그 자리를 채웠다.

| 규칙 ID | 등급 | 판정 |
|---|---|---|
| `security.secret` | error | 문서에서 시크릿으로 보이는 문자열. PEM 개인키 헤더, AWS 액세스 키, GitHub 토큰, Slack 토큰, Bearer 헤더, 홈 경로 여섯 패턴 |

시크릿이 든 문서는 승급과 반출에서도 막힌다. `promote`가 `context`와 `--to sources` 어느 쪽으로도 올리지 않고, `export`가 아무 파일도 쓰지 않고 거절한다. 판정 함수는 `internal/secret` 하나이고 세 커맨드와 `lint`가 같은 것을 부른다.

**설정으로 열어 둔 것.** `sensitivity` 축뿐이다. 값의 종류는 `schema.allowed-value`가 검사하지만 그 값이 무엇을 지키는지는 이 명세의 약속이다.

**사람에게 남긴 것.** 여섯 패턴 밖의 시크릿 판별과 커밋 금지 목록의 나머지 실천. 이 저장소 자체가 공개 경계를 지키는 장치(`private/` 디렉토리와 경계 검사 스크립트, git hook)를 갖고 있으나 그것은 저장소의 운용 규칙이지 engram 바이너리의 기능이 아니다. 위키 사용자의 커밋 내용은 engram이 검사하지 않는다.

### 4.8 어느 명세에도 없는 engram 고유 규칙

세 규칙은 7종 어디에도 선언되어 있지 않다. engram이 운영 경험에서 스스로 넣은 것이다.

| 규칙 ID | 등급 | 근거 |
|---|---|---|
| `gate.deferred` | warn | 링크 가능한 대상 문서 자체가 부족해 게이트를 유예한다. 갓 만든 위키의 고립은 결함이 아니라 시작이라는 판단이다([ADR 0021](decisions/0021-gate-deferral-when-targets-are-scarce.md)) |
| `body.max-lines` | warn | 문서 줄 수가 `max_lines`를 넘으면 경고한다 |
| `wiki.broad-topic` | warn | 한 주제가 전체 문서의 `broad_topic_pct` 퍼센트를 넘게 붙으면 위키 단위 진단을 낸다 |

### 4.9 계약 밖의 규범 문서

**여기까지 4절이 다룬 일곱은 upstream이 스스로 "계약 파일"로 선언한 것이다.** upstream `AGENTS.md`가 괄호 안에 파일명을 나열하고 `scripts/upstream-sync.py`가 그 선언을 파싱해 대상 목록을 얻는다. 목록을 이 저장소에 박지 않는 것이 [ADR 0029](decisions/0029-upstream-vendoring-and-parity-execution.md)의 결정이다. `terminology-normalization.md`는 선언 안에 있으나 사전 전체가 조직 어휘라 공개 경계에서 제외한다.

**그런데 계약 선언 밖에도 규범문이 있다.** 단계 디렉토리의 `README.md`와 upstream `AGENTS.md` 본문이다. 서술이 아니라 "Put material here when...", "Keep this layer small... source-backed" 같은 지시문이다. 이들은 upstream의 `meta/CHANGELOG.md` 규율 대상이 아니므로 **바뀌어도 통보되지 않는다.** 그래서 계약 파일처럼 고정하지 않고 여기에 내용을 옮겨 적는다. 갱신은 사람이 확인할 때 한다.

**이 절이 뒤늦게 생긴 경위를 적어 둔다.** 핸즈온 4단계를 실제 에이전트로 검증하다가 `inbox`의 탈출 경로가 셋이라는 것이 `inbox/README.md`에만 적혀 있음을 발견했다. 계약 파일 일곱만 보고 있었기 때문에 그때까지 몰랐다.

#### inbox/README.md

**이 문서가 선언하는 것.** `inbox/`를 "처리 대기열이며 장기 보관소가 아니다"로 정의한다. 넣는 조건은 분류, 검증, 중복 제거, 승급 넷 중 **하나라도 아직 안 된 것**이다. 채널별 하위 디렉토리 여덟(`teams/`, `slack/`, `confluence/`, `jira/`, `voice-memos/`, `mobile/`, `web/`, `manual/`)을 둔다.

**나가는 길이 셋이다.**

> - delete the inbox item if it has no long-term value
> - move evidence to `sources/` if it should be traceable
> - promote durable knowledge to `context/`

**코드로 강제하는 것.** 셋 중 하나뿐이다. `promote`가 `inbox`에서 `context`로 옮긴다([ADR 0022](decisions/0022-promote-moves-inbox-derives-sources.md)). 삭제는 사용자가 파일을 지우면 되고 커맨드가 없어도 성립한다.

**셋이 다 열려 있다.** `promote`가 `context`로 올리고, `promote --to sources`가 증거를 옮기며([ADR 0058](decisions/0058-promote-to-sources-moves-evidence.md)), 삭제는 파일을 지우면 된다. 가운데 길은 이 README를 읽고 나서야 만들어졌다. 그전에는 실제 에이전트가 `engram source ... < inbox파일`이라는 잘못된 우회를 두 번 지어냈다. 프론트매터가 본문에 박히고 `inbox` 원본이 남아 같은 내용이 두 곳에 생겼다.

**upstream이 이 절을 고쳤다(2026-09-13).** `Completion`이 위 인용문 대신 초안이 `inbox/`를 떠나는 세 경우를 적는다. 승급 커밋이 초안을 `source_refs`나 `derived_from`으로 가리키고 같은 커밋에서 `archive/<channel>/`로 옮기는 것, 사람이 `exports/docs/`나 맞는 채널로 재배치하는 것, 사람이 승급하지 않기로 하고 지우는 것이다. 초안은 `sources/`로 옮겨지는 것이 아니라 `sources/` 문서를 만드는 재료가 되고 원본은 `archive/`에 남는다. 위 인용은 개정 전 문구다. 규칙의 본문은 계약 파일인 `promotion-rules.md`가 갖게 되었으므로 4.3절과 6절이 다룬다.

**차이.** upstream은 채널별 하위 디렉토리를 두고 engram은 `source_channel` 속성 값으로만 남긴다. 4.6절에 이미 적은 차이다.

#### sources/README.md

**이 문서가 선언하는 것.** "provenance and evidence를 담는다. 좋은 지식 문서일 필요가 없다. 승급된 `context`를 나중에 검증하기 위해 존재한다." 하위 구조로 `manifests/`, `transcripts/`, `summaries/`를 제안한다.

**반영 상태.** [ADR 0051](decisions/0051-sources-holds-originals-and-refined-summaries.md)이 이 문서를 인용해 `source-raw`와 `source-summary`를 갈랐다. 디렉토리를 나누지 않고 `type`으로 가른다. **이 README는 계약 밖이지만 이미 반영되어 있다.**

#### context/README.md

**이 문서가 선언하는 것.** `context/`를 "promoted knowledge"로 정의하고 **"Keep this layer small, current, and source-backed"**를 요구한다. 버킷 여섯(`concepts/`, `projects/`, `systems/`, `decisions/`, `procedures/`, `people/`)과 문서 형태 규약을 둔다.

> ```markdown
> # Title
>
> > One-line judgment or reusable conclusion.
>
> ## Context
> ## Current Understanding
> ## Evidence
> ## Related
> ```

**코드로 강제하는 것.** 없다.

**미반영.** **`source-backed` 요구가 강제되지 않는다.** `context` 단계의 필수 필드에 `source_refs`가 들어 있지만 **키가 있는지만 보고 값이 비었는지는 보지 않는다.** 그래서 `source_refs: []`인 `context` 문서가 lint를 통과한다. `promotion-rules.md`의 "the source is known"과 같은 규칙이며 그쪽도 강제되지 않는다(5절).

**사람에게 남긴 것.** 버킷 여섯은 engram의 `type` 값(`concept`, `project`, `system`, `decision`, `procedure`)과 대체로 대응하지만 `people/`은 대응이 없다. 문서 형태 규약은 강제하지 않는다. 게이트가 형식을 막지 않는다는 원칙과 충돌하기 때문이다([ADR 0040](decisions/0040-gate-follows-the-directory-not-the-declaration.md)).

#### upstream AGENTS.md

**이 문서가 선언하는 것.** 계약 파일 목록과 `meta/CHANGELOG.md` 규율, 그리고 본문에 **Ingest Workflow 일곱 단계**를 둔다.

> 1. Put new material under the matching `inbox/<channel>/` folder.
> 2. Extract stable provenance into `sources/`.
> 3. Summarize the material into a draft.
> 4. Check for duplicates or conflicts with existing `context/`.
> 5. Promote only durable knowledge into `context/`.
> 6. Update `index.md`.
> 7. Append the change to `log.md`.

같은 문서가 다른 절에서 파이프라인을 `inbox→sources→context`로 표기한다.

**`meta/ingest-rules.md`와 순서가 어긋난다.** 그쪽은 `sources` 보존(2단계)이 `inbox` 노트 작성(3단계)보다 앞이고, 이쪽은 `inbox` 투입(1단계)이 `sources` 추출(2단계)보다 앞이다. **upstream 안에서 두 문서가 다르게 적었다.** 둘 다 두 자리 모두에 무언가가 남는다는 점은 같다.

**미반영.** 6단계(`index.md` 갱신)와 7단계(`log.md` 기록)에 해당하는 것이 engram에 없다. 색인을 자동으로 고치지 않는 것은 의도된 선택이다(색인이 전부를 가리키면 고아 판정이 무력해진다). `log.md`는 upstream 고유 운영 로그다.

#### agents/README.md, mirror/README.md

**engram의 범위 밖이다.** `agents/`는 프롬프트와 워크플로 보관 규약이고 `mirror/`는 iCloud Obsidian 미러 운용 규약이다. engram은 둘 다 다루지 않는다. `mirror/README.md`에는 사용자 홈 경로가 들어 있어 공개 경계 대상이기도 하다.

#### pin/prompts/items.md

**이 문서가 선언하는 것.** 에이전트가 바뀐 위키 문서에서 할 일과 상대 약속을 찾는 지시다. 무엇이 일인지, 항목 하나의 크기(누가 무엇을 끝내면 닫히는가), 열린 항목 색인과 맞대는 방법, 변경 요청의 모양을 적는다. 맥락 세 칸은 `context.md`를 따른다.

**반영 상태.** 계약 파일이 아니라 upstream의 `meta/CHANGELOG.md` 규율 대상이 아니므로 **바뀌어도 통보되지 않는다.** engram은 이 지시를 따르지 않고 `internal/skills/SKILL.md`의 할 일 판단 절에 같은 취지를 따로 적는다. 갱신은 사람이 확인할 때 한다. `pin-rules.md`의 "위키 문서에서 할 일을 찾을 때" 절은 harness가 따라간다([0107](decisions/0107-harness-judges-pin-surfaces-and-pulls-only-the-page.md)).

#### 이 절에서 나온 미반영 규칙

| 규칙 | 출처 | 상태 |
|---|---|---|
| `inbox`에서 `sources`로 증거를 옮긴다 | `inbox/README.md` | **반영됨.** `promote --to sources` (ADR 0058) |
| `context`는 source-backed여야 한다 | `context/README.md`, `promotion-rules.md` | `source_refs`의 값이 비어도 통과 |
| 문서 형태 규약(한 줄 판단 + 네 절) | `context/README.md`, `promotion-rules.md` | 강제하지 않음. 의도된 선택 |

### 4.10 할 일 원장(Pin)

upstream은 지식 계층 옆에 할 일 원장 `pin/`을 운영한다. 이 규칙은 upstream이 계약 파일로 선언했으나 [0104](decisions/0104-upstream-pin-rules-are-held-out-of-the-harness.md)가 harness의 추적을 보류했고, [0107](decisions/0107-harness-judges-pin-surfaces-and-pulls-only-the-page.md)이 그 보류를 풀었다. engram은 위키 출처 하나만 옮기고 [0106](decisions/0106-pin-ledger-is-declared-by-ingest-commands-and-written-on-loopback.md)이 그 결정을 적으며, [0108](decisions/0108-pin-is-a-default-feature-created-by-init-and-refilled-by-rerunning-it.md)이 Pin을 기본 기능으로 개정했다. 사본은 engram이 기대는 절만 두며 `harness/upstream/pin-rules.md`다.

**같은 것.** 원장의 파일 형식, 쓰기 게이트의 검사, 세 요청 경로(`web`, `command`, `extract`)의 허용 연산 표, 거절 코드와 사유 문장, 상태의 형태와 값이다. 같은 입력을 upstream 파이썬과 `internal/pin`에 넣어 원장 파일이 바이트 단위로 같은지, 거절 코드와 사유와 상태가 같은지를 [harness/pin](../harness/pin/)이 견준다. 이 시험은 `ENGRAM_UPSTREAM`이 없으면 건너뛴다([0029](decisions/0029-upstream-vendoring-and-parity-execution.md)와 같다).

**일부러 달리하는 점.**

| 달리하는 점 | 이유 |
|---|---|
| 판단 대상은 `inbox`, `sources`에 문서가 들어가는 세 명령(`capture`, `source`, `promote --to sources`)뿐이다. upstream은 `context/`, `exports/docs/`의 바뀐 문서도 읽는다 | context는 결정된 사항이라 새 일이 생기는 곳이 아니다 |
| 근거는 지금 쓰는 문서 하나다. 경로, 단계, 날짜는 명령이 채운다 | 명령이 경로와 단계를 안다. 다른 문서를 잘못 가리킬 수 없다 |
| 프로젝트가 0개인 원장을 받는다 | 새 위키에는 프로젝트가 없다. upstream은 거절한다 |
| 화면에 쓰지 않기로 한 표현 아홉을 검사하지 않는다 | upstream 운영자의 화면 문체 규칙이다. "스팸 차단 목록 정리" 같은 정상 제목이 거절된다 |
| 상태의 주소를 지우지 않는다(`scrub_urls`) | upstream은 상태를 바깥 서버에 올리기 때문에 지운다. engram의 상태는 이 기계를 떠나지 않는다 |
| 문서가 옮겨지면 근거 경로와 새 일 제안의 근거 문장은 따라가되 인용문을 다시 대조하지 않는다 | `update`가 inbox 본문을 바꾸는 것이 정상 절차다. upstream 규칙대로면 승급 준비를 거친 문서의 경로 이동이 전부 거절된다. 인용은 쓴 시점의 기록으로 둔다 |
| 근거 문서 링크는 `serve`가 이미 보여 주는 문서(context)에만 단다. inbox, sources 근거는 제목, 경로, 절, 인용을 글자로 보인다 | upstream은 Obsidian 링크를 단다. engram에는 그 전제가 없다 |
| context 승급을 완료 신호로 읽지 않는다 | 일이 끝났다는 말은 그 뒤의 문서에 적힌다. 그 문서는 inbox나 sources로 들어오며 선언의 `propose`가 읽는다 |
| 미리알림, 캘린더, 질문 생성을 옮기지 않는다 | 운영 자동화는 옮기지 않는다([0102](decisions/0102-engram-stays-in-maintenance-and-adapts-to-the-learner-toolchain.md)) |
| 상위를 해제하는 문장이 "상위 없음"이다 | upstream은 파이썬 `str(None)`이 새어 "상위 None"이라 쓴다 |
| 상태를 파일로 두지 않는다. 읽을 때마다 원장에서 만든다 | 원장과 상태가 어긋나는 경우를 없앤다 |
| 쓰기 잠금이 `pin/.lock`이다. 30초가 지난 잠금은 버린다 | 세 요청 경로가 한 프로세스(`serve`)와 CLI로 나뉘어 같은 원장을 쓴다 |
| Pin 대화 회수 문서의 재추출 거절(`pin_thread_session`, `pin_thread_mixed`, `pin_thread_unknown`)을 옮기지 않는다 | 운영자 기계의 `threads.json`과 Hermes 세션 DB가 있어야 판정할 수 있다. 둘 다 engram에 없다([0110](decisions/0110-pin-follows-upstream-open-todo-and-closed-evidence-checks.md)) |
| 미리알림 우선순위와 중요도의 양방향 연동(`reminders` 경로의 `set_importance`, `config.reminder_write.priority`)을 옮기지 않는다. 항목 중요도 두 연산은 옮긴다 | 미리알림을 다루지 않으므로 `reminders` 경로가 없다([0111](decisions/0111-pin-follows-upstream-importance.md)) |
| 마무리 확인의 결과 찾기 회차(`close` 경로의 `close_mark`)를 옮기지 않고, 확인한 적 없고 완료 기록도 없는 끝난 일을 바로 묻는다. 마무리 확인 질문(`kind: closing`)은 하네스가 견주지 않는다 | 결과 찾기는 운영자 기계의 예약 작업이다. 회차가 없는데 `ask`만 기다리면 질문이 뜨지 않는다([0113](decisions/0113-pin-follows-upstream-close-check-due-guess-similar-and-delete-reason.md)) |
| 끝난 일의 위키 초안 완료 표시(`wiki_mark`)를 옮기지 않는다. `set_close_check`는 `off`만 받고 `pin_marked` 거절도 없다 | engram의 Pin은 `pin/` 밖의 문서를 고치지 않는다([0113](decisions/0113-pin-follows-upstream-close-check-due-guess-similar-and-delete-reason.md)) |
| 마무리 확인이 묻는 프로젝트의 기본값이 그 위키의 모든 프로젝트다 | upstream 기본값은 운영자의 프로젝트 셋이다 |
| 상태의 `off_days`가 늘 비어 있다 | 평일 공휴일 원천이 없다 |

**코드가 강제하는 것과 사람에게 남긴 것.** 선언이 없으면 쓰지 않고, `pin/`이 없는 위키(아직 갱신하지 않음)에서는 쓰지 않고 `init` 재실행을 안내하며, 선언의 요청이 하나라도 거절되면 문서도 쓰지 않는다. 선언은 수락, 상태 변경, 삭제를 낼 수 없다. 할 일인지의 판단은 에이전트가 하고 확정은 사람이 화면에서 한다. 에이전트가 `pin apply`로 제 제안을 수락하는 것은 코드로 막지 못한다.

## 5. 승급 규칙이 이 프로젝트의 핵심인 이유

`promotion-rules.md`를 열면 승급 기준이 열네 줄 남짓이다. 승급하라는 다섯 줄과 승급하지 말라는 네 줄, 그리고 승급 문서가 갖출 다섯이다.

승급하라는 줄은 이렇다.

> - the note answers a future question likely to recur
> - the source is known
> - the conclusion is stable enough to reuse
> - sensitive details are removed or scoped
> - duplicates/conflicts have been checked

이 중 기계가 판정할 수 있는 줄은 하나도 없다. "재발할 질문에 답하는가"는 판단이고 "결론이 안정적인가"도 판단이다. 기계가 확실히 셀 수 있는 것은 출력물 목록의 `related links` 한 줄뿐이다.

engram이 한 일이 정확히 이것이다. **열세 줄의 판단을 그대로 사람에게 남겨 두고, 셀 수 있는 한 줄만 골라 그것을 유일한 거절 사유로 만들었다.** `gate.min-wikilinks`가 거절 사유이고 나머지는 경고조차 되지 않는 이유다. 거절 조건을 늘리면 사용자가 게이트를 우회하는 순간 게이트가 무의미해진다.

세 갈래를 비교하면 이 선이 왜 핵심인지 드러난다.

| 도구 | 코드로 강제하는 것 | 결과 |
|---|---|---|
| 일반 노트 앱 | 없음 | 넣기만 하고 끝난다. 6개월 뒤 검색되지 않는 더미가 된다 |
| LLM으로 감싼 도구 | 승급 기준 전부를 코드 열에 넣으려 한다 | 같은 문서에 두 번 물으면 다른 답이 나온다. 게이트가 게이트가 아니게 된다 |
| engram | 셀 수 있는 한 줄만 | 결정론적인 것은 확실히 막고, 판단은 검토자에게 남는다 |

LLM으로 승급 기준 전부를 판정하게 하면 그 판정은 재현되지 않는다. 같은 문서를 두 번 심사해 다른 결론이 나오면 거절의 권위가 사라진다. 결정론 경계는 성능 문제가 아니라 게이트의 존재 조건이다.

## 6. 아직 옮기지 않은 것

숨기지 않고 적는다. 셋은 처음부터 확인된 것이고 넷째는 명세를 읽으며 확인했다.

| 항목 | upstream | engram |
|---|---|---|
| `supersedes` / `superseded_by` | wiki-graph-policy.md가 관계 필드로 선언 | 속성 14종에 없다 |
| `index` 단계와 MOC | `context/mocs/`를 별도 단계로 둔다 | 없다. 의도된 차이지만 실데이터에서 5건이 거절된다 |
| 단계 디렉토리 안의 비문서 파일 | 명세에 개념이 없다. 실데이터에는 `README.md`가 네 자리에 있다 | ~~없었다~~ `ignore_files`로 순회에서 뺀다([ADR 0036](decisions/0036-non-document-files-in-stage-dirs.md)) |
| security-rules.md 전체 | 커밋 금지 항목과 민감 자료 취급 | 코드로 강제하는 것이 하나도 없다. `sensitivity` 축만 있다 |
| ~~`indexable` 단계 기본값~~ | wiki-artifact-schema.md가 유형별 인덱싱 기본값으로 선언. upstream lint는 위반을 검사 | ~~강제 규칙이 없다~~ `schema.indexable-stage`가 검사한다([0071](decisions/0071-lint-checks-indexable-stage-and-deprecated-fields.md)). `archive`는 빠진다 |
| `agents/workflows/` 전체 | 에이전트 절차 명세. 텍스트 드롭 인테이크, 음성 메모 인테이크 등 | 대응표가 `meta/` 명세만 덮어서 **아예 보지 않았다**. 아래에 적는다 |
| `transcript`, `source-manifest` 종류 | wiki-artifact-schema.md 의 Artifact Types 표가 선언 | 기본 종류에 없다. `source-raw`가 전자의 일반형이고([ADR 0051](decisions/0051-sources-holds-originals-and-refined-summaries.md)) 후자는 개념 자체가 없다 |
| 자산 배치와 고아 자산 검사 | wiki-artifact-schema.md 의 `Assets` 절(2026-08-28). 자산은 참조 문서와 같은 층의 `assets/` 에 두고 아무 마크다운도 참조하지 않으면 고아로 FAIL 한다 | 없다. 순회가 마크다운만 보므로 자산 파일이 아예 보이지 않는다 |
| 설계 상태 필드 여섯과 검사 | frontmatter-schema.md 의 선택 필드(2026-11-11). `architecture_state` 폐쇄 집합, `baseline`과 `architecture_state` 조건부 필수 | 없다. 이 키는 모르는 키로 지나가며 lint 가 위반을 내지 않는다 |
| inbox 잔류 참조 검사 | promotion-rules.md 의 `Inbox Exit` 절(2026-09-13). `sources/`나 `context/` 문서의 `source_refs`와 `derived_from`이 아직 존재하는 `inbox/` 경로를 가리키면 FAIL 한다 | 없다. `promote`는 초안을 옮기므로 `inbox/`에 남기지 않고 이 상태를 스스로 만들지 않는다. 사용자가 `source --ref inbox/...`로 직접 적은 경우에만 생기며 그때 engram은 알리지 않는다 |

자산 배치는 2026-08-28 upstream 의 `Assets` 절로 생겼고 CHANGELOG 는 `binary-affecting` 이다. 그런데 이 규칙은 파일 존재를 본다. engram 의 순회는 확장자 `.md` 만 고르므로 자산은 걸리지 않고, 고아 검사를 넣으려면 문서가 아닌 파일을 열거하는 능력이 먼저다. 결정할 시점은 engram 이 위키의 구성 요소에 마크다운 아닌 파일을 포함하기로 할 때다.

`Inbox Exit` 절도 CHANGELOG 가 `binary-affecting` 으로 표시했고, upstream 의 `scripts/lint-frontmatter.sh`가 같은 날 잔류 참조 검사를 갖췄다. 임시 위키에서 같은 입력을 양쪽에 돌려 차이를 확인했다. `source_refs`가 아직 남은 `inbox/` 초안을 가리키는 `sources/` 문서에 upstream 은 FAIL 을 내고 engram `lint`는 위반을 내지 않는다. 초안을 `archive/`로 옮기면 upstream 이 통과한다. 넣으려면 먼저 정할 것이 둘이다. 하나는 고칠 길이다. `archive`는 `context` 문서만 받고 `update`는 `--force` 없이 `sources` 문서를 거절하므로 걸린 사용자가 쓸 커맨드가 없다. 다른 하나는 [ADR 0035](decisions/0035-stage-mismatch-severity-by-direction.md)의 원칙이다. 막는 등급을 고칠 길 없이 두지 않는다. 결정할 시점은 `inbox` 초안을 `archive`로 보존하는 커맨드를 만들 때, 또는 위 상태가 실제 위키에서 걸려 나올 때다. 근거는 [ADR 0101](decisions/0101-upstream-inbox-exit-rule-is-recorded-as-unimplemented.md)에 있다.

설계 상태 필드 여섯도 2026-11-11 CHANGELOG가 `binary-affecting`으로 표시했고 upstream `scripts/lint-frontmatter.sh`가 같은 날 검사 15줄을 갖췄다. 임시 위키에서 같은 입력을 양쪽에 돌렸다. 잘못된 `architecture_state` 값, `baseline` 누락, `baseline` 빈 값, `architecture_state` 없는 `entity_types` 넷에 upstream은 FAIL을 내고 engram `lint`는 위반을 내지 않는다. 코드를 바꾸지 않은 이유는 이 필드를 가진 문서가 없고, 한 도메인의 선택 필드라 값 사전 없이는 반쪽 검사가 되며, 규칙이 늘면 문서 수치와 `eject` 린터가 함께 움직이기 때문이다. 결정할 시점은 이 필드를 쓰는 위키를 engram으로 운영하는 사용자가 나타날 때, 또는 upstream이 범용 어휘로 올릴 때다. 근거는 [ADR 0103](decisions/0103-upstream-design-state-fields-are-recorded-as-unimplemented.md)에 있다.

`supersedes`와 `superseded_by`는 지금 사람이 `related`나 본문 링크로 대신 표현한다. 결정할 시점은 대체 이력을 코드가 다뤄야 할 때다. 폐기와 개정의 이력 관리가 `archive` 너머로 확장되거나, 동등성 검증에서 이 필드를 쓰는 문서가 걸릴 때다.

`index` 단계는 지금 `root_files`(`index.md`)가 색인의 자리를 대신한다. 색인 문서는 게이트와 고아 판정에서 의도적으로 뺀다([ADR 0019](decisions/0019-index-documents-outside-the-gate.md)). 실데이터의 MOC 문서 5건은 `artifact_stage: index` 값을 갖고 있어 engram의 허용 집합에서 거절된다.

같은 자리에서 성격이 다른 것이 함께 나온다. 실운영 위키 306문서에 engram을 돌리면 `schema.allowed-value`가 열다섯이고 그중 다섯만 `index` 단계다. 나머지 열은 `status: draft` 다섯, `trigger_mode: manual` 넷, `sensitivity: public` 하나이며 **셋 다 upstream 명세가 선언한 적 없는 값이다.** 명세는 `trigger_mode`를 `manual-prompt` 등 다섯으로, `sensitivity`를 `public-reference` 등 넷으로 못 박았다. 즉 이 열 건은 engram과 명세의 차이가 아니라 **upstream의 실제 위키가 자기 명세에서 흘러내린 것**이고 engram이 그것을 잡아낸 것이다. upstream 자체 lint는 `archive/`를 스캔하지 않는 등 검사 범위가 더 좁다. 결정할 시점은 동등성 검증에서 upstream 전용 규칙으로 남아 있는 위치 규칙(upstream의 `location.type-agreement`)을 정리하며 MOC를 받아들일지 한 번에 정할 때다.

security-rules는 지금 전부 사람과 저장소 정책에 남아 있다. 이 저장소의 공개 경계 장치는 있지만 그것은 engram의 기능이 아니다. 결정할 시점은 민감 자료가 실제로 섞이는 운영 환경이 생겼을 때다. `doctor`의 점검 항목 후보가 된다.

`agents/workflows/`는 4절의 대응표를 만들 때 범위 밖이었다. 대응표가 `meta/` 아래 규칙 명세 7종만 덮었기 때문이다. 절차 명세는 규칙이 아니라 에이전트에게 주는 순서라 성격이 다르다고 보았는데, 그 안에 **engram이 지켜야 할 계약**이 섞여 있었다.

가장 분명한 것이 텍스트 드롭 인테이크다. upstream은 `inbox/_drop/`에 아무 이름으로 원문을 던지면 에이전트가 채널과 날짜와 슬러그를 추론해 확인을 받고, **원본을 `sources/`에 보존한 뒤** 요점 draft를 `inbox/`에 만들고 그 폴더를 비운다. 원본 보존이 계약이다.

engram은 이 절차를 커맨드 둘로 이미 표현할 수 있다. `source`가 원본을 보존하고 `capture`가 draft를 만든다. **그런데 스킬 문서가 그 순서를 가르치지 않아서** 에이전트가 `capture` 하나만 부르고 원본을 버릴 여지가 있었다. 스킬 문서에 "큰 원문은 두 번 넣는다" 절을 더해 닫았다.

`inbox/_drop/`이라는 폴더 자체는 만들지 않는다. **그것은 커맨드가 없어서 생긴 우회로다.** upstream은 CLI가 없어 사용자가 큰 파일을 둘 자리가 필요했고, 위키 안에 위키가 아닌 파일이 놓이니 "lint 대상이 아니다"를 따로 선언해야 했다. engram에서는 파일이 위키 밖 아무 곳에 있어도 되고 에이전트가 경로로 읽는다.

실제로 확인한 것 둘을 적어 둔다. `inbox/_drop/`에 프론트매터 없는 마크다운을 두면 `frontmatter.missing`으로 `error`가 난다. engram이 그 하위 디렉토리도 문서로 훑기 때문이다. 반면 `inbox/<채널>/` 같은 중첩 디렉토리는 그대로 동작한다. 즉 빠진 것은 채널 구조가 아니라 **순회에서 빼는 디렉토리 개념** 하나다. 파일 단위로는 `ignore_files`가 있고([ADR 0036](decisions/0036-non-document-files-in-stage-dirs.md)) 디렉토리 단위는 없다. 위키 안에 드롭 폴더를 두겠다는 요구가 실제로 나오면 그때 `ignore_dirs`를 본다.

여기서 upstream 과 갈라지는 지점이 하나 남는다. upstream 의 드롭 절차는 **에이전트가 원본을 `sources/`에 보존한다.** engram 은 에이전트의 쓰기 경계를 `inbox`까지로 못 박았으므로([ADR 0043](decisions/0043-mcp-exposes-one-write-tool-and-omits-promote.md)) 에이전트가 `sources/`에 쓰지 않는다. MCP 도구 목록에도 `source`가 없다.

그래서 engram 에서 같은 일은 이렇게 나뉜다. 에이전트가 원문을 그대로 `capture` 해서 `inbox`에 넣고, 원본으로 확정할지는 사람이 `source`로 정한다. 원본이 사라지지 않는다는 결과는 같고 그것을 확정하는 주체가 다르다.

근거는 `--created`와 `--ref`다. 원본이 언제 쓰였고 어디서 왔는지는 **사실이어야 하는 값**이며 파일 안에 적혀 있지 않은 경우가 많다. 에이전트가 내용에서 짐작해 채우면 위키가 틀린 출처를 사실로 갖게 된다. ADR 0009 가 "정확도를 모르는데 날짜를 지어내게 만드는 스키마는 데이터를 오염시킨다"고 적은 것과 같은 자리다. 스킬 문서는 에이전트에게 `source` 커맨드를 **제안하고 멈추라고** 지시한다.

음성 메모 인테이크는 여정 2와 같은 자리이며 바이너리 밖 동선이다([ADR 0014](decisions/0014-llm-boundary-agent-drives-binary.md)).

`indexable`은 세 층으로 지켜진다. `promote`가 context 문서에 참을, `capture`가 inbox 문서에 거짓을 초기값으로 쓰고, `schema.indexable-stage`가 사람이 프론트매터를 고쳐 값을 비튼 문서를 잡는다([0071](decisions/0071-lint-checks-indexable-stage-and-deprecated-fields.md)). `archive`는 검사하지 않는다. 폐기 문서의 색인 자격은 노출 판정이 이미 정한다(ADR 0063).

**engram의 검색 색인에는 이 판정을 넣지 않기로 했다**([ADR 0061](decisions/0061-field-weights-and-what-the-index-is-not.md)). upstream의 `indexable`은 외부 RAG의 색인 자격 선언이고 engram의 `search`는 승급을 준비하며 `inbox`와 `sources`를 훑는 도구라 대상이 다르다. 남에게 도달하는 경로(`serve`, `export`)에서 민감도를 거르는 일은 `internal/expose`가 이미 하고 있다.

### 6.1 upstream 규범 문서 커버리지

upstream 감사 보고서 5개(A/B/C/D/E)를 바탕으로 규범 문서별 미해결 항목을 정리한다. 상세는 `docs/upstream-gap.md`를 참조한다.

| 문서 | 전체 항목 | 미해결 | 주요 미해결 항목 |
|---|---|---|---|
| **에이전트 절차** (A-agents.md) | 42 | 26 | 트리거 표 부재, `inbox/_drop/` 부재, 인입 시점 채널 추론 부재, 회의록 절 구조 부재, 음성 원본 커밋 금지 부재 |
| **스크립트** (B-scripts.md) | 41 | 28 | 대량 커밋 필터 부재, `indexable` 값 읽기 부재, 임베딩/시맨틱 검색 부재, 쿨다운 부재, 인바운드 링크 가중치 부재 |
| **결정/시스템/MOC** (C-decisions.md) | 40 | 27 | 검색 자격 판단 차이, 출처 증명 요구 약함, 색인 경계 차이, `supersedes`/`superseded_by` 부재, MOC 부재 |
| **절차 문서** (D-procedures.md) | 30 | 22 | 문서 유효 기간 부재, AI 산출물 보존 수준 부재, 출처 증명 약함, 시효 자료 필드 부재, 용어 정규화 부재 |
| **계약 파일** (E-contract.md) | 37 | 25 | `title` 필드 없음, inbox가 lint 범위, 마크다운 링크 파싱 부재, 템플릿 준수 부재, 한글 파일명 고정 차이 |
| **합계** | 190 | 128 | |

**카테고리별 분류:**

| 카테고리 | 항목 수 |
|---|---|
| 경계 (공개 경계, 보안, 민감도, 접근 제어) | 15 |
| 재발견 (재발견 루프, bridge, resurface, 색인) | 10 |
| 기능 (그 외 기능 구현, 인터페이스, 운용 절차) | 103 |

**중복 주요 문제:**

- `index.md` 자동 갱신 부재 (A5, B15, D1, E22, E27)
- `log.md` 기록 부재 (A6, D2, E22, E27)
- 대량 커밋 필터 부재 (B3, C3, E7)
- `indexable` 값 읽기 부재 (A8, B19, B29, C11, C12, E37)
- 임베딩/시맨틱 검색 부재 (B1, B14, C1, C7, D21)

**표 이후 해소된 것.** "임베딩/시맨틱 검색 부재"(B1, B14, C1, C7, D21)는 닫혔다. ADR [0074](decisions/0074-embedding-runs-in-pure-go-and-the-model-is-bge-m3-fp32.md)와 [0075](decisions/0075-embedding-attaches-to-the-document-and-each-axis-has-its-own-floor.md)가 `bridge`에 의미 축을 넣었고 [0078](decisions/0078-semantic-search-is-an-explicit-flag-that-only-consumes-the-cache.md)이 `search --semantic`을, [0076](decisions/0076-serve-shows-rediscovery-without-recording-it.md)이 `serve`의 재발견 화면을 더했다. 계산 자리는 `bridge` 하나이고 나머지는 캐시를 읽는다. 상세는 `docs/upstream-gap.md` R1에 있다.

이 커버리지 표는 2026-08-18 기준 감사 결과를 정리한 것이다. 상세 내용은 `docs/upstream-gap.md`에 각 항목별 upstream 규정, engram 대응, 영향, 출처를 포함하여 기록되어 있다. 감사 보고서 원본은 `private/upstream-audit-2026-08-18/`에 있고 gitignore 대상이라 커밋되지 않는다. 실체는 upstream `meta/engram/`에 백업한다([ADR 0033](decisions/0033-private-backup-and-fail-closed-boundary.md)).

### 6.2 왜 이 발견들이 이제껏 감지되지 않았나

**`scripts/upstream-sync.py`가 보는 범위가 좁다.** 그 스크립트는 upstream `AGENTS.md`를 **계약 파일 목록을 뽑는 데만** 쓰고, 변경분은 `meta/CHANGELOG.md`에서만 만든다. 그런데 `AGENTS.md` 본문의 규범문은 `meta/CHANGELOG.md`의 규율 대상이 아니다.

동기화 대상 밖에 있는 것은 아래와 같다. 6.1 표의 미해결 128건 가운데 대부분이 여기서 나왔다.

| 범위 | 성격 |
|---|---|
| `AGENTS.md` 본문 | 저장소 작업 계약. 문체, 특수문자, 커밋, inbox 경계 규칙이 여기 있다 |
| 단계 디렉토리 `README.md` | 각 단계가 무엇을 요구하는지. `inbox/README.md`가 [ADR 0058](decisions/0058-promote-to-sources-moves-evidence.md)을 낳은 자리다 |
| `meta/templates/` | 문서 형태를 규정한다. 승급 산출물의 절 구성이 여기 있다 |
| `scripts/` | **실제로 도는 규칙과 실측 상수.** 재발견 루프의 임계값 전부가 여기 있다 |
| `context/decisions/`, `context/procedures/`, `context/systems/` | 무엇을 해 보고 왜 버렸는지. 실측 근거가 여기 있다 |

**즉 이 발견 대부분은 구조적으로 감지될 수 없었다.** 4.9절이 "바뀌어도 통보되지 않는다"고 적어 둔 것이 이 상태이며, 그 절은 문제를 기록했을 뿐 해소하지 않았다. 동기화 범위를 넓힐지는 `docs/upstream-gap.md`의 항목과 함께 정한다.

## 7. 명세가 바뀌면 무슨 일이 도는가

[ADR 0005](decisions/0005-upstream-contract-and-harness.md)가 정하고 [ADR 0029](decisions/0029-upstream-vendoring-and-parity-execution.md)가 다듬은 3층 harness가 명세 변화를 다룬다.

| 층 | 답하는 질문 | 도구 |
|---|---|---|
| 명세 사본 고정 | 바뀌기 전에 규칙이 무엇이었나 | `harness/upstream/`, `harness/upstream.lock` |
| 변경분 감지 | 무엇이 바뀌었나 | `scripts/upstream-sync.py`, `private/deltas/` |
| 의존 표면 감시 | 우리가 기대는 것이 바뀌었나 | 파일별 `유지/갱신`, `harness/upstream/terminology-format.md`, Pin 표면의 `pin 판정` |
| 동등성 검증 | 반영이 맞았나 | `harness/parity`, `docs/parity.md` |

실제 명령 순서는 다음과 같다. 두 문서의 사용법에서 가져왔다.

```
# 1. 명세 사본을 갱신한다. lock의 SHA부터 upstream HEAD까지의 차이를
#    harness/upstream/에 다시 만들고 변경분을 private/deltas/에 남긴다.
python3 scripts/upstream-sync.py --upstream ~/Git/llm-wiki
python3 scripts/upstream-sync.py --upstream ~/Git/llm-wiki --check   # 쓰지 않고 미리 보기

# 2. 파일별 유지/갱신을 보고 판단한다. 갱신이 곧 "이 규칙 명세가 실제로
#    바뀌었다"이다. upstream 의 impact 표시를 읽지 않는다(ADR 0094).
#    private/deltas/ 의 CHANGELOG 발췌는 왜 바꿨는지를 읽는 맥락이다.
#    자동 반영은 없다.

# 3. 반영한 뒤 동등성 검증을 돌린다. 결과는 t.Log 로만 남으므로
#    사람이 docs/parity.md에 옮겨 적는다.
ENGRAM_UPSTREAM=~/Git/llm-wiki go test ./harness/parity/... -v
```

### 규칙이 바뀌었을 때 무엇을 함께 고치나

파일별 `갱신` 이 나오면 아래가 함께 움직인다. 하나를 빠뜨리면 판정이 어긋난 채 나간다.

| 순서 | 무엇 | 확인 |
|---|---|---|
| 1 | `upstream-sync.py` 로 명세 사본과 lock 을 맞춘다 | `--check` 가 전부 `유지` 로 바뀐다 |
| 2 | 무엇이 무엇으로 바뀌었는지 읽는다 | `git -C ~/Git/llm-wiki diff <이전lock>..HEAD -- meta/<파일>` |
| 3 | lint 규칙과 임계값을 고친다 | `internal/lint/`, `internal/config/` |
| 4 | 프리셋 기본값이 걸리는지 본다 | `engram.yaml` 의 임계값과 허용값 |
| 5 | 골든 스냅샷을 다시 만든다 | `go test ./harness -run TestLintGolden -update`<br>`go test ./harness/examples -update` |
| 6 | 전체 시험 | `go test ./...` |
| 7 | 동등성 검증 | `ENGRAM_UPSTREAM=~/Git/llm-wiki go test ./harness/parity/ -v` |
| 8 | 결과를 옮겨 적는다 | `docs/parity.md` |
| 9 | 결정을 남긴다 | 새 ADR + `docs/decisions/README.md` 색인 |
| 10 | 커밋 | 훅이 경계 검사와 ADR 검사를 돈다 |
| Pin | `--check` 마지막 줄 `pin 판정:`을 읽는다. `유지`는 할 일 없음, `화면만`은 스크립트가 가져온 화면을 시험 뒤 `main`에 직접 커밋, `PR`은 화면 외 표면이 바뀐 것이라 아래 Pin 절을 따른다 | `pin 판정:` 줄이 `유지`로 바뀐다 |

**5번의 골든 재생성이 위험한 자리다.** `-update` 는 기대값을 현재 출력으로 덮으므로 어떤 변경이든 초록으로 만들 수 있다. **재생성한 diff 를 반드시 읽는다.** 판정이 바뀐 것이 거기에 드러난다.

버전 태그는 이 절차에 포함하지 않는다. 규칙 변화가 곧 릴리스는 아니며, 태그는 [0042](decisions/0042-release-artifacts-and-workflow.md)대로 사람이 따로 붙인다.

### Pin이 바뀌었을 때

**Pin은 위 1번부터 10번과 따로 돈다.** `--check` 출력의 마지막 줄 `pin 판정:`이 갈래를 정한다([0107](decisions/0107-harness-judges-pin-surfaces-and-pulls-only-the-page.md)). 파일별 `갱신`과 `pin 판정`은 서로 독립이며, 둘 다 나온 회차는 각각의 갈래를 따른다.

| `pin 판정` | 뜻 | 할 일 |
|---|---|---|
| `유지` | Pin의 화면과 나머지 표면이 모두 같다 | 없음. lock만 맞춘다 |
| `화면만` | 화면 파일만 바뀌었다. 스크립트가 화면을 `internal/pin/web/template.html`로 이미 가져왔다 | `go test ./...`와 `go test ./harness/pin/`을 돌려 통과하면 `main`에 직접 커밋한다. 실패하면 PR로 돌린다 |
| `PR` | 화면 외 표면(상태 형태, 상태 값, 게이트, 상수, 화면 요청, 규칙 문서)이 바뀌었거나 견본에 돌지 못했다. 화면은 가져오지 않았다 | 아래 Pin 행을 따라 브랜치를 파고 PR을 연다. 머지는 사람이 한다 |

Pin 행. `pin 판정: PR` 회차에 함께 고치는 것이다.

| 순서 | 무엇 | 확인 |
|---|---|---|
| P1 | 어느 표면이 바뀌었는지 `갱신 pin <표면>` 줄로 읽는다. 화면 외 표면이 상태 형태와 상태 값이면 `internal/pin/derive.go`, 게이트이면 `internal/pin/apply.go`와 `check.go`, 상수이면 `internal/pin/consts.go`, 규칙 문서이면 `harness/upstream/pin-rules.md`의 변경분을 읽는다 | `git -C ~/Git/llm-wiki diff <이전lock>..HEAD -- scripts/pin meta/pin-rules.md` |
| P2 | upstream 동작이 바뀌어 견본이 지나지 않는 가지가 새로 생겼으면 `harness/pin/fixtures/batches`에 요청을 더한다 | 더한 요청이 upstream과 Go 양쪽에서 같은 결과를 낸다 |
| P3 | Go 구현을 고친다. 4.10의 \"일부러 달리하는 점\"에 드는 것은 견본에서 빼거나 `normalizeState`에 적고, 새 차이는 4.10에 행을 더한다 | `ENGRAM_UPSTREAM=~/Git/llm-wiki go test ./harness/pin/ -v`가 통과한다 |
| P4 | 화면을 가져온다. 스크립트가 PR 판정에서는 가져오지 않으므로 `--pull-page`를 쓴다 | `python3 scripts/upstream-sync.py --upstream ~/Git/llm-wiki --pull-page` 뒤 `go test ./harness/pin/ -run 'TestPinPageDumpDOM'` |
| P5 | 가져온 화면의 CSP 해시는 임베드한 파일에서 계산하므로 손댈 것이 없다. 크롬이 있으면 화면 기동을 확인한다 | `ENGRAM_CHROME`과 `ENGRAM_PLAYWRIGHT_CORE`를 주고 `go test ./harness/pin/ -run TestPinPageInChrome -v` |
| P6 | 전체 시험과 문서 | `go test ./...`, 새 ADR과 `docs/decisions/README.md` 색인, 4.10 갱신 |

가져온 화면이 경계 검사에 걸리면 스크립트가 이전 화면으로 되돌리고 실패한다. 입력 예시 문구에 실명이 들어온 경우가 그렇다. 화면은 engram에서 고치지 않고 upstream에서 고친다. 화면 파일 표시(`pin:config`, `pin:site`)가 없거나 둘 이상이어도 실패하며 이 경우도 upstream의 화면 구조가 바뀐 것이므로 사람이 본다.

### 이 절차를 누가 도나

[0095](decisions/0095-hermes-is-the-harness-agent-and-the-pr-is-the-approval-point.md)가 Hermes 주간 잡을 harness 에이전트로 정했다. 1번만 필요한 경우(파일이 전부 `유지`이고 `pin 판정`이 `유지`)와 `pin 판정`이 `화면만`인 경우는 잡이 직접 커밋하고 푸시한다. 판단이 없기 때문이다. 화면만 회차는 스크립트가 이미 화면을 가져왔고 시험이 통과한 뒤에만 커밋한다. 3번 이후가 필요한 경우와 `pin 판정`이 `PR`인 경우는 잡이 브랜치를 파고 PR 을 연다. **PR 머지가 사람의 승인 지점이다.**

```
```

동등성 검증은 지금 lint 위반 목록과 resurface 선정 순위 두 축을 가진다. upstream 저장소가 비공개라 환경변수가 없으면 건너뛰고 **공개 저장소의 CI는 항상 건너뛴다.** 비교 축을 늘리는 작업이 남아 있다.

한 가지 표기를 밝혀 둔다. **upstream은 자기 문서에서 이 파일들을 여전히 "계약 파일"이라고 부른다.** `upstream-sync.py`가 upstream `AGENTS.md`의 "계약 파일" 선언 문구를 그대로 파싱해 대상 목록을 얻으므로 저쪽 표기는 바뀌지 않는다. 이 저장소가 산문에서 "규칙 명세"로 부르기로 한 것과 충돌하지 않는다. 다음 사람이 표기가 어긋났다고 오해하고 고치려 들지 않도록 하는 주석이다.

## 관련

- [architecture.md](architecture.md) 동작 구조와 도식
- [design.md](design.md) 커맨드 체계와 설정
- [parity.md](parity.md) 동등성 검증 측정 결과
- [ADR 색인](decisions/README.md)
