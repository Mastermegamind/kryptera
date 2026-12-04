# Kryptera — Testing Strategy

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 01–24. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Evidence-driven verification from primitives to deployment. Tests do not replace independent cryptographic review.

## 2. Proposed model and contracts
Unit, integration, contract, known-answer, interoperability, property, fuzz, race, authorization, recovery, load, fault injection and release provenance tests. Synthetic fixtures only.

## 3. Operational workflow
CI gates: formatting/static checks, unit tests, dependency/secret scan, vectors, integration DB tests, fuzz/race scheduled or release gates, SBOM and signed release verification. Record toolchain and results.

## 4. Security invariants and failure behavior
No deterministic production RNG, real customer data or secrets in fixtures. Negative tests mandatory. Do not claim tests passed until executed.

## 5. Verification and acceptance evidence
Trace threat IDs and requirements to tests; fail release on critical findings; document coverage gaps and remediation.

## 6. Unresolved decisions and review gates
Exact CI tooling, test matrix, performance thresholds, fuzz budgets and evidence retention.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
