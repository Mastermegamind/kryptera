# Kryptera — MVP Scope Specification

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 10–12. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Deliver reviewable Core, Keys, CLI, Go SDK and basic server; PHP remote compatibility only if pilot requires. Prioritize secure end-to-end workflow over breadth.

## 2. Proposed model and contracts
In scope: approved AEAD/KEM/signature primitives subject to provider review, registry/policy, reviewed formats, software custody, REST, scoped credentials, tenant isolation, audit, backup and docs. Out: dashboard/billing, dynamic secrets, PKI, E2EE/ZK, HSM, multi-region, mobile and Rust unless justified.

## 3. Operational workflow
Milestones: Core vectors → server custody/auth → CLI/SDK integration → synthetic pilot → independent review/remediation → approved real-data pilot. Sign product beyond basic signing is subsequent phase.

## 4. Security invariants and failure behavior
No shortcuts to meet dates; no production release with unresolved critical findings. Scope changes require ADR and risk review.

## 5. Verification and acceptance evidence
Demo encrypt/decrypt/sign/verify, rotate/recover, offline local use, deny cross-tenant and unsupported policy, reproducible setup.

## 6. Unresolved decisions and review gates
Exact pilot requirements, provider availability, capacity targets and reviewer budget.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
