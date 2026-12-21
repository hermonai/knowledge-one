# Capability gaps and delivery sequence

Assessment at `47f4e0dd9`, before the Hermon comparison milestone. “Verified” describes a tested path. An adapter that has not been exercised against its provider remains unverified.

| Capability | Classification | Basis and next acceptance gate |
|---|---|---|
| K1 local text ingestion, search, SSE and history | Already implemented and verified | Real Lite process, temporary SQLite and a deterministic loopback provider passed before and after integration. Re-run on every milestone. |
| K1 enterprise connectors and native multimodal interpretation | Requires external integration | Reader tests and connector adapters exist. Exercise permission changes and image-to-region fidelity on licensed samples with a live connector. |
| K2 entity, relationship and wiki extraction | Implemented but incomplete | Graph jobs and document map checkpoints exist. Require labeled extraction and provenance precision before using generated edges as premises. |
| K2 shared assertion, revision and challenge model | Missing | No common contract across wiki, chunk, graph and memory. Start with explicit fields, source digests, disagreements and abstention. |
| K3 relationship exploration | Implemented but incomplete | Same-document evidence checks exist. Verify cross-document identity, temporal scope and edge invalidation. |
| K4 hybrid candidate retrieval | Already implemented and verified | English and Chinese Lite search exercised. Multi-store relevance and real reranker lift remain unmeasured. |
| K4 conclusion verification | Requires redesign | Prompt guidance and citation rehydration are useful but do not establish entailment. Require supported premises and an explicit gap report. |
| K5 personal recall and consolidation | Implemented but incomplete | Scoped subjects, tombstones and review API exist. Measure correction propagation across tasks. |
| K5 organizational decision history | Missing | Require version-bound review, denial after revocation and no promotion from personal memory. |
| K6 specialized research handoff to Wish | Requires external integration | Existing agent tools, MCP and SDK offer a boundary. Exercise a complete scoped caller flow with a real Wish instance before claiming interoperability. |
| K7 isolation, audit and budgets | Implemented but incomplete | Route, repository and model governance tests cover separate controls. Add adversarial joins, replay, partial responses, concurrent revocation and cost attribution. |
| K7 partnership exchange and license enforcement | Missing | Simulate two organizations, denial, expiry and retraction without sharing the raw index. |
| API contract regeneration | Architecturally present but not functional | The baseline generated-name annotation fails Swagger regeneration on the hyphenated module path. Restore the generation test before adding an endpoint. |
| Knowledge experience | Requires redesign | Existing KB and wiki flows are useful. Compare the time and errors of resolving conflicting evidence against those flows. |

## Priority by dependency

| Order | Deliverable | Exit test |
|---|---|---|
| P0 | Repair contract checks. Add scoped live comparison and an independent regression corpus. Put access enforcement here, ahead of federation. | Two documents with differing fields yield exact citations, no automatic verification, stale replay fails, inaccessible inputs disclose nothing. |
| P1 | Extract typed propositions with an optional constrained model and human correction. | Held-out field and relation F1, source span accuracy, negative and multilingual cases. Require gains over the deterministic control. |
| P2 | Feed hybrid candidates through premise validation and multi-hop reasoning. | Compare recall@10, supported answer rate and abstention against the current pipeline at equal spend. |
| P3 | Persist versioned reviews and dependent decisions. Introduce a minimal review UI here. | Edits, retractions and grants invalidate stale conclusions on the next read. Replay concurrent writes in SQLite and PostgreSQL. |
| P4 | Research workflow through Wish and standalone API, with independent verifier and approval. | No external action before consent. Reruns are idempotent and stay inside token and cost budgets. |
| P5 | Scoped entity alignment, time-aware edges and optional graph summaries. | Evaluate 1,000+ documents with duplicate names, incompatible dates, misleading paths and withheld evidence. |
| P6 | Rights-aware asset export and federation. | Two live domains, zero unauthorized returns, explicit failure on unavailable policy and reproducible withdrawals. |
| P7 | Consolidate explorer, memory, governance and developer views based on measured tasks. | Keyboard and narrow-screen completion, reduced time to resolve disagreements, no loss of source visibility. |

## Independent evaluation protocol

Freeze source bytes, split by document family and date, record grants and mutation sequences, then label expected answers, abstentions, direct spans, edges and acceptable proof paths independently of the extractor. Use two reviewers and adjudicate disagreements before testing generative systems. Treat each unauthorized output as a release failure. Track per-language and per-format slices and retain failure examples.

Record retrieval recall at k as relevant sources retrieved divided by all labeled relevant sources. Report supported assertions divided by all assertions, correct answers divided by all tasks, correct citations divided by issued citations, and precision/recall/F1 for fields, relationships and conflict flags. Score multi-hop tasks only if every premise is authorized and supported. For temporal memory, count correct current decisions after mutations and stale returns separately. Record p50/p95 latency, attempts, tokens, provider failures and total spend divided by successful tasks. Undefined ratios remain unreported. Compare paired runs on the same hardware and provider versions. Keep synthetic and real-world results separate.
