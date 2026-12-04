# ADR-0005 — Cryptographic providers

Date: 2026-12-04
Status: Accepted for architecture planning (owner selected option B).
Resolves assessment decision #2.

## Context and decision
Go standard library first, with explicitly approved, versioned pluggable providers. External Go libraries, Rust/OpenSSL and hardware or remote custody adapters are optional when justified; no arbitrary executable plugins or silent fallback.

## Alternatives and trade-offs
Stdlib-only limits agility; Rust-first or OpenSSL-first adds integration cost.

## Security, commercial implications and acceptance gates
Verify exact toolchain, algorithm availability, provider capabilities, licence, module validation and interoperability before selecting implementations. Test policy enforcement, negative cases and known-answer vectors.

## Dependencies and reconsideration
Phase 0 threat model, architecture review and applicable legal/provider evidence. Revisit if requirements, standards, risk or commercial constraints materially change. No production implementation authorized.
