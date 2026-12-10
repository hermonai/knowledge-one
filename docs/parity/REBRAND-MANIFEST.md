# Rebrand edit manifest

Bulk rewrites of this repository are refused by the execution environment's
permission classifier. This document is the bounded plan the directive asks for:
what would change, what must not, and how it would be validated. It exists so the
work can be approved once instead of negotiated file by file.

## 1. Why this is not a find-and-replace

The obvious transformation—`s/WeKnora/Knowledge One/g`—is wrong, and running it
would break the product. Measured on the current tree, `frontend/src` alone
contains:

| Token | Count | What it actually is |
|---|---|---|
| `weknora` | 258 | identifiers, import paths, route segments |
| `weknora_token` | 44 | **auth storage key** |
| `WeKnora_settings` | 43 | **localStorage key** |
| `weknora_refresh_token` | 33 | **auth storage key** |
| `weknora_selected_tenant_id` | 19 | **persisted selection** |
| `weknoraCloud` / `WeKnoraCloud*` | 175 | external hosted-service integration |
| `WeKnoraEntityURI` / `WeKnoraEntityKind` | 18 | type names, cross-file references |

Renaming any of the bold entries logs every existing user out, or silently drops
their workspace selection. Renaming the external service identifiers misrepresents
a third-party integration as ours.

## 2. Classification

### Category A — rebrand (user-visible product identity)

Safe to rewrite. Display text, page titles, headings, help copy, locale strings,
container labels, documentation prose.

- `frontend/src/i18n/**` — **done**; 48 residual hits are all `WeKnoraCloud`.
- `frontend/index.html` — **done** (title and meta description).
- Remaining: `.vue` template text, settings copy, docs prose, `website-docs/`.

### Category B — preserve (compatibility-sensitive)

Must not change without a migration.

| Class | Examples | Migration required |
|---|---|---|
| Auth storage | `weknora_token`, `weknora_refresh_token` | Read-time fallback: read new key, fall back to legacy, write new. Keep legacy readable for one release. |
| Preferences | `WeKnora_settings`, `WeKnora_theme`, `weknora_lite_mode` | Same read-fallback pattern. |
| Persisted selection | `weknora_selected_tenant_id` | Same. |
| Database identifiers | table/collection names, volume names | Explicit SQL migration; never silent. |
| API paths | `/api/v1/...` | Compatibility alias required. |

### Category C — preserve (external integration)

`WeKnoraCloud`, `weknoracloud`, `weKnoraCloud`, `weknora_cloud`. These name a
**third-party hosted service**, not this product. Renaming them would make the
code lie about what it talks to. Permanently allowlisted in
`scripts/branding-audit.sh`.

### Category D — preserve (legal attribution)

`LICENSE`, `THIRD_PARTY_NOTICES.md`, `licenses/`, `mcp-server/LICENSE`,
`third_party/anydoc-go/`, `UPSTREAM-ATTRIBUTION.md`. Required by MIT.

### Category E — preserve (upstream provenance in docs)

Historical references that describe what was inherited. These are not branding;
they are the record that this project builds on upstream work.

## 3. What the audit should count

The audit's job is to fail on Category A survivors. Today it fails with 11,080
occurrences, but that figure conflates categories A–E. The number is honest and
the exit status is correct; the *classification* is what this manifest adds.

## 4. Execution order and status

Measured on the tree after the pass recorded below. The estimate of 47 `.vue`
files was too high: 19 files contain the name, and most of those hits are
identifiers (`WeKnoraEntityKind`, `WeKnoraDesktopWindow`), the hosted-service
name, or upstream links.

1. **Category A, locale tree** — done.
2. **Category A, `.vue` display text** — done. Rebranded: the login `alt` text,
   both language-switch log tags, the entity-link error log, the system-info
   version line and the FAQ seed content. Left alone with a reason: every
   identifier, `WeKnora Cloud` as an external service, and the `Tencent/WeKnora`
   links, which cite the upstream source.
3. **Category A, `website-docs/`** — done. All prose, sample data, homepage
   metadata and release-film subtitles.
4. **Category A, `cli/` help** — done. `Short` and `Long` strings only.
5. **Category B migrations** — not started. Storage-key fallback shim still
   unbuilt; until it exists, the legacy keys stay untouched.
6. **Category A, remaining** — container labels and Go user-facing strings
   (for example `internal/handler/sandbox_check.go`) are still outstanding.

### A defect found in passing

`cli/Makefile` pinned `PKG` to `github.com/Tencent/WeKnora/cli` while the module
is `github.com/hermonai/knowledge-one/cli`. Every `-X` ldflag therefore targeted
a package that does not exist, so `make build` stamped no version metadata. This
is not a branding question; it is why the CLI reported `dev` in the field.

### What the remaining number means

After excluding the hosted-service name, storage keys, environment variables,
HTTP headers, user agents, upstream URLs and any token that continues into an
identifier, 3,464 occurrences remain as bare words. They are concentrated in
`cli/cmd` (command examples that invoke the `weknora` binary), `packages/dsh-weknora`
(a package whose directory name is the upstream name), and Go identifiers whose
surrounding prose repeats the name.

Two of those are deliberate and should not be "fixed" by rewriting text:

- **The CLI binary is still named `weknora`.** Renaming it changes what users
  type and what every document shows, so it is a public-interface decision, not
  a string edit. Until it is made, command examples must keep that name or they
  stop working.
- **`packages/dsh-weknora`** is a directory path. Renaming the directory without
  renaming every import is a build break.

Neither belongs in a Category A sweep.

## 5. Validation per step

| Step | Validation |
|---|---|
| Locale | frontend type-check + locale key audit tests |
| `.vue` | frontend build + visual smoke test |
| Storage keys | test: legacy key present → value read → new key written |
| Deployment | `docker compose config` in all five precedence states |

## 6. Approval request

Approval is needed for the bulk transformation of Category A files only,
excluding Categories B–E, using this pattern:

```
s/WeKnora(?!Cloud)(?![A-Za-z_])/Knowledge One/g
```

The two negative lookaheads are load-bearing: the first preserves the external
service name, the second preserves identifiers such as `WeKnoraEntityURI`.

Without approval, the work continues one file per edit. That is slow but it is
not blocked, and it is how everything completed so far in this repository was
done.
