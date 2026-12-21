# Technology strategy | Decisions and experiments

Start with the installed stack. Each proposed replacement must beat a reproducible baseline at equal scope, budget and disclosure rules.

| Decision | Rationale, trade-off and admission test |
|---|---|
| Keep Go, Gin, dig, GORM and SQLite/PostgreSQL | They already carry caller identity, schema management and operational tooling. Use parameterized, dialect-portable projections. Compare both databases on identical deletion, Unicode and scope fixtures before promising parity. |
| Keep lexical, vector and rerank adapters | The existing fusion path supports multiple stores. Measure recall@10, nDCG@10, p95 and cost per correct answer. Only add a model reranker for ambiguous queries where quality gains justify latency. Use [pgvector](https://github.com/pgvector/pgvector) as a Standard candidate alongside existing engines, with filtered recall and index rebuild time in the evaluation. |
| Build evidence contracts internally | Hermon owns scope, validity, withdrawal, review semantics and abstention. Map sources, activities and reviewers to [W3C PROV-DM](https://www.w3.org/TR/prov-dm/) for export. Consider [SHACL](https://www.w3.org/TR/shacl/) validation for RDF interchange when a partner actually needs it. Neither requires a new service today. |
| Compare constrained model output to local extraction | Deterministic fields establish an inexpensive control. Evaluate [GLiNER](https://arxiv.org/abs/2311.08526) for domain labels against provider JSON extraction on multilingual, negated and redacted examples. Retain spans and permit rejection. Validate checkpoint license, memory footprint and offline packaging separately from library code. |
| Keep Neo4j optional | Use SQL for source membership and revision checks. Compare bounded graph paths against hybrid retrieval. Pilot [GraphRAG community summaries](https://arxiv.org/abs/2404.16130) only on corpus-wide questions. Measure rebuild cost and deletion latency before introducing additional derived copies. |
| Extend source locators and existing parsers | Pair OCR, visual regions and tables with the original page. Evaluate region overlap, numeric fidelity and extraction latency on representative drawings before selecting a CAD or video parser. Preserve the original artifact when extraction is unavailable. |
| Reuse model governance and the current MCP boundary | Meter retries and enforce workspace budgets through `internal/modelgov`. Prefer a narrow typed API over a duplicate agent scheduler. Treat secrets as per-session inputs. Test removal, expiry and redaction before connecting real providers. |
| Replace implicit trust in output text gradually | Compare direct QA to a pipeline that abstains when evidence is incomplete. Use [ALCE](https://arxiv.org/abs/2305.14627) to inform separate citation and answer measures. A correct quote and a supported inference are different judgments. |

## Selection and rollout

Use isolated trials on a frozen, licensed corpus. Split by source family and time. Blind reviewers to system identity. Block candidates with any forbidden disclosure, unsupported distribution terms, missing deletion path or inability to restore the previous index. Score remaining candidates on accuracy, latency, resource cost, operational reliability, integration effort and maintainer burden. Record exact library, model and weights versions, licenses and notices, release cadence, upgrade path and hardware. The papers above inform experiments. No new model, license grant or hosted dependency is assumed.

For federation, first implement a mock partner with signed, short-lived audience restrictions, revocation and filtered references. Exercise partial failure and membership changes before attempting real exchange. A shared vector index across organizations would complicate deletion, cost attribution and policy enforcement. Defer it.
