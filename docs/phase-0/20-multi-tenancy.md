# Kryptera — Multi-Tenancy Architecture

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 12,16,19. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
One identity may belong to multiple organizations; each operation has explicit authorized tenant context. Organization → project → application → resource hierarchy.

## 2. Proposed model and contracts
Tenant-scoped keys, policies, credentials, audit, quotas and storage; shared identity directory with separate memberships. Dedicated deployment future option. Tenant-specific wrapping hierarchy subject to custody review.

## 3. Operational workflow
Select workspace through verified membership; derive tenant context server-side; propagate to queries/jobs/audit; enforce composite constraints and RLS; isolate backups and exports. Background jobs reauthorize at execution.

## 4. Security invariants and failure behavior
No trusting client tenant header alone, shared plaintext caches, cross-tenant aliases or unrestricted platform support access. Region restrictions include logs/backups/telemetry.

## 5. Verification and acceptance evidence
Cross-tenant ID substitution, pooled DB context, background jobs, batch APIs, quota fairness, tenant export and deletion tests.

## 6. Unresolved decisions and review gates
Tenant hierarchy limits, dedicated isolation model, support access and regional migration.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
