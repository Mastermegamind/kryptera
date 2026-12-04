# Kryptera — Cryptographic Policy Engine

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 03, 04; ADR-0003/0007. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Policy is an intersection of platform, tenant, application, key, operation and provider constraints; deny overrides allow. Server authorization precedes crypto policy. Local mode uses explicit trusted local policy, not a fabricated tenant identity.

## 2. Proposed model and contracts
Versioned immutable policy snapshots; profile, operation, suite allow/deny, key purpose, custody, provider evidence, usage limits, validity window, recovery exception. Standard, PQ, Hybrid, FIPS-restricted, Legacy and Custom profiles; custom cannot weaken platform restrictions.

## 3. Operational workflow
Resolve trusted context → validate registry revision → evaluate mandatory constraints → select eligible provider → reserve usage → execute → record redacted decision. Recheck destructive operations transactionally. Emergency revocation blocks new dispatch; in-flight work requires bounded cancellation and explicit reconciliation.

## 4. Security invariants and failure behavior
Reject unknown policy, stale mandatory revocation, unavailable evidence and conflicting rules. Recovery exceptions require narrowly scoped approval and expiry; never restore ordinary revoked operations. Offline freshness limits must be documented; no hidden network dependency.

## 5. Verification and acceptance evidence
Matrix tests for deny precedence, key purpose, tenant isolation, provider mismatch, stale cache, concurrent revocation and audit redaction.

## 6. Unresolved decisions and review gates
Exact policy grammar, default profiles, offline freshness, in-flight revocation and emergency authority.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
