# Kryptera — API Specification

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 05, 08–12. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
REST versioned API; resource authorization and policy enforced server-side. Draft route inventory, not frozen OpenAPI.

## 2. Proposed model and contracts
Candidate routes: /v1/keys, /v1/keys/{id}/versions, /rotate, /suspend, /revoke, /destroy; /v1/crypto/encrypt, /decrypt, /sign, /verify, /wrap, /unwrap; /v1/algorithms, /v1/audit, /health. No raw shared-secret remote API by default.

## 3. Operational workflow
Authenticate → resolve tenant → validate schema/limits → authorize resource → policy → execute → audit. Idempotency keys scoped to tenant/operation and request digest; uncertain outcomes reconciled, not blindly retried. Pagination cursors opaque and scoped.

## 4. Security invariants and failure behavior
TLS required; no credentials in URLs; generic errors for crypto oracle risks; no sensitive payload logging; rate limits and bounded body. Destructive operations require separate approval. Health exposes minimal data.

## 5. Verification and acceptance evidence
Contract tests, malformed input, auth matrix, replay/idempotency, pagination isolation, rate limits and error redaction.

## 6. Unresolved decisions and review gates
OpenAPI schemas, exact routes/status codes, token format, idempotency retention and streaming protocol.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
