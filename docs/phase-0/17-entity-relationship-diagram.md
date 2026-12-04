# Kryptera — Entity Relationship Model

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 16. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Logical ERD, not physical schema. Every tenant-scoped relationship must enforce tenant consistency.

## 2. Proposed model and contracts
Organization 1:N Project; Project 1:N Application; Organization 1:N Membership; Principal 1:N Membership; Membership N:M Role via Grant; Organization 1:N Key; Key 1:N KeyVersion; Key 1:N Alias; Policy 1:N PolicyRevision; KeyVersion N:1 PolicyRevision; Organization 1:N AuditEvent/Approval/Credential.

## 3. Operational workflow
Use immutable IDs; key version references historical policy; aliases point to explicit active version under transaction; credentials bind principal/application and scopes. Audit retains nonsecret references even after key tombstone.

## 4. Security invariants and failure behavior
Composite tenant foreign keys; no cascade destruction of key evidence; global principal data separated from tenant membership. No plaintext key column.

## 5. Verification and acceptance evidence
Cardinality and constraint tests, orphan prevention, cross-tenant FK rejection, deletion/tombstone and alias concurrency.

## 6. Unresolved decisions and review gates
Physical types, naming, retention, role granularity and exact key/project association.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
