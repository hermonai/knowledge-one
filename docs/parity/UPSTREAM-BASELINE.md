# Upstream baseline

The parity target is pinned so it stops moving. Without a fixed reference, a
conformance claim is unfalsifiable—the target changes while you measure it.

## 1. The reference

| Field | Value |
|---|---|
| Repository | `https://github.com/Tencent/WeKnora.git` |
| Commit | `54c1a641dca92e6d98111ff8dddcc9b7252e42a8` |
| Short | `54c1a641d` |
| Date | 2026-12-09 |
| Subject | `fix(docreader): match embedded Markdown images at their own opener (#6782)` |
| Version file | `VERSION` = `0.9.1` |
| Licence | MIT |
| Language | Go + Python (docreader) + TypeScript (frontend) |

## 2. Why this commit

It is the tip of upstream `main` at the moment the rebrand branch last
synchronised, merged into `hermonai/knowledge-one` as `8e1d92efc`. Choosing
anything earlier would mean measuring against a tree that was never integrated;
choosing anything later means pinning a commit that has not been merged and
therefore cannot be reproduced from this repository.

## 3. What "parity" means here

Parity is **behavioural equivalence for a defined feature**, demonstrated by an
executed test, not the existence of an endpoint or a struct. The definition is
deliberately narrow:

- A feature is at parity when a conformance test exercises the user-visible
  behaviour and passes.
- A feature is *not* at parity because the route is registered, the handler
  exists, or the README lists it.
- Intentional differences are recorded as `INTENTIONAL_DIFFERENCE` with a
  reason. They are not silently counted as parity, and not silently counted as
  failure either.

## 4. Synchronisation policy

Upstream continues to move. Two separate records apply:

1. **Parity target** — frozen at `54c1a641d` for the v0.1.0 release. It does not
   move while the release is in progress.
2. **Sync backlog** — new upstream commits accumulate here and are assessed as a
   batch after the release. A sync is an explicit, reviewable change that moves
   the pin and re-runs conformance.

Advancing the pin mid-release is how a project ends up permanently "almost
done".

## 5. Licence constraint on this record

`knowledge-one` is public and carries Tencent's MIT notice. Nothing in this
document may be used to imply the upstream work is Hermon's. When a capability
is inherited, the parity matrix records it as inherited from upstream at the
pinned commit.
