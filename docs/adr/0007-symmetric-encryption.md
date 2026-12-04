# ADR-0007 — Symmetric encryption

Date: 2026-12-04
Status: Accepted for architecture planning (owner selected option C).
Resolves assessment decision #4.

## Context and decision
Policy-driven multi-algorithm AEAD. AES-256-GCM general default; XChaCha20-Poly1305 alternative in MVP subject to review; ChaCha20-Poly1305 where interoperability requires; AES-256-GCM-SIV future reviewed option. No silent downgrade.

## Alternatives and trade-offs
AES-only limits flexibility; XChaCha-first limits FIPS compatibility; GCM-SIV-first adds dependency and interoperability cost.

## Security, commercial implications and acceptance gates
Define per-key nonce uniqueness and usage limits, authenticated suite metadata, key rotation and reviewed streaming framing. XChaCha is not nonce-misuse resistant. ML-KEM is key establishment, not bulk encryption. Test tampering, nonce strategy and downgrade rejection.

## Dependencies and reconsideration
Phase 0 threat model, architecture review and applicable legal/provider evidence. Revisit if requirements, standards, risk or commercial constraints materially change. No production implementation authorized.
