# Kryptera — Deployment Architecture

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 12,14,20. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
MVP local library and single-region self-hosted server; cloud-neutral deployment. Future managed, dedicated, sovereign and air-gapped modes.

## 2. Proposed model and contracts
Single Go server binary, PostgreSQL, TLS endpoint, restricted service account, encrypted backup, redacted monitoring; Docker Compose for development/reference deployment. Separate secrets provisioning and signed artifacts.

## 3. Operational workflow
Provision → verify release → configure network/DB → initialize custody → migrate → health check → authorize traffic. Upgrade with compatibility and rollback plan; never rollback revocation silently.

## 4. Security invariants and failure behavior
No default public DB, embedded production credentials, plaintext root env vars or unrestricted admin endpoint. Offline local use independent of billing. Air-gap update/licence protocol deferred.

## 5. Verification and acceptance evidence
Clean install, restart/seal, upgrade/rollback, network isolation, backup restore, resource exhaustion and outage tests.

## 6. Unresolved decisions and review gates
Supported OS/container versions, TLS termination, HA, region selection, secret provisioning and deployment hardening.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
