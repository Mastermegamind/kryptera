# Security Review Policy

**A product of MegaMind Technologies LTD.**

Kryptera is cryptographic infrastructure; security review is a release gate, not an afterthought.

## Core principle

> **No cryptographic feature is production-ready solely because its functional tests pass.**
> Security-critical components require **independent, qualified security review before production
> release** (master prompt §25, §26).

## What counts as "security-critical"

- The cryptographic core: primitives, AEAD, KEM, signatures, KDF, RNG, and the versioned
  self-describing formats.
- Key management and the root-key custody design (see
  [ADR-0002](../decisions/0002-root-key-custody-and-provider-architecture.md)).
- Authentication, authorization, and **multi-tenant isolation** boundaries.
- Provider integrations (HSM/PKCS#11/TPM/cloud KMS) and the License Manager signing path.

## Review stages

1. **Design review** — threat model and architecture reviewed before coding a security-critical
   component. Track hazards in [`docs/risks/`](../risks/).
2. **Implementation review** — crypto-competent code review on every PR touching the above
   (see [code-review-policy](code-review-policy.md)).
3. **Automated assurance** — KATs/NIST vectors, interoperability vectors, negative-authz,
   cross-tenant isolation, nonce-handling, downgrade-resistance, fuzzing on parsers, `-race`,
   plus `govulncheck` and secret scanning in CI.
4. **Independent external review** — a qualified third party reviews the Core, the chosen PQC
   provider usage, the key hierarchy/custody, and tenant isolation **before the internal pilot
   (Phase 5) and before public release (Phase 6)**. Findings are remediated and re-verified.

## Vulnerability handling

Reports come through the private channel in [`SECURITY.md`](../../SECURITY.md) — **never** public
issues. We practice coordinated disclosure, publish advisories, and maintain a remediation record.

## Compliance honesty

- Using a NIST-standardized algorithm does **not** make a build FIPS-validated. The exact module,
  version, operating environment, and configuration must be verified (see
  [ADR-0003](../decisions/0003-fips-and-cryptographic-compliance-strategy.md)).
- Make no "quantum-proof", "unhackable", "certified", "validated", "zero-knowledge", or
  "end-to-end" claims without supporting evidence.

## Pre-release checklist (abridged)

- [ ] Threat model current; residual risks recorded.
- [ ] KATs/NIST vectors and interop vectors pass.
- [ ] Negative-authz and cross-tenant isolation tests pass.
- [ ] Downgrade/confusion and nonce-handling tests pass; parsers fuzzed.
- [ ] `govulncheck` clean; dependencies pinned; SBOM + CBOM produced.
- [ ] Independent external review complete; findings remediated and re-verified.
- [ ] Release artifacts signed; disclosure channel live.
