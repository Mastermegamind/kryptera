# Kryptera — System Architecture

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 01–11. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Modular monolith first; independent Core and separate server control/data boundaries. Hybrid repositories follow licence/access boundaries.

## 2. Proposed model and contracts
Components: Core facade/registry/policy/provider/codec; server API/auth/tenancy/keys/audit/storage; PostgreSQL; CLI and SDK; optional future object storage/cache/dashboard. Core imports no server or billing.

## 3. Operational workflow
Local SDK → Core → local provider. Remote SDK → TLS API → authn/authz → key service → Core/provider → wrapped persistence; redacted audit. Control-plane failure must not silently weaken data-plane policy.

## 4. Security invariants and failure behavior
No plaintext persistence, cross-tenant cache, circular dependency or public proprietary source. Explicit network boundaries and resource limits. Single-region MVP; future regional isolation.

## 5. Verification and acceptance evidence
Dependency graph checks, local offline integration, tenant negative tests, failure injection and recovery.

## 6. Unresolved decisions and review gates
Module boundaries, service contracts, deployment topology and audit failure policy.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
