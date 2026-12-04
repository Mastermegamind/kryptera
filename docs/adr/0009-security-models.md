# ADR-0009 — Security models

Date: 2026-12-04
Status: Accepted for architecture planning (owner selected option C).
Resolves assessment decision #8.

## Context and decision
Managed, local and self-hosted modes first. Design explicit trust/custody boundaries for future BYOK, HYOK, hardware custody, zero-knowledge storage, E2EE and air-gapped sovereign deployments. Zero-knowledge and E2EE excluded from MVP.

## Alternatives and trade-offs
Managed-only limits privacy; zero-knowledge-first or all modes at MVP increases recovery and protocol risk.

## Security, commercial implications and acceptance gates
Separate threat models and independent review for advanced modes; document metadata exposure, recovery, endpoint trust and key custody. No hidden recovery backdoors or silent downgrade.

## Dependencies and reconsideration
Phase 0 threat model, architecture review and applicable legal/provider evidence. Revisit if requirements, standards, risk or commercial constraints materially change. No production implementation authorized.
