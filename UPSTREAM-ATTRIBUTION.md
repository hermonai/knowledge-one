# Upstream attribution

Hermon Knowledge One is derived from **WeKnora**, an open-source knowledge
management framework published by Tencent.

This file records the provenance of that derivation so the debt is visible
rather than buried in a rename.

## Provenance

| Field | Value |
|---|---|
| Upstream project | WeKnora |
| Upstream repository | `https://github.com/Tencent/WeKnora` |
| Upstream copyright holder | Copyright (C) 2026 Tencent |
| Upstream licence | MIT, with component notices in `THIRD_PARTY_NOTICES.md` |
| Source commit of this derivation | `3e7749a8d` |
| Derived product | Hermon Knowledge One (`hermonai/knowledge-one`) |

## What was inherited

The entire Go backend, the document-processing service, the frontend, the CLI,
the MCP server, the migration set, the deployment assets and the test suite are
inherited from upstream. Hermon's contribution in this cycle is:

- the module path migration to `github.com/hermonai/knowledge-one`;
- configuration-prefix canonicalisation with a compatibility alias;
- product branding in user-facing surfaces;
- original visual assets in `frontend/`;
- the compliance documents in this directory.

No inherited behaviour has been represented as original Hermon work.

## What must not be removed

The following are legal obligations, not branding, and are excluded from every
automated rebranding pass. Removing them would be a licence violation:

| Path | Obligation |
|---|---|
| `LICENSE` | the MIT permission notice and the Tencent copyright line |
| `THIRD_PARTY_NOTICES.md` | notices for every vendored component |
| `licenses/` | verbatim component licence texts |
| `mcp-server/LICENSE` | MIT notice for the MCP server component |
| `third_party/anydoc-go/` | its own upstream module identity and licence |

## What is intentionally left alone

Some occurrences of the upstream name refer to a *third-party service* rather
than to this product, and renaming them would misrepresent an integration:

| Identifier | Why it stays |
|---|---|
| `WeKnoraCloud*` types and configuration | they configure an external hosted service, not this product |
| upstream repository URLs in `THIRD_PARTY_NOTICES.md` | they name the actual source of inherited code |
| `https://weknora.weixin.qq.com` links in archived docs | they point at upstream documentation that we do not control |

## Historical integrity

This repository preserves upstream commit history. `git log` against the
pre-rebrand branch is the authoritative record of what was inherited and when.
