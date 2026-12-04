# Kryptera — Authorization Architecture

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 05,15,18. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Deny by default; RBAC with resource attributes and scoped grants. Platform admin is not automatically authorized for customer plaintext.

## 2. Proposed model and contracts
Actions: key create/read metadata/use encrypt/decrypt/sign/verify/rotate/export/revoke/destroy; policy manage; audit read; membership manage; recovery approve. Roles proposed owner, security admin, key operator, app service, auditor; permissions separately defined.

## 3. Operational workflow
Resolve authenticated principal, tenant membership, resource ownership, action, conditions and approval. Intersect cryptographic policy. Recheck destructive operations transactionally; separate requester and approver where required.

## 4. Security invariants and failure behavior
No wildcard cross-tenant access by default, confused deputy, self-approved destructive action or authorization based on untrusted envelope metadata. Emergency access scoped, time-limited and audited.

## 5. Verification and acceptance evidence
Exhaustive role/action/resource negative matrix, cross-tenant batch/export, stale grants, TOCTOU and emergency access.

## 6. Unresolved decisions and review gates
Exact role matrix, approval quorum, delegation, break-glass authority and policy cache invalidation.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
