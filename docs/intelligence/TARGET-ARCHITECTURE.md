# Target architecture | Evidence across the lifecycle

**Status** — architecture decision and staged design. Only the bounded comparison described in [the delivery plan](ENGINEERING-GAP-ANALYSIS.md) is the first implementation. The graph, model, memory and retrieval services remain independently usable.

| Layer | Owns | Must delegate |
|---|---|---|
| Foundation | Connector cursors, original artifacts, parse attempts, addressable source revisions, locator mapping, indexes | Interpretation and approval |
| Intelligence | Candidate claims, evidence links, scoped entity identity, comparison, inference, coverage and abstention | Access decisions and execution of side effects |
| Memory | Private episodes, reviewed shared knowledge, valid-time queries, supersession and dependency invalidation | Original source ownership |
| Knowledge agents | Research plans, extraction, curation, verification and handoff to Wish | General shell, scheduling, approvals and delivery to existing runtimes |
| Governance | Caller identity, grants, classification, retention, license, budget, audit and revocation | Semantic ranking |

## Domain contract

- A **source revision** belongs to one tenant, KB and document. A locator identifies a chunk revision and byte range in its returned UTF-8 text. Future variants include a page rectangle, sheet cell or time interval. Never substitute a chunk offset for a PDF byte offset.
- An **observation** records the locator, content digest, exact quote, method and version. Reference the source instead of making unrestricted copies. Record ingestion time separately from event time.
- A **claim** binds a subject, predicate, value, unit, qualifiers, context and optional half-open validity interval. Its identity is scoped. Match stable domain identifiers before aliases. Record unresolved identity separately. Each evidence link says support, challenge or context. Multiple chunks from one document contribute one document to diversity.
- An **inference** records premises, applied rule or model version and dependency versions. A **hypothesis** carries a test plan and missing evidence. A **review** is an append-only decision with actor, role, reason, time and exact evidence snapshot. External attestations include issuer, scope and expiry. Keep method, calibrated confidence and verification separate. Unknown confidence remains absent.
- A **knowledge asset** wraps reviewed assertions, contributor identities, rights, permitted uses, retention and export restrictions. Effective disclosure requires permission on every dependency. Missing redistribution terms block export. A federation handle carries an issuer-scoped reference and policy epoch, never a transferable read grant.

## Processing and release

1. Authenticate, resolve the caller independently from the execution tenant, then authorize the requested KB and capability. Enforce the same constraints in the domain service and the source query.
2. Ingest with idempotency keyed by source version, method and schema version. Capture parser spans before indexing. Keep current SQL rows authoritative and rebuild vector or graph projections when their inputs change.
3. Select candidates via explicit IDs for comparison, lexical search for identifiers, dense search for paraphrases or bounded graph paths for relations. Fan out only across authorized scopes. Record timeouts, partial retrieval, clipping and per-leg costs.
4. Re-read live evidence in one bounded query per scope. Reconstruct quotes, validate revisions and extract typed assertions. First release supports only explicit field lines. No LLM or graph dependency. Missing evidence is an answerable outcome.
5. Group assertions by subject and comparable context. Keep conflicting values visible. Future inference may join compatible time intervals and units, with a path and source per premise. Reject cycles, unknown units and out-of-scope joins. A verifier checks each conclusion independently. Agreement alone never confers review status.
6. Return coverage, evidence and unresolved questions. Before publishing a durable decision, repeat authorization and compare versions in a transaction. A stale source or reviewer conflict requires a fresh read. Existing tools handle confirmation of side effects.
7. On edit, delete, scope change or expiry, immediately filter invalid dependencies on reads. Queue projection cleanup and re-review through existing workers. Tombstones prevent stale jobs from resurrecting records. Purge evidence text when retention requires it, including caches and exports controlled by the service.

## Interfaces and storage

`POST /api/v1/knowledge-bases/{id}/evidence/compare` is the first read interface. Wish may call it after search with a retrieve-scoped key. Preserve the full report in the caller's approved workspace only when necessary. Re-send the field and selected IDs with the returned snapshot for a freshness check. It grants no authority. Keep the existing chat API unchanged. A future MCP adapter should call the same service with a resolved grant.

The first projection uses live chunks and returns a portable snapshot. It creates no persistent assertion table. For later review, add dual-dialect migrations for claims, evidence links, review events and a transactional outbox. Key every relation by tenant and KB. Use monotonically increasing revisions and compare-and-swap review writes. Do not store unredacted source bodies in logs. Limit working memory to a task, keep episodic history subject-bound, store organizational semantic facts only after review, and version procedural knowledge alongside approval policy.

Deployment stays in the Go server with the existing worker process. Lite uses SQLite and local files. Standard uses PostgreSQL, the configured queue and object store, plus optional remote retrieval and Neo4j. Split a component only after profiling shows distinct scaling or failure isolation requirements. Roll back the first feature by removing the route and its consumers. Future additive migrations require backup, read compatibility, staged backfill and restore rehearsal before any removal.
