# Kryptera — Key Management Architecture

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 01–06; ADR-0002. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Software-protected custody for MVP with pluggable future HSM/KMS. Separate key use, custody, policy and administration. Compromised unsealed host remains a material risk.

## 2. Proposed model and contracts
Candidate hierarchy: root protection material → organization master wrapping key → project/application KEK → purpose-specific DEK. Separate signing/agreement keys, backup protection and credential secrets. Persist wrapped material and metadata only.

## 3. Operational workflow
Initialize with authorized operator provisioning; seal/unseal through reviewed mechanism; resolve opaque handles; authorize use; rotate wrapping keys with resumable verified migration; recover via approved backup procedure. No automatic export.

## 4. Security invariants and failure behavior
No plaintext root in config/env/database/logs. Use reviewed wrapping; bind key purpose and context. Separate tenant roots where feasible, destructive approval and recovery authority. Software non-exportability is not hardware isolation.

## 5. Verification and acceptance evidence
Seal/unseal failure, wrong tenant/key, rotation interruption, restore, compromised credential simulation, export denial and key loss drill.

## 6. Unresolved decisions and review gates
Root provisioning/KDF/wrapping, hierarchy depth, recovery shares or alternative, operator quorum, RPO/RTO and hardware roadmap.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
