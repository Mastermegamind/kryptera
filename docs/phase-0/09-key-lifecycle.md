# Kryptera — Key Lifecycle Specification

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 08. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Define versioned lifecycle and operation permissions independently of algorithm lifecycle. Alias resolution must never change historical ciphertext key version.

## 2. Proposed model and contracts
States: pending, active, suspended, retired, revoked, destroyed; separate scheduled destruction and compromised flag. Immutable key ID/version, purpose, origin, policy, creation/activation/expiry, usage and custody metadata.

## 3. Operational workflow
Generate/import → validate → activate → rotate to new version → retire old version for authorized historical use → revoke or schedule destruction. Destruction requires dependency inventory, authorization and evidence; preserve nonsecret tombstone.

## 4. Security invariants and failure behavior
Revocation blocks new use; historical recovery only under explicit safe policy. Never reuse key IDs, resurrect destroyed keys or promise deletion of all backup copies without evidence. No billing-triggered destruction.

## 5. Verification and acceptance evidence
State transition matrix, concurrent rotation, alias race, expiry, revoked verification trust, restore and destruction authorization.

## 6. Unresolved decisions and review gates
Retention periods, approval quorum, compromise response, backup deletion semantics and rotation thresholds.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
