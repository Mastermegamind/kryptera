# Kryptera — Operational Cost Estimate

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 13,21,26. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Planning model only; no verified vendor quotes or committed budget. Separate development, infrastructure, independent assurance and commercial operations.

## 2. Proposed model and contracts
Cost drivers: engineer-months × loaded monthly cost; compute/storage/backup/network × unit price; CI and monitoring; audit scope × quote; legal/trademark; support and contingency. Track NGN/USD and exchange-rate assumptions.

## 3. Operational workflow
Scenario A local development/synthetic pilot; B self-hosted controlled pilot; C managed cloud expansion. Estimate monthly recurring and one-time costs separately; compare actuals monthly. Do not fund all future modules upfront.

## 4. Security invariants and failure behavior
Security review and recovery budget are release gates, not optional savings. No production secrets in low-cost shared infrastructure. Pricing/payment providers subject to eligibility.

## 5. Verification and acceptance evidence
Obtain actual quotes, validate usage assumptions, calculate runway and approve budget before procurement.

## 6. Unresolved decisions and review gates
Headcount, rates, hosting region, usage forecast, auditor quotes, FX and contingency percentage.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
