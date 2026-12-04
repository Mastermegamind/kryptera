# Kryptera — Technology Stack Specification

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: ADR-0005/0008; 12. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Go-first, reviewed standard library where available. Avoid speculative versions and unnecessary runtimes.

## 2. Proposed model and contracts
Go stable verified at implementation; net/http or Chi after evaluation; REST/OpenAPI; PostgreSQL; SQL migrations; Docker Compose for development/self-host. Dragonfly/Redis, gRPC, Next.js, Rust, Wails/Flutter and Kubernetes deferred unless justified.

## 3. Operational workflow
Pin toolchain and dependencies, document supported OS/architectures, reproducible builds, dependency review and upgrade policy. SDK remote clients generated from approved API where practical.

## 4. Security invariants and failure behavior
No unsupported FIPS claims; no arbitrary native dependencies; no plaintext secrets in cache. Verify exact ML-KEM/ML-DSA APIs and module evidence.

## 5. Verification and acceptance evidence
Clean-machine build, dependency licence/provenance scan, supported platform matrix, interoperability and vulnerability checks.

## 6. Unresolved decisions and review gates
Exact versions, HTTP router, migration tool, CI runners, supported platforms and provider selections.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
