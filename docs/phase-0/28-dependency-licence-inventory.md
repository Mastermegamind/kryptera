# Kryptera — Dependency and Licence Inventory

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 14,23,24. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Inventory exact dependencies before implementation; no versions or licence conclusions invented.

## 2. Proposed model and contracts
Candidate entries: Go toolchain/std library, golang.org/x/crypto where required, PostgreSQL, selected driver/migration tool, OpenAPI tooling, CI scanners. Future Rust/OpenSSL/HSM adapters separate. Record version, source, digest, licence, transitive deps, maintainer, vulnerabilities, purpose and approval.

## 3. Operational workflow
Resolve pinned dependencies → verify upstream provenance/licence → scan SBOM → review security/maintenance → approve → monitor updates. Record CBOM separately for crypto algorithms/providers.

## 4. Security invariants and failure behavior
Reject unknown or incompatible licence pending counsel, unreviewed binaries, abandoned critical dependency without mitigation and unverifiable provenance. No claim FIPS from dependency name.

## 5. Verification and acceptance evidence
Reproducible dependency resolution, SBOM completeness, licence/provenance checks, vulnerability triage and update regression.

## 6. Unresolved decisions and review gates
Exact package selections, versions, licence texts, transitive inventory and approval owners.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
