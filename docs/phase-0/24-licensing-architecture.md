# Kryptera — Licensing Architecture

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: ADR-0001/0006. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Planning direction Apache-2.0 foundation, BSL 1.1 server and proprietary commercial products. Legal review mandatory; BSL is source-available before conversion, not OSI open source.

## 2. Proposed model and contracts
Public verification and SDKs remain Apache direction; server Additional Use Grant and change date/licence require counsel; commercial entitlements separate from cryptographic key custody. CLA/trademark/NOTICE/SPDX pending.

## 3. Operational workflow
Licence issuance/activation future: signed entitlements, explicit product/features/expiry, offline verification and grace policy; reviewed signature format and key rotation. No licence signing protocol finalized.

## 4. Security invariants and failure behavior
Expiry must not destroy keys or block authorized recovery. No hidden telemetry requirement for offline deployments. No external contributions/distribution until terms approved. Do not claim ownership of third-party code.

## 5. Verification and acceptance evidence
Legal review, dependency licence compatibility, entitlement tamper/expiry/offline tests when implemented, recovery unaffected.

## 6. Unresolved decisions and review gates
BSL grant/change date, CLA, trademark, commercial terms, entitlement format and payment eligibility.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
