# ADR-0006 — Repository architecture

Date: 2026-12-04
Status: Accepted for architecture planning (owner selected option C).
Resolves assessment decision #3.

## Context and decision
Hybrid monorepos separated by licence and access boundary: kryptera for Apache foundation; kryptera-server for BSL services (private until legal approval); kryptera-enterprise and kryptera-cloud private proprietary. Create progressively; dedicated organization is a future option, not authorized now. Dependencies flow from services to public core, not reverse.

## Alternatives and trade-offs
Single mixed monorepo risks public exposure; per-component repos increase coordination overhead.

## Security, commercial implications and acceptance gates
Verify visibility and access before any code push. Define module/release contracts and licence manifests; no proprietary code or secrets in public repo. No repository creation or visibility changes in this ADR.

## Dependencies and reconsideration
Phase 0 threat model, architecture review and applicable legal/provider evidence. Revisit if requirements, standards, risk or commercial constraints materially change. No production implementation authorized.
