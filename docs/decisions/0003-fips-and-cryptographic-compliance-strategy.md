# ADR-0003 — FIPS and Cryptographic Compliance Strategy

| Field | Value |
|---|---|
| **Decision ID** | ADR-0003 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted** — FIPS-conscious architecture; formal validation deferred |
| **Resolves** | Decision #6 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

Some customers (government, finance, healthcare) require FIPS 140-3-validated cryptography. Formal
validation is slow and costly, and it is tied to a **specific module, version, operating
environment, and configuration** — not to an algorithm. We need a strategy that keeps validation
*possible* without making premature or false claims, and that lets organizations enforce different
cryptographic rules.

## Decision

Adopt a **FIPS-conscious architecture now; defer formal validation** until a commercial or
regulatory requirement justifies it ("FIPS-ready, not FIPS-claimed").

Implement **versioned cryptographic policy profiles**:

| Profile | Purpose |
|---|---|
| **Standard** | General-purpose secure cryptography (secure defaults). |
| **Post-Quantum** | Approved PQC algorithms (ML-KEM, ML-DSA; SLH-DSA where provided). |
| **Hybrid** | Classical + post-quantum mechanisms (e.g. X25519MLKEM768). |
| **FIPS-restricted** | Operations restricted to an appropriately validated module and approved configuration. |
| **Legacy** | Controlled compatibility and migration (restricted algorithms). |
| **Custom** | Organization-defined policy within platform security restrictions. |

Each profile **enforces** approved algorithm suites, provider restrictions, key-usage constraints,
and operation-specific requirements, and can be applied globally and per organization / project /
application / key (master prompt §7.10). Experimental algorithms are disabled in production by
default.

**Build approach:** target Go whose standard library provides a **FIPS 140-3 module mode** (the Go
Cryptographic Module), so a FIPS-restricted build is achievable later. Verify the exact module and
its validated algorithm list at the time of any FIPS work.

## Alternatives considered

1. **Pursue FIPS 140-3 validation now.** **Rejected:** expensive, slow, and premature with no
   committed customer; would constrain algorithm choices (and currently excludes stdlib ML-DSA).
2. **Ignore FIPS entirely.** **Rejected:** closes off regulated markets and would require rework.
3. **Claim FIPS because standardized algorithms are used.** **Rejected and forbidden** — false.

## Technical justification

- Policy profiles deliver crypto-agility and let a single platform serve regulated and
  general-purpose customers without forking.
- Building on Go's FIPS module mode keeps a validated build path open at low present cost.

## Security implications

- **FIPS-restricted ≠ more secure** by default; it restricts to validated configurations, which can
  **exclude** otherwise-desirable algorithms. Critically, stdlib `crypto/mldsa` is **not available
  under the FIPS 140-3 Go Cryptographic Module v1.0.0** — a FIPS-restricted profile **cannot**
  currently offer ML-DSA via stdlib. Track this; a FIPS build needs a separate ML-DSA plan or a
  later validated module.
- Policy enforcement must be centralized and fail-closed; a profile must not be silently downgraded.

## Commercial implications

- FIPS-restricted + compliance profiles are enterprise/sovereign selling points and pricing levers.
- Validation, when pursued, is a budgeted project with external lab lead time.

## Known limitations

- Using ML-KEM/ML-DSA/any standardized algorithm does **not** make a build FIPS-validated.
- The validated module's algorithm coverage changes over time and must be re-verified.
- No FIPS compliance or validation claim may be made without supporting evidence.

## Dependencies

- Algorithm registry + lifecycle states and the provider abstraction (assessment §3.3, §7.10).
- ADR-0002 for the FIPS-restricted custody/provider configuration.
- Current Go release notes and the Go Cryptographic Module validation certificate (verify at use).

## Acceptance criteria

- [ ] Policy-profile mechanism enforces algorithm/provider/key-usage/operation rules, versioned,
      and applicable at platform/org/project/app/key scope.
- [ ] Experimental algorithms disabled in production by default.
- [ ] A FIPS-restricted profile can be selected and, when active, restricts to the validated module
      and configuration (with the ML-DSA caveat documented).
- [ ] No FIPS/compliance claim appears in code, docs, or UI without cited evidence.

## Conditions for future reconsideration

- A customer/regulatory requirement for validated FIPS → initiate formal validation as a project.
- A later Go Cryptographic Module adds ML-DSA → revisit the FIPS-restricted PQC signature path.
