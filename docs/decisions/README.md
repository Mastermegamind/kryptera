# Kryptera Decision Register

Architecture Decision Records (ADRs) and the status of the §8 decisions from the
[architecture & feasibility assessment](../00-architecture-feasibility-assessment.md).

Each ADR uses: Decision ID · Date · Status · Context · Decision · Alternatives considered ·
Technical justification · Security implications · Commercial implications · Known limitations ·
Dependencies · Acceptance criteria · Conditions for future reconsideration.

## ADRs

| ADR | Title | Status |
|---|---|---|
| [ADR-0001](0001-licensing-and-ip-architecture.md) | Licensing and IP Architecture | Accepted for planning — legal wording pending |
| [ADR-0002](0002-root-key-custody-and-provider-architecture.md) | Root-Key Custody and Provider Architecture | Accepted for planning — custody impl pending threat model & review |
| [ADR-0003](0003-fips-and-cryptographic-compliance-strategy.md) | FIPS and Cryptographic Compliance Strategy | Accepted — validation deferred |
| [ADR-0004](0004-repository-governance-and-development-workflow.md) | Repository Governance and Development Workflow | Accepted |

## §8 decision status

| # | Subject | Status |
|---|---|---|
| 1 | Server licensing model | **Approved** (ADR-0001) — legal review pending |
| 2 | PQC signature provider | Pending — recommend stdlib `crypto/mldsa` first, external only for SLH-DSA |
| 3 | Monorepo vs multi-repo | Pending — recommend monorepo first, split at Phase 6 |
| 4 | Default symmetric AEAD | Pending — recommend AES-256-GCM default |
| 5 | Root-key custody | **Approved** (ADR-0002) — software RPK for MVP, pluggable providers |
| 6 | FIPS strategy | **Approved** (ADR-0003) — FIPS-conscious, validation deferred |
| 7 | PHP SDK role | Pending — recommend compatibility SDK, not a Core dependency |
| 8 | Zero-knowledge / E2E scope | Pending — recommend excluding from MVP |
| 9 | Primary market & data residency | Pending — recommend NDPA/sovereignty lead |
| 10 | Independent security audit | Pending — recommend budgeting in Phase 0 |

> Decisions #2, #3, #4, #7, #8, #9, #10 are **not** auto-approved. Each will be presented
> individually with recommendation, alternatives, implications, and any newly discovered technical
> limitations.

## Adding an ADR

Copy the structure of an existing ADR, number it sequentially, set Status to `Proposed`, open a PR,
and update this register. Status moves to `Accepted` only on owner approval.
