# Branding audit

Machine-readable companion to `scripts/branding-audit.sh`. The script is the
authority; this document explains how its verdict should be read and what the
current state is.

## How to run

```sh
scripts/branding-audit.sh            # full report, exit 1 if any unapproved
scripts/branding-audit.sh --quiet    # counts only
```

Exit status is the contract: `0` means every surviving occurrence is one the
project can defend.

## The four classes

A rebrand that deletes every occurrence of the upstream name would delete the
MIT copyright line, the third-party notices and the provenance record. That is a
licence violation, not a rename. So occurrences are classified, and only one
class is a defect.

| Class | Example | Verdict |
|---|---|---|
| **Legal attribution** | `LICENSE`, `THIRD_PARTY_NOTICES.md`, `licenses/` | must stay |
| **Provenance** | `UPSTREAM-ATTRIBUTION.md`, `LICENSE-COMPLIANCE.md` | must stay |
| **Third-party integration** | `WeKnoraCloud` config and types | must stay — it names an external hosted service |
| **Residual product branding** | UI text, README hero, CLI help, Docker image names | **defect** |

The first three are allowlisted in the script. Only the fourth counts against the
exit status.

## Current status

Measured on this branch after the module-path migration:

| Metric | Count |
|---|---|
| total occurrences | 11,640 |
| approved | 560 |
| **unapproved** | **11,080** |

**The audit therefore fails, and that is the correct result.** The module
migration is complete; the product-name pass is not.

## What is done

- Go module path migrated in all four modules (`go.mod`, `cli/`, `client/`,
  `docs/poc/docker-sandbox/`) and in every internal import. `go build ./...`
  passes.
- Configuration prefix canonicalised to `KNOWLEDGE_ONE_` with a documented
  `WEKNORA_` compatibility alias applied at startup
  (`internal/envfile/alias.go`, tested).
- Provenance and licence-obligation documents added.

## What remains

The user-facing product-name pass, which is a large mechanical edit across
roughly 3,700 files. It is not started. Until it lands, `branding-audit.sh`
exits non-zero and this document should not claim otherwise.

Priority order for that pass, highest first:

1. `README.md`, `README_CN.md`, `README_JA.md`, `README_KO.md` — first contact.
2. `frontend/` product strings, page titles, favicons, and the upstream hero
   assets in `docs/images/readme/`.
3. `docker-compose.yml`, `docker/`, `helm/` image and service names. Note that
   renaming a service changes a deployment identifier; provide a migration note
   rather than a silent rename.
4. CLI help text and command descriptions.
5. `misc/` demo material — lowest risk, but it is the most visible promotional
   content.
