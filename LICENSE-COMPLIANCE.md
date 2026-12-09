# Licence compliance

> This document records the obligations that apply to redistributing Hermon
> Knowledge One. It is not legal advice; it is an engineering inventory of what
> the build must ship.

## Primary licence: MIT

The inherited code is MIT-licensed. `LICENSE` in the repository root carries the
Tencent copyright line and the full MIT permission notice. Both are preserved
verbatim and must remain so in every redistribution, as MIT requires that the
copyright notice and permission notice accompany the software.

**Do not substitute a Hermon copyright line for the upstream one.** A
downstream fork may add its own notice *alongside* the existing one; it may not
replace it. Adding a Hermon line is deliberately deferred until the ownership of
the modifications is a settled legal question rather than an assumption made in
a build script.

## Third-party components

`THIRD_PARTY_NOTICES.md` enumerates the vendored components and their licences.
`licenses/` holds the verbatim texts. `scripts/copy-licenses.sh` assembles
checksum-verified source archives at packaging time; those archives are not
stored in the repository.

Container images include the bundle at `/app`. macOS builds include it in
`Contents/Resources`. Windows installers place it beside the executable. A
build that drops this directory ships the software without the notices it owes.

## Bundled modules with their own identity

| Module | Path | Note |
|---|---|---|
| `anydoc-go` | `third_party/anydoc-go/` | upstream module path `github.com/firecrawl/anydoc/go` is retained; it is not a Hermon component |
| MCP server | `mcp-server/` | carries its own `LICENSE` |

## Obligations checklist for a release

- [ ] `LICENSE` present, unmodified except for additive notices
- [ ] `THIRD_PARTY_NOTICES.md` present and current
- [ ] `licenses/` populated
- [ ] `mcp-server/LICENSE` present
- [ ] `UPSTREAM-ATTRIBUTION.md` present
- [ ] container image contains `/app` licence bundle
- [ ] no upstream copyright line removed by a branding pass

`scripts/branding-audit.sh` fails the build if a rebranding pass removes a
required notice.
