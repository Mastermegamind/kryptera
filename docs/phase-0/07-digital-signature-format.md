# Kryptera — Digital Signature Format

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 02–05. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Distinguish cryptographic validity, trusted signer identity, revocation status and legal electronic signature. Support detached verification first; embedded document formats only through reviewed standards.

## 2. Proposed model and contracts
Candidate fields: format version, suite ID, trusted signer/key reference, key version, purpose/context, payload representation or digest mode, signature bytes, optional evidence references. Exact encoding and prehash semantics belong to suite.

## 3. Operational workflow
Resolve trust anchor/key independently of untrusted metadata; verify canonical signed context and payload; evaluate time/revocation policy; report validity and trust separately. Offline verifier reports freshness limits.

## 4. Security invariants and failure behavior
Reject wrong purpose, ambiguous encodings, unknown suites and missing required hybrid components. No arbitrary concatenation of signatures, silent prehash or self-asserted identity. Timestamping and long-term validation deferred.

## 5. Verification and acceptance evidence
Known-answer vectors, cross-language verification, changed payload/context, malformed signature, wrong signer, revoked key, offline freshness.

## 6. Unresolved decisions and review gates
Choose reviewed signature container, canonical encoding, trust model and timestamp profile; no legal validity claim.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
