# Kryptera — Database Architecture

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 08–12,15. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
PostgreSQL stores wrapped keys and metadata, never plaintext root/private material. RLS defense in depth, not sole authorization.

## 2. Proposed model and contracts
Schemas: organizations/projects/apps, principals/roles/grants, keys/versions/aliases, policies/revisions, credentials, audit events, approvals, idempotency and migrations. Tenant ID on scoped rows; composite foreign keys enforce same-tenant relationships.

## 3. Operational workflow
Transactions for key lifecycle, usage reservations and destructive approvals. Connection pooling resets tenant context; service roles not BYPASSRLS; migration role separated. Backup encryption and restore validation.

## 4. Security invariants and failure behavior
Parameterized SQL, least privilege, no cross-tenant queries by default, explicit admin workflows, audit redaction, retention and deletion policy. No plaintext in WAL or dumps.

## 5. Verification and acceptance evidence
RLS tests under actual service role, pooled connection reuse, foreign-key isolation, concurrent rotation, migration rollback/restore and backup drills.

## 6. Unresolved decisions and review gates
Exact DDL, indexes, partitioning, isolation levels, RLS policy, retention and backup objectives.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
