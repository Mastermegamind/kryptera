# Kryptera — Authentication Architecture

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 01,15,16. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Authenticate human and workload identities separately. MVP password authentication and scoped API credentials; stronger federation/passkeys/MFA phased according to pilot risk.

## 2. Proposed model and contracts
Principal, credential, session, expiry, revocation, scope, authentication method and assurance metadata. Password verifier Argon2id with reviewed calibrated parameters; high-entropy API tokens stored as verifiers where practical.

## 3. Operational workflow
Login with rate limits and generic failure; issue short-lived session/token; validate on every request; rotate/revoke; logout; recovery through verified process. Browser cookies secure/httpOnly/same-site with CSRF defense if browser UI introduced.

## 4. Security invariants and failure behavior
No raw credentials in logs or URLs. Protect reset flows, prevent enumeration, session fixation and replay. Require stronger authentication for privileged operations before production where threat model demands.

## 5. Verification and acceptance evidence
Brute-force limits, expiry/revocation, session fixation, reset abuse, token scope and credential leakage tests.

## 6. Unresolved decisions and review gates
Session/token design, MFA requirement, recovery verification, credential lifetime and federation roadmap.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
