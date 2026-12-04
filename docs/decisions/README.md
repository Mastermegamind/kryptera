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
| [ADR-0005](0005-cryptographic-provider-strategy.md) | Cryptographic Provider Strategy | Accepted |
| [ADR-0006](0006-repository-architecture.md) | Repository Architecture | Accepted |
| [ADR-0007](0007-symmetric-encryption.md) | Symmetric Encryption | Accepted |
| [ADR-0008](0008-sdk-architecture.md) | SDK Architecture | Accepted |
| [ADR-0009](0009-security-trust-models.md) | Security / Trust Models | Accepted |
| [ADR-0010](0010-market-strategy.md) | Market Strategy and Data Residency | Accepted |
| [ADR-0011](0011-security-assurance.md) | Security Assurance | Accepted |

## §8 decision status

| # | Subject | Status |
|---|---|---|
| 1 | Server licensing model | **Approved** (ADR-0001) — legal review pending |
| 2 | Cryptographic providers | **Approved** (ADR-0005) — Go stdlib + pluggable providers |
| 3 | Repository architecture | **Approved** (ADR-0006) — hybrid monorepo with licensing boundaries |
| 4 | Symmetric encryption | **Approved** (ADR-0007) — multi-algorithm, policy-driven; AES-256-GCM default |
| 5 | Root-key custody | **Approved** (ADR-0002) — software RPK for MVP, pluggable providers |
| 6 | FIPS strategy | **Approved** (ADR-0003) — FIPS-conscious, validation deferred |
| 7 | SDK architecture | **Approved** (ADR-0008) — hybrid local + remote SDKs; PHP as compatibility SDK |
| 8 | Security / trust models | **Approved** (ADR-0009) — multiple trust models, phased; ZK/E2E later |
| 9 | Market strategy & data residency | **Approved** (ADR-0010) — global-first, region-aware |
| 10 | Security assurance | **Approved** (ADR-0011) — continuous testing, independent audits, disclosure |

> **All ten §8 decisions are now approved for architecture planning** (2026-12-04). Approvals are
> for *planning*, not implementation: implementation of security-critical components still requires
> the threat model and independent review (see ADR-0002, ADR-0011). ADR-0010 overrides the
> assessment's earlier region-first recommendation in favour of global-first.

## Adding an ADR

Copy the structure of an existing ADR, number it sequentially, set Status to `Proposed`, open a PR,
and update this register. Status moves to `Accepted` only on owner approval.
