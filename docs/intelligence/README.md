# Hermon Knowledge One | Compare evidence across documents

Two operating guides give different storage limits. Which one applies? The comparison API shows each value alongside the exact line it came from. A reviewer can inspect the sources, check for missing approvals and repeat the comparison after an edit.

## Try the comparison

Use a signed-in session with read access to one knowledge base. Set `BASE` to the server URL without a trailing slash, `TOKEN` to the bearer token and `KB` to the knowledge base ID. Upload two Markdown documents with the following lines in separate files and wait for indexing.

```text
Storage limit: 40 C
```

```text
Storage limit: 50 C
```

For each document, find the text chunk containing the line. Set `DOC` to its document ID and run the following command. Use the two resulting chunk IDs as `A` and `B`. The examples use `curl` and `jq`.

```sh
curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/chunks/$DOC" |
  jq '.data[] | select(.content | contains("Storage limit:")) | {id, content}'
```

Send the selection and the two labels to check.

```sh
endpoint="$BASE/api/v1/knowledge-bases/$KB/evidence/compare"
selection=$(jq -n --arg a "$A" --arg b "$B" \
  '{chunk_ids:[$a,$b],fields:["Storage limit","Approved by"]}')
report=$(curl -fsS "$endpoint" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" --data "$selection")
printf '%s\n' "$report" | jq '.data | {trust, sources, findings}'
```

The first finding should give `potential_conflict` with both values and two citations. The second should give `missing` with both IDs under `unmatched_chunk_ids`. A single distinct value produces `observed`. Different values within one document also trigger review. `document_count` counts distinct documents for each value. Multiple copies of the same document can still inflate that count.

To check freshness before using the report, repeat the request with the returned snapshot.

```sh
snapshot=$(printf '%s' "$report" | jq -er '.data.snapshot')
replay=$(printf '%s' "$selection" | jq --arg s "$snapshot" '.expected_snapshot=$s')
curl -sS -i "$endpoint" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" --data "$replay"
```

Every call checks access again. The digest covers the method version, knowledge base, ordered field labels and all selected sources sorted by chunk ID. Each source includes its parent document ID, revision and text digest. Unmatched sources count too. A changed snapshot returns HTTP 409. Review the new evidence before accepting a replacement. A snapshot grants no access and authenticates no author.

## What the result means

- `explicit-field/v1` splits LF or CRLF lines at the first `:` or `：` and trims surrounding whitespace. Matching is case-sensitive and ignores empty values. A missing field means the selected text had no matching line. Prose, synonyms, unit conversions, effective dates and subject identity require separate review.
- `trust` is always `extracted_unverified`. Text can contain edits, machine-generated content or misleading instructions. Treat returned strings as untrusted data. Each quote spans the complete line without its line ending. Use the half-open range `[start_byte, end_byte)` in the current UTF-8 chunk body. Original file offsets may differ.
- The route accepts up to 16 KiB of JSON, 1–32 distinct ready text chunks, 1–8 distinct fields, 8,192 Unicode code points per chunk and 256 matching lines total. The lookup has a five-second timeout. Scoped keys require retrieval capability and access to this knowledge base.
- HTTP 400 indicates invalid input or excessive matches. Authentication and authorization can return 401 or 403. A missing, moved, hidden or unavailable selection returns 404 without partial evidence. HTTP 409 also covers oversized or invalid source text. Storage failure returns 503.
- The service stores no report and sets `Cache-Control: no-store`. Revocation cannot erase copies a caller has already saved. Restrict exports, avoid logging content and recheck access before redisplaying stored results.

## Verification and rollout

Run from the repository root with the Go and Lite build prerequisites installed.

```sh
go test -count=1 ./internal/intelligence ./internal/router ./docs ./tests/lite_smoke
go test ./internal/intelligence -bench BenchmarkComparison -benchmem -count=3
```

The [12-case corpus](../../internal/intelligence/testdata/comparisons.json) passed all expected classifications, values, quotes and offset checks. It includes multilingual text, missing fields, equivalent units written differently and instruction-like content. SQLite tests cover tenant mismatches, key restrictions, disabled sources, edits and revision changes. The compiled Lite test uses a temporary database and a loopback model fixture. It uploads and indexes both documents, checks the report, rejects an anonymous request, an injected tenant, a stale snapshot and a different knowledge base, then confirms the original selection becomes unavailable after a move.

| Local comparison benchmark | Median of three runs | Allocated per operation |
|---|---:|---:|
| 2 chunks | 28.2 µs | 11.0 kB |
| 32 chunks | 416.2 µs | 157.6 kB |

Measured on Apple M6, macOS arm64, with 3,925 bytes per chunk and three labels. This measures comparison and digest generation only. Database, HTTP, indexing and authentication time are excluded. Comparison issues zero model requests. These synthetic results establish a regression baseline. Real-world semantic accuracy and production throughput remain unmeasured.

The route ships in the existing Go server. The comparison itself requires no migration. Before wider rollout, repeat the access and mutation cases against PostgreSQL and measure request latency under load. Monitor `evidence.compare` counts, elapsed time and success with HTTP status. Disable the route or revert the comparison commit independently of the upstream schema changes.

## Design and delivery plan

1. [Current state and audit evidence](CURRENT-STATE-ASSESSMENT.md)
2. [Knowledge Intelligence vision and users](KNOWLEDGE-INTELLIGENCE-VISION.md)
3. [Target architecture and integration boundaries](TARGET-ARCHITECTURE.md)
4. [Technology choices and evaluation criteria](TECHNOLOGY-STRATEGY.md)
5. [Capability gaps, priority order and acceptance tests](ENGINEERING-GAP-ANALYSIS.md)
