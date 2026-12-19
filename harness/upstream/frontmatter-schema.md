<!-- upstream llm-wiki meta/frontmatter-schema.md 에서 가져왔다. 익명화 치환 6건을 적용했다.
     출처 커밋은 harness/upstream.lock 에 있다.
     손으로 고치지 않는다. scripts/upstream-sync.py 가 다시 만든다. -->
# Frontmatter Schema

> Frontmatter is the control plane for Obsidian, agents, and 검색 시스템.

## Purpose

Obsidian-facing markdown should not rely only on folder paths and body text. Frontmatter should carry the machine-readable state that agents and future indexers need:

- artifact identity
- quality level
- sensitivity
- source and workflow provenance
- graph relationships
- indexing eligibility
- review state

This lets the same markdown files work for human review in Obsidian, agent workflows in Codex/Claude, and retrieval governance in 검색 시스템.

## Required Fields By Level

### inbox stage. Inbox / Raw Capture

```yaml
---
type: inbox-note
artifact_stage: inbox
status: inbox
scope: unknown
sensitivity: private-local-only
source_channel:
trigger_mode:
workflow:
artifact_stage: inbox
indexable: false
---
```

### source stage. Source / Processed Evidence

```yaml
---
type: source-summary
artifact_stage: source
status: sourced
scope: unknown
sensitivity: internal
source_channel:
trigger_mode:
workflow:
artifact_stage: source
source_refs: []
derived_from: []
derived_context: []
related: []
tags: []
indexable: false
---
```

### context stage. Promoted Wiki Node

```yaml
---
type: procedure
artifact_stage: context
status: promoted
scope: mixed
sensitivity: internal
source_channel:
trigger_mode:
workflow:
artifact_stage: context
source_refs:
  - sources/manifests/example.md
derived_from:
  - sources/summaries/example.md
related:
  - "[[example-related-node]]"
tags:
  - llm-wiki
indexable: true
created: 2026-01-01
updated: 2026-01-01
---
```

## Field Definitions

| Field | Required | Meaning |
| --- | --- | --- |
| `type` | yes | Artifact type such as `decision`, `procedure`, `source-summary`, `agent-workflow` |
| `architecture_state` | optional | 설계 주장의 상태. `historical-design`, `observed-as-is`, `target-proposal`, `target-approved`, `target-rejected`. `status`와 별개 |
| `baseline` | when architecture_state exists | 주장의 문서, 논의, 관측 기준. 비어 있지 않은 문자열 |
| `entity_types` | optional | 문서가 다루는 설계 대상의 종류. 문자열 리스트, 개방 집합. 쓰면 `architecture_state` 필수 |
| `domain` | optional | `nbss-naming-map`의 도메인 키 리스트 |
| `layer` | optional | `nbss-naming-map`의 레이어 키 리스트 |
| `biz_codes` | optional | ESB 업무 코드 `<도메인>/<코드>` 리스트. 도메인 없는 값 금지 |
| `artifact_stage` | yes | `inbox`, `source`, or `context` |
| `status` | yes | `inbox`, `sourced`, `promoted`, `archived`, `superseded` |
| `scope` | yes | `work`, `personal`, `mixed`, `unknown` |
| `sensitivity` | yes | `public-reference`, `internal`, `restricted`, `private-local-only` |
| `source_channel` | yes | Origin channel such as `voice-memo`, `web`, `jira` |
| `trigger_mode` | yes | `manual-prompt`, `scheduled-automation`, `file-drop`, `mcp-fetch`, `script-import` |
| `workflow` | yes | Processing workflow such as `voice-memo-intake` |
| `artifact_stage` | yes | `inbox`, `source`, `context`, `agent-workflow`, `index` |
| `source_refs` | source stage/context stage | Evidence references |
| `derived_from` | source stage/context stage | Direct upstream artifact |
| `derived_context` | 선택(source stage) | Context nodes produced from this source. 2026-12-18부터 필수가 아니며 손으로 채우지 않는다. 역방향은 계산 인덱스에서 얻는다 |
| `related` | context stage | Meaningful wiki links |
| `tags` | recommended | Broad Obsidian grouping |
| `indexable` | yes | Whether 검색 시스템 may index this artifact |
| `created` | source stage 필수 / 그 외 recommended | 원본이 처음 기록된 날. 회의한 날, 문서가 쓰인 날이다. `YYYY-MM-DD` 또는 연월까지만 아는 경우 `YYYY-MM` |
| `sourced_at` | source stage 필수 | 이 wiki에 source로 편입된 날. git 최초 커밋일이 진실원이다 |
| `updated` | auto | 마지막으로 내용이 갱신된 날. pre-commit 훅이 `scripts/sync_updated_field.py --precommit`으로 스테이징된 문서에 이번 커밋의 날짜를 쓴다. 손으로 쓰지 않는다. 예외: `WIKI_LINK_ONLY=1` 환경에서 만드는 `wiki-link:` 커밋(재발견 링크 자동 반영, `related` 한 줄 추가뿐)은 내용 갱신이 아니므로 `updated`를 쓰지 않는다 |

## NBSS Knowledge Vocabulary

