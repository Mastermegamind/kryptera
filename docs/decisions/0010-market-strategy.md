# ADR-0010 — Market Strategy and Data Residency

| Field | Value |
|---|---|
| **Decision ID** | ADR-0010 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted** |
| **Resolves** | Decision #9 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

The platform can lead with a regional (NDPA / Nigeria–Africa sovereignty) narrative or a global
one. This shapes hosting regions, billing provider priority, and compliance sequencing.

## Decision

**Global-first, region-aware architecture.**

- Target a **global market** from the outset, with the architecture **region-aware**: regional
  deployment, data-residency controls, and tenant data isolation so customers can keep data in a
  chosen jurisdiction (including Nigeria/Africa and the Sovereign edition).
- **Billing** supports multiple providers — Stripe (global) alongside **Paystack / Flutterwave**
  (African markets) — selected per region.
- **Compliance** pursued per target market as needed: GDPR, SOC 2, ISO 27001, and **NDPA**, without
  claiming certification before assessment.

> **Note — this overrides the assessment's earlier recommendation** (which proposed an
> NDPA/sovereignty-*first* lead with GDPR/SOC2 as fast-follow). The approved direction is
> global-first; sovereignty/data-residency remains fully supported as an architectural capability
> rather than the lead narrative.

## Alternatives considered

1. **Region-first (NDPA/sovereignty lead), global later** — the assessment's original recommendation;
   strong differentiation in an underserved market, but narrower initial TAM. Not chosen as the lead.
2. **Global-only, region-agnostic** — simpler, but fails data-sovereignty requirements and the
   Sovereign edition. Rejected.

## Technical justification

Region-awareness (deployment regions, residency controls, isolation) is required regardless of the
lead narrative; building it in from the start serves both global and sovereign customers without rework.

## Security implications

- Data residency and cross-region isolation become first-class requirements (tenant isolation,
  key hierarchies per region) — expands the isolation test surface.
- Differing jurisdictions impose differing data-handling obligations; privacy-by-design throughout.

## Commercial implications

- Larger initial TAM; multi-provider billing (incl. Paystack/Flutterwave) preserves the African motion.
- Multi-region operations increase infrastructure and compliance cost.

## Known limitations

- Global compliance breadth (GDPR + SOC2 + ISO27001 + NDPA + sector rules) is significant ongoing work.

## Dependencies

- Multi-tenant isolation + regional deployment (assessment §11, §20); billing architecture (§21).

## Acceptance criteria

- [ ] Architecture supports regional deployment and data-residency controls.
- [ ] Billing abstraction supports Stripe + Paystack/Flutterwave by region.
- [ ] Compliance roadmap names target regimes without premature certification claims.

## Conditions for future reconsideration

- Early traction concentrates in one region → re-weight the go-to-market lead accordingly.
