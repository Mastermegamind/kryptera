# Kryptera — Repository and Module Architecture

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: ADR-0001/0006. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Hybrid monorepos separated by licence and access. Public foundation must not import private services.

## 2. Proposed model and contracts
kryptera: Core, CLI, SDK, protocol, verify, vectors, docs; kryptera-server: BSL services private initially; kryptera-enterprise and kryptera-cloud private commercial. Additional repos not created yet.

## 3. Operational workflow
Define module contracts, semantic versions, dependency direction, release compatibility and contribution workflow. Feature branches/PRs; protected main and CI required before implementation.

## 4. Security invariants and failure behavior
No proprietary source or secrets in public repository. Per-directory licence/SPDX after legal approval. No automatic publishing or repository creation.

## 5. Verification and acceptance evidence
Dependency graph, licence scan, secret scan, reproducible release and branch protection verification.

## 6. Unresolved decisions and review gates
Module names, repo creation timing, organization ownership, CI rules and legal publication approval.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