차세대 BSS/OSS(NBSS) 설계 문서에만 쓰는 선택 필드다. 근거는 `.superpowers/specs/2026-11-10-nbss-knowledge-vocabulary.md` 7.1절이다.

- 문서 형식 `type`과 설계 대상 `entity_types`를 섞어 쓰지 않는다.
- `architecture_state`는 폐쇄 집합이다. 값을 더하거나 빼면 계약 변경이다.
- `architecture_state`를 쓰면 `baseline`을 쓴다. `entity_types`를 쓰면 `architecture_state`를 쓴다.
- `status`는 wiki 처리 상태이며 설계의 채택, 기각, 실현 여부가 아니다. `historical-design`을 현재 구현 사실로 읽지 않는다.
- 같은 주제라도 `historical-design`, `observed-as-is`, `target-*`는 다른 문서로 둔다.
- `entity_types`, `domain`, `layer`, `baseline`의 값 목록은 `nbss-naming-map`의 값 사전에 두며 값 추가는 계약 변경이 아니다.
- `biz_codes`는 ESB 범위의 도메인/코드다. PO, NEXA 이름을 섞지 않고 대소문자를 고치지 않는다. 의미 대응은 `nbss-naming-map`의 행 상태와 `evidence_ref`로 판단한다.
- 코드 수준 관계(calls, called_by, depends_on, shares_table_with, participates_2pc)와 코드 객체별 문서를 만들지 않는다. kos-can 서버 또는 그 DB dump에서 조회한다.
- 사람이 판단한 이름의 의미 대응은 승인된 `nbss-naming-map` 한 문서에 모으고 `aliases` 사본을 만들지 않는다. kos-can의 현행 이름·라벨·관측은 DB가 원본이며 위키에 표 전체를 복제하지 않는다. 위키 표에는 필요한 식별자 참조와 대응 상태·근거만 남긴다.
- 승인된 이름 대응 표와 원칙·패턴의 관측 단서 표에서 로컬 Turtle facts를 한 방향으로 생성한다. 파생 facts는 편집하지 않으며 OWL이나 facts에서 context 문서를 역생성하지 않는다. OWL 어휘와 OBDA 매핑은 Git 파일이 원본이다. 근거는 `.superpowers/specs/2026-11-11-nbss-ontop-layer.md` 2·7·8.1절이며, 여섯 NBSS 필드와 기존 상태·승급 규칙은 바꾸지 않는다.
- 한 문서에 원칙이나 패턴이 여럿이면 원문 절 번호를 항목 ID로 붙인다.
- kos-can 관측을 인용할 때는 조회 시각(dump면 dump 파일명)과 받은 `exec_time`을 본문에 적는다.

### sources의 날짜를 두 개로 나눈 이유

`created`와 `sourced_at`은 서로 다른 사실이다. 이전 노트 앱에서 이관해 온 2021~2024년
자료가 54개 있는데, 편입일 하나만 남기면 "4년 전 자료"라는 사실이 사라진다.
반대로 원본 작성일만 남기면 언제부터 이 wiki가 그 자료를 알고 있었는지 모른다.

`sources/`에는 `updated`를 넣지 않는다. 원본 보존 계층이라 갱신되지 않으며,
오타 수정으로 `updated`가 최신이 되면 오히려 신선도를 오해하게 만든다.
`scripts/sync_updated_field.py`도 같은 이유로 `sources/`를 스캔하지 않는다.

백필과 신규 채움은 `scripts/backfill_source_dates.py`가 한다(멱등). `created`는
파일명 날짜 접두사에서, `sourced_at`은 git 최초 커밋일에서 가져온다.
`recorded_at`, `fetched_at` 같은 워크플로 고유 필드는 부가 정보로 그대로 두되,
날짜 질의의 기준은 `created`/`sourced_at` 두 개로 본다.

`review_after`(언제까지 유효한가)는 쓰지 않는다. 예측이라 지킬 수 없다.
실제로 2026-08-07 기준 값이 있던 63개 중 22개가 같은 날짜에 몰려 있었고,
이미 지난 것 2건에 대해 아무 조치도 일어나지 않았다. 대신 `updated`로
"최근까지 유효했다"는 사실을 남기고, 무의미해진 문서는 `archive/`로 옮긴다.

## Obsidian Usage

Obsidian Properties should expose these fields for filtering and review. Tags are useful for broad navigation, but relationship fields should use wikilinks where possible.

Useful Obsidian views later:

- promoted but missing `source_refs`
- `updated`가 오래된 context stage 문서 (archive 후보)
- `indexable: true` documents with restricted sensitivity
- workflow clusters by `workflow`

## 검색 시스템 Usage

검색 시스템 should treat frontmatter as the primary eligibility signal:

- include `artifact_stage: context` and `indexable: true`
- optionally include selected `artifact_stage: source` summaries for evidence retrieval
- exclude `artifact_stage: inbox`
- exclude `indexable: false`
- exclude sensitive material unless explicitly allowed

## Template Rule

Every new template in `meta/templates/` should include the required frontmatter fields for its quality level.

## Related

- [[wiki-artifact-schema]]
- [[wiki-graph-policy]]
- [[obsidian-operating-layer]]
