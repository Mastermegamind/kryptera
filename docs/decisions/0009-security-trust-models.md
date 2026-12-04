# ADR-0009 — Security / Trust Models

| Field | Value |
|---|---|
| **Decision ID** | ADR-0009 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted** |
| **Resolves** | Decision #8 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

Different customers need different trust boundaries (managed vs. client-controlled vs. zero-
knowledge vs. hardware-backed vs. offline/air-gapped — master prompt §14). Building all at once,
especially zero-knowledge and end-to-end, is high-risk and high-complexity.

## Decision

**Support multiple trust models, implemented in phases.**

| Trust / operating mode | Phase |
|---|---|
| **Managed** (server-side ops on the customer's behalf) | MVP |
| **Local** (ops in the customer's app/device) | MVP (via SDKs) |
| **Customer-controlled keys** | Enterprise |
| **Hardware-backed** (HSM/TPM) | Enterprise |
| **Offline** | Enterprise |
| **Air-gapped** | Sovereign |
| **Zero-knowledge** (plaintext + keys never in MegaMind infra) | Later, **separate reviewed design** |
| **End-to-end** (e.g. Kryptera Connect) | Later, **separate reviewed design** |

Each mode documents its trust boundary explicitly. **Zero-knowledge and E2E are excluded from the
MVP** and require their own dedicated security design and independent review before any claim.

## Alternatives considered

1. **Single managed model only.** Simplest, but fails Sovereign/Embedded/privacy-sensitive customers.
2. **Build zero-knowledge/E2E in the MVP.** Rejected: high complexity and review burden; would
   delay and endanger the core.

## Technical justification

Phasing lets the reviewed managed + local models ship in the MVP while harder models are added on a
stable base; the provider/custody abstractions (ADR-0002/0005) make later modes incremental.

## Security implications

- **Managed ≠ zero-knowledge ≠ end-to-end.** Never market one as another. A terminating gateway is
  not E2E (master prompt §6.7, §14).
- Platform admins must not automatically access customer plaintext/private keys (§12).
- Zero-knowledge/E2E claims require evidence and independent review; until then, do not advertise them.

## Commercial implications

- Hardware-backed, customer-controlled, offline, and air-gapped modes are Enterprise/Sovereign
  selling points and pricing tiers.

## Known limitations

- More modes = more trust-boundary documentation and test surface (negative-authz, isolation).

## Dependencies

- ADR-0002 (custody), ADR-0005 (providers), threat model (Phase 0), independent review.

## Acceptance criteria

- [ ] Managed + local modes implemented with documented trust boundaries in the MVP.
- [ ] Each mode's boundary and limitations documented; no ZK/E2E claims without reviewed design.
- [ ] Negative-authz and cross-tenant isolation tests pass per mode.

## Conditions for future reconsideration

- A funded customer requires zero-knowledge/E2E → initiate a separate ADR + reviewed design.
