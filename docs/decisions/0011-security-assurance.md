# ADR-0011 — Security Assurance

| Field | Value |
|---|---|
| **Decision ID** | ADR-0011 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted** |
| **Resolves** | Decision #10 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

Kryptera is cryptographic infrastructure; assurance cannot be an afterthought. Functional tests
passing is **not** evidence of production readiness (master prompt §25). We need a standing
assurance program, not a one-off review.

## Decision

**Continuous testing, independent audits, and responsible disclosure.**

- **Continuous automated testing** in CI: unit, integration, API contract, KAT/NIST vectors,
  cross-language interop, property-based, fuzzing on parsers, race detection, negative-authz,
  **cross-tenant isolation**, key rotation/recovery, backup restoration, algorithm migration,
  downgrade resistance, nonce handling, plus `govulncheck`, static analysis, and secret scanning.
- **Independent, qualified security review** of security-critical components **before the internal
  pilot (Phase 5) and before public release (Phase 6)**; findings remediated and re-verified.
  Budget and engage the reviewer during Phase 0 (review lead time is on the critical path).
- **Responsible/coordinated disclosure** via a private channel (see [`SECURITY.md`](../../SECURITY.md)
  and [security-review-policy](../governance/security-review-policy.md)); published advisories;
  signed release artifacts; SBOM + CBOM per release.

## Alternatives considered

1. **One pre-release audit only.** Rejected: crypto regressions and new code need continuous gates.
2. **Internal review only (no external audit).** Rejected: independence is required for credibility
   and by §25/§26.

## Technical justification

Layered, automated gates catch most regressions cheaply; independent review catches design-level and
subtle cryptographic issues automation misses.

## Security implications

- Enforces the rule that **no crypto feature is production-ready on functional tests alone**.
- Signed releases + SBOM/CBOM mitigate supply-chain and build-pipeline risks.

## Commercial implications

- Independent audits are a budgeted, recurring cost, but underpin enterprise/regulated trust and
  future SOC 2 / ISO 27001.

## Known limitations

- Audits are point-in-time; continuous testing + re-audit on major change compensate.
- Tamper-evident logs have limits (document them — §18).

## Dependencies

- CI pipeline; a qualified external reviewer (identified in Phase 0); release-signing infrastructure.

## Acceptance criteria

- [ ] CI runs the test categories above and blocks on failure once wired.
- [ ] Independent review completed before Phase 5 and Phase 6; findings remediated/re-verified.
- [ ] Disclosure channel live; releases signed; SBOM + CBOM produced.

## Conditions for future reconsideration

- Scale/criticality grows → add continuous external testing (e.g. bug bounty) and formal validation.
