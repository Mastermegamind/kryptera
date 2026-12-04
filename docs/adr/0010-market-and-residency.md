# ADR-0010 — Market and data residency

Date: 2026-12-04
Status: Accepted for architecture planning (owner selected option C).
Resolves assessment decision #9.

## Context and decision
Global-first, region-aware architecture with Nigeria/Africa initial commercial focus. NDPA initial priority; GDPR and international assurance progressively. Region-selectable data, keys, backups, logs, telemetry and administrative access; explicit cross-region transfer policy. Multiple currencies and extensible payment providers; cloud-neutral, self-hosted and sovereign deployments.

## Alternatives and trade-offs
Nigeria-only limits global expansion; international-first raises costs; sovereign-only narrows adoption.

## Security, commercial implications and acceptance gates
No multi-region infrastructure required for MVP. Actual regions, legal transfer mechanisms, payment eligibility and pricing require separate approval; no compliance claims.

## Dependencies and reconsideration
Phase 0 threat model, architecture review and applicable legal/provider evidence. Revisit if requirements, standards, risk or commercial constraints materially change. No production implementation authorized.
