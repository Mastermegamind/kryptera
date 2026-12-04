# ADR-0006 — Repository Architecture

| Field | Value |
|---|---|
| **Decision ID** | ADR-0006 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted** |
| **Resolves** | Decision #3 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

§23 of the master prompt lists many public and private repos but also cautions against premature
repositories and suggests evaluating a monorepo. We must balance clear licensing boundaries
(Apache / BSL / Commercial) against the overhead of many repos before module boundaries are stable.

## Decision

**Hybrid monorepo with explicit licensing boundaries.**

- A single `kryptera` monorepo during early development, with **per-directory `LICENSE` files** and
  **SPDX headers** marking each component's licence (see [`LICENSING.md`](../../LICENSING.md),
  ADR-0001): `core/ sdk/ cli/ protocol/` = Apache-2.0; `server/` (+ Keys/Vault/Gateway/PKI/Audit) =
  BSL-1.1; `enterprise/ cloud/ sovereign/` = Commercial.
- **Split public packages into their own repos at Phase 6** (public release) once the format spec is
  frozen: `kryptera-core`, `kryptera-verify`, `kryptera-sdk-*`, `kryptera-test-vectors`,
  `kryptera-protocol`, `kryptera-examples`, `kryptera-docs`.
- Proprietary components may live in private paths/repos; the boundary is enforced by licence +
  directory, not just repo.

## Alternatives considered

1. **Full multi-repo now (per §23 list).** Rejected early: coordination overhead, premature
   boundaries, harder atomic cross-cutting changes.
2. **Single monorepo forever.** Rejected long-term: public consumers want small, Apache-only repos
   to depend on; a frozen format spec is the right split point.

## Technical justification

A monorepo keeps early cross-cutting work atomic and testable; per-directory licences give clean
boundaries now; splitting at Phase 6 gives downstreams minimal, clearly-licensed dependencies.

## Security implications

- Clear licence/directory boundaries reduce the risk of proprietary code leaking into public
  distribution (enforced in CI + CODEOWNERS on sensitive paths).

## Commercial implications

- Protects the open/closed line without maintaining many repos prematurely.

## Known limitations

- Mixed-licence monorepo needs disciplined SPDX hygiene and CI checks to prevent licence drift.

## Dependencies

- ADR-0001 (licence allocation); frozen cryptographic format spec before the Phase 6 split.

## Acceptance criteria

- [ ] Per-directory `LICENSE` + SPDX headers present for each component as created.
- [ ] CI check that a file's SPDX matches its directory's licence tier.
- [ ] Documented Phase 6 split plan for public packages.

## Conditions for future reconsideration

- Module boundaries stabilize earlier → split sooner.
- Governance overhead of the monorepo outweighs benefits → split incrementally.
