# Hermon Knowledge One | Compare evidence across documents

Two operating guides give different storage limits. Which one applies? The comparison API shows each value alongside the exact line it came from. A reviewer can inspect the sources, check for missing approvals and repeat the comparison after an edit.

## Compare files in the document list

In one knowledge base, upload two Markdown files with the following lines in separate files and wait for indexing.

```text
Storage limit: 40 C
```

```text
Storage limit: 50 C
```

1. In **Documents**, select both files using the checkboxes and choose **Compare fields**. The action appears when the existing batch controls are available and at least two documents are selected.
2. Enter `Storage limit` and `Approved by` on separate lines. Use the exact labels, without the colon or the value.
3. Choose **Compare fields**. Under **Storage limit**, check the two quoted lines. Under **Approved by**, both documents show **No match**. Select a document name to open the source preview.
4. Choose **Check for changes** while the report is open to repeat access and freshness checks. If the sources changed, the old quotes disappear. Compare again to review the new text.

## Use the API

Set `BASE` to the server URL without a trailing slash, `TOKEN` to a bearer token with read access, `KB` to the knowledge base ID, and `A` and `B` to the two **document IDs**. The examples use `curl` and `jq`.

```sh
endpoint="$BASE/api/v1/knowledge-bases/$KB/evidence/compare"
selection=$(jq -n --arg a "$A" --arg b "$B" \
  '{knowledge_ids:[$a,$b],fields:["Storage limit","Approved by"]}')
```

For a narrower comparison, choose individual **chunk IDs** instead. Set `DOC` to each document ID and run the following command.

```sh
curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/chunks/$DOC" |
  jq '.data[] | select(.content | contains("Storage limit:")) | {id, content}'
```

Use the two chunk IDs as `A` and `B` to replace the document selection.

```sh
selection=$(jq -n --arg a "$A" --arg b "$B" \
  '{chunk_ids:[$a,$b],fields:["Storage limit","Approved by"]}')
```

Submit either selection.

```sh
report=$(curl -fsS "$endpoint" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" --data "$selection")
printf '%s\n' "$report" | jq '.data | {trust, sources, findings}'
```

The first finding should give `potential_conflict` with both values and two citations. The second should give `missing` with all selected chunk IDs under `unmatched_chunk_ids`. A single distinct value produces `observed`. Different values within one document also trigger review. `document_count` counts distinct documents for each value. Multiple copies of the same document can still inflate that count.

To check freshness before using the report, repeat the request with the returned snapshot.

```sh
snapshot=$(printf '%s' "$report" | jq -er '.data.snapshot')
replay=$(printf '%s' "$selection" | jq --arg s "$snapshot" '.expected_snapshot=$s')
curl -sS -i "$endpoint" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" --data "$replay"
```

Every call checks access again. The digest covers the method version, knowledge base, ordered field labels and all selected sources sorted by chunk ID. Each source includes its parent document ID, revision and text digest. Unmatched sources count too. Document snapshots also bind the selection mode. Adding an enabled text chunk invalidates the previous document snapshot even when it adds no matches. Existing chunk snapshots retain their original format. A changed snapshot returns HTTP 409. Review the new evidence before accepting a replacement. A snapshot grants no access and authenticates no author.

## What the result means

- `explicit-field/v1` splits LF or CRLF lines at the first `:` or `：` and trims surrounding whitespace. Matching is case-sensitive and ignores empty values. A missing field means the selected text had no matching line. Prose, synonyms, unit conversions, effective dates and subject identity require separate review.
- `trust` is always `extracted_unverified`. Text can contain edits, machine-generated content or misleading instructions. Treat returned strings as untrusted data. Each quote spans the complete line without its line ending. Use the half-open range `[start_byte, end_byte)` in the current UTF-8 chunk body. Original file offsets may differ.
- Supply exactly one selection. Use `knowledge_ids` for 1–8 documents with at most 128 enabled text chunks total, or `chunk_ids` for 1–32 specific chunks. Each selected document must be accessible, enabled and fully parsed, with at least one eligible text chunk. Pending indexing of an enabled text chunk blocks document comparison. Disabled chunks, deleted rows and generated summary chunks are excluded. Large selections fail without a partial result.
- The route accepts up to 16 KiB of JSON, 1–8 distinct fields of up to 256 bytes each, 8,192 Unicode code points per chunk and 256 matching lines total. The lookup has a five-second timeout. Scoped keys require retrieval capability and access to this knowledge base.
- HTTP 400 indicates invalid input or excessive matches. Authentication and authorization can return 401 or 403. A missing, moved, hidden or unavailable selection returns 404 without partial evidence. HTTP 409 also covers oversized or invalid source text. Storage failure returns 503.
- The service stores no report and sets `Cache-Control: no-store`. Revocation cannot erase copies a caller has already saved. Restrict exports, avoid logging content and recheck access before redisplaying stored results.

## Verification and rollout

Run from the repository root with the Go and Lite build prerequisites installed.

```sh
go test -count=1 ./internal/intelligence ./internal/router ./docs ./tests/lite_smoke
go test ./internal/intelligence -bench BenchmarkComparison -benchmem -count=3
(cd frontend && npm test -- src/views/knowledge/components/CompareFields.test.ts src/i18n/localeKeyAudit.test.ts)
```

The [12-case corpus](../../internal/intelligence/testdata/comparisons.json) passed all expected classifications, values, quotes and offset checks. It includes multilingual text, missing fields, equivalent units written differently and instruction-like content. SQLite tests cover tenant mismatches, key restrictions, disabled sources, edits and revision changes. The web tests exercise quote grouping, stale responses, invalid labels and edits while requests are pending. The compiled Lite test uses a temporary database and a loopback model fixture. It uploads and indexes both documents, checks the report, rejects an anonymous request, an injected tenant, a stale snapshot and a different knowledge base, then confirms the original selection becomes unavailable after a move.

| Local comparison benchmark | Median of three runs | Allocated per operation |
|---|---:|---:|
| 2 chunks | 53.7 µs | 11.0 kB |
| 32 chunks | 822.7 µs | 154.5 kB |
| 8 documents with 128 chunks | 3.62 ms | 628.7 kB |

Measured on Apple M6, macOS arm64, with 3,925 bytes per chunk and three labels. The largest case includes 256 matching lines. The same test process measured the previous comparison function from `ce5322a05` at 56.3 µs and 889.0 µs for the two smaller inputs. These timings vary with local load. This measures comparison and digest generation only. Database, HTTP, indexing and authentication time are excluded. Comparison issues zero model requests. These synthetic results establish a regression baseline. Real-world semantic accuracy and production throughput remain unmeasured.

The route ships in the existing Go server. The comparison itself requires no migration. Before wider rollout, repeat the access and mutation cases against PostgreSQL and measure request latency under load. Monitor `evidence.compare` counts, elapsed time and success with HTTP status. Disable the route or revert the comparison commit independently of the upstream schema changes.

## Design and delivery plan

1. [Current state and audit evidence](CURRENT-STATE-ASSESSMENT.md)
2. [Knowledge Intelligence vision and users](KNOWLEDGE-INTELLIGENCE-VISION.md)
3. [Target architecture and integration boundaries](TARGET-ARCHITECTURE.md)
4. [Technology choices and evaluation criteria](TECHNOLOGY-STRATEGY.md)
5. [Capability gaps, priority order and acceptance tests](ENGINEERING-GAP-ANALYSIS.md)
