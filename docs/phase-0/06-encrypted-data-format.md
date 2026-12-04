# Kryptera — Encrypted Data Format

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 02–05. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Define an interoperable envelope contract, not a new encryption protocol. Separate direct AEAD, envelope encryption and recipient KEM constructions. No final wire format or suite assigned until independent review.

## 2. Proposed model and contracts
Candidate logical fields: format version, complete suite ID, key reference/version or recipient descriptor, nonce, encapsulation/wrapped DEK if applicable, authenticated context, ciphertext/tag, critical extensions. Routing fields are untrusted until authenticated; tenant authorization uses trusted server context.

## 3. Operational workflow
Bounded parse → resolve approved suite and trusted key → policy check → authenticate metadata and ciphertext → release plaintext only on success. Canonical encoding and exact AAD bytes must be specified per suite. Streaming deferred until reviewed framing binds sequence, finality and total length.

## 4. Security invariants and failure behavior
Reject duplicates, noncanonical encodings, unknown critical extensions, truncation, oversized allocations, wrong context and downgrade. Nonce uniqueness and per-key budgets are mandatory. Never expose decapsulation validity or partial unauthenticated plaintext.

## 5. Verification and acceptance evidence
Cross-language golden vectors; tamper every field; wrong key/context; truncation, duplicate fields, fuzzing, size limits, crash/concurrency nonce tests.

## 6. Unresolved decisions and review gates
Choose canonical encoding (e.g. deterministic CBOR vs constrained binary), numeric/string IDs, reviewed KEM/wrapping construction, limits and streaming protocol. No interoperability claim yet.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
