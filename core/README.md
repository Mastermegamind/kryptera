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
| `core/format`    | The `KryptEnvelope v1` self-describing, authenticated wire format.                |
| `core/aead`      | AEAD primitives (AES-256-GCM) behind a provider-agnostic interface.               |
| `core` (root)    | High-level `Seal` / `Open`: secure-by-default authenticated encryption.           |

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
test vectors for AES-256-GCM, cross-language interoperability vectors, and
malformed-input fuzzing of the parser (AGENTS.md §4; tracked in the risk
register). These are TODO and this slice does **not** establish standards
conformance.
