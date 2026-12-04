# ADR-0003 — FIPS strategy
Date: 2026-12-04
Status: Accepted for architecture planning; validation not claimed.
Context: NIST-standard algorithms are not equivalent to validated cryptographic modules.
Decision: defer formal validation until commercial/regulatory need; design versioned Standard, Post-Quantum, Hybrid, FIPS-restricted, Legacy and Custom profiles. Enforce suite, provider, operation and key restrictions; fail closed if required capability unavailable. Verify exact Go module version, certificate, operating environment and configuration before any FIPS claim. Do not assume ML-DSA/ML-KEM availability within a validated boundary.
Alternatives: immediate validation (cost/time); no compliance planning (migration risk).
Security/commercial implications: profile separation prevents silent fallback; no assurance of certification or eligibility. Confirm pilot contractual requirements.
Dependencies: provider evaluation, policy design, official validation evidence.
Acceptance: policy tests reject unsupported operations, documented module boundary and evidence; no misleading claims.
Reconsider when a contract or regulation requires validated operation.
