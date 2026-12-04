<!--
SPDX-License-Identifier: Apache-2.0
Copyright (c) 2026 MegaMind Technologies LTD.
-->

# Kryptera Core

> **Status: EXPERIMENTAL — pre-independent-review. NOT production-ready.**
>
> This is the first vertical slice of the Kryptera Core cryptographic engine. It
> is a working, tested proof of the crypto-agile envelope architecture — **not**
> an approved production build. Per [ADR-0011](../docs/decisions/0011-security-assurance.md)
> and [AGENTS.md §3.8](../AGENTS.md), no crypto component is production-ready
> because its functional tests pass; it requires **independent, qualified
> security review** first. Numeric suite identifiers and the wire format are
> **PROVISIONAL** and will be frozen with cross-language test vectors
> ([docs/02 §8](../docs/02-cryptographic-architecture-and-format-spec.md)).

`core` is Apache-2.0 licensed open-foundation code. It depends only on the Go
standard library and **implements no novel cryptography** (AGENTS.md §3.1). All
primitives come from `crypto/aes`, `crypto/cipher`, and `crypto/rand`.

## Packages

| Package          | Responsibility                                                                    |
| ---------------- | --------------------------------------------------------------------------------- |
| `core/algorithm` | Suite identifiers, lifecycle states, and the suite registry (crypto-agility).     |
| `core/format`    | The `KryptEnvelope v1` (data + wrapped-key) and `KryptSignature v1` self-describing authenticated wire formats. |
| `core/aead`      | AEAD primitives (AES-256-GCM) behind a provider-agnostic interface.               |
| `core/sign`      | Signature primitives — ML-DSA-65 (`crypto/mldsa`), Ed25519, and the Ed25519+ML-DSA-65 hybrid (both must verify) — behind a key abstraction (docs/02 §2.3–§2.4). |
| `core/provider`  | The `Provider` abstraction (capabilities, not hard-coded algorithms); `SoftwareProvider` over the Go stdlib (docs/02 §2.1, ADR-0005). |
| `core/keys`      | KEK→DEK key-wrapping (`Wrap`/`Unwrap`) for the RPK→OMK→KEK→DEK hierarchy (docs/03 §3). |
| `core/keylifecycle` | Key lifecycle state machine (`Pending→Active→Deprecated→…→Destroyed`) with enforced, audited transitions (docs/03 §4). |
| `core/keyring`   | Rotation orchestration: versions of one logical key, non-destructive `Rotate`, and cheap `RotateAndReWrap` (docs/03 §5). |
| `core` (root)    | High-level `Seal` / `Open` (encryption) and `Sign` / `Verify` (signatures): secure-by-default. |

## Design properties demonstrated by this slice

- **Crypto-agility.** The suite is selected by a registry and identified by a
  stable `SuiteID` carried in the header; adding a suite does not change callers.
- **Algorithm lifecycle gating.** `Seal` refuses suites not `UsableForNewOps`
  (e.g. under-review); `Open` refuses `disabled`/`revoked` suites. Fail-closed.
- **Downgrade / confusion resistance.** The **entire header is bound as the AEAD
  associated data**, so tampering with the suite id, key id, nonce, or any header
  field makes `Open` fail authentication
  ([docs/02 §4.3](../docs/02-cryptographic-architecture-and-format-spec.md)).
- **No caller-supplied nonces.** `Seal` draws a fresh nonce from `crypto/rand`,
  structurally preventing nonce reuse at this layer.
- **No decryption oracle.** `Open` returns a single generic error on any
  authentication failure.
- **Provider abstraction.** AEAD construction and the CSPRNG are obtained from a
  `Provider`, so a future HSM/KMS provider drops in without touching callers.
- **Authenticated key-wrapping.** A key (e.g. a DEK) is wrapped by sealing it
  under a wrapping key as a `type = wrapped-key` envelope. The wrapped key's id
  and a domain-separation **`Purpose`** are bound into the authenticated header,
  so a key wrapped for one role (`UnwrapExpecting`) cannot be used as another, and
  the wrapping key cannot be substituted (docs/03 §3). Lifecycle gating applies to
  wrap/unwrap, so a revoked suite fails closed.
- **Audited key lifecycle.** A key version moves through
  `Pending→Active→Deprecated→Suspended→Expired→Revoked→Destroyed` only via
  transition methods; state is encapsulated, so no change can bypass the audit
  log, and every transition requires an actor and a reason (docs/03 §4.1
  NORMATIVE). `Revoked`/`Destroyed` are terminal for use; the zero-value state
  grants no capability (fail-closed). Note this is **distinct** from the
  algorithm/suite lifecycle in `core/algorithm` (which gates whether a *suite* may
  be used); this gates whether a *key* may be used.
- **Signatures with identity binding.** `Sign`/`Verify` produce a
  `KryptSignature v1` whose signed data is a canonical encoding binding the suite
  and key identity to the message hash (docs/02 §5.1) — so rewriting the suite id
  or key id in the header breaks verification (algorithm-/key-substitution
  resistance). Verification is **fail-closed** (unknown/revoked suites and a
  key-vs-signature suite mismatch are refused), supports **detached or embedded**
  messages, and the **hybrid** suite requires *both* component signatures to
  verify (docs/02 §2.4). SLH-DSA is intentionally absent (needs an external,
  independently reviewed provider — ADR-0005).
- **Non-destructive rotation.** `keyring.Rotate` mints a new Active version and
  marks the prior primary Deprecated, so objects wrapped under older versions
  still unwrap during migration. `RotateAndReWrap` re-seals wrapped child keys
  under the new version **without touching data ciphertext** (docs/03 §5 cheap
  re-wrap), and re-wraps every child *before* committing the rotation — so a
  failure leaves the keyring and all blobs unchanged (all-or-nothing).

## Example

```go
reg := algorithm.Default()
key := make([]byte, 32) // in production: a DEK from the key hierarchy, never a literal
rand.Read(key)

var keyID [16]byte
env, err := core.Seal(reg, algorithm.SuiteAES256GCM, key, keyID, 1, []byte("hello"), []byte("tenant=acme"))
// ...
plaintext, header, err := core.Open(reg, key, env)
```

## Testing

Functional round-trip, tamper-detection, negative-path, and lifecycle-gating
tests, run with the race detector:

```sh
go test -race -cover ./...
```

**Not yet covered (required before any production use):** NIST CAVP / known-answer
test vectors for AES-256-GCM, **ML-DSA and Ed25519**, cross-language
interoperability vectors, and malformed-input fuzzing of the parsers (AGENTS.md
§4; tracked in the risk register). These are TODO and this slice does **not**
establish standards conformance. Note `crypto/mldsa` is unavailable under the
FIPS 140-3 Go Cryptographic Module v1.0.0 (ADR-0003); a FIPS profile must account
for that.

**Also out of scope here:** the FIPS-restricted wrapping profile (AES-KWP /
RFC 5649, docs/03 §3), the key **lifecycle state machine**, custody/RPK sealing,
rotation orchestration, access control, and persistence (docs/03 §4–§8) — `core`
is the data-plane mechanism; those are control-plane concerns.
