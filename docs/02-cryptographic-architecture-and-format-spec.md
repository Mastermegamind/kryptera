# Kryptera — Cryptographic Architecture & Data Format Specification

**A product of MegaMind Technologies LTD.** *Cryptography for a New Era.*

| | |
|---|---|
| **Document** | Cryptographic Architecture + Data Format Specification (§30 deliverables #4, #10) |
| **Version** | v0.1 — DRAFT for review |
| **Date** | 2026-12-04 |
| **Scope** | Kryptera Core: provider/registry model, operations, key hierarchy, and the on-the-wire/at-rest formats for the MVP |
| **Status** | **Draft.** Must be reviewed (incl. independent crypto review) and frozen before Core implementation ([ADR-0011](decisions/0011-security-assurance.md)). Test vectors are a precondition of "frozen". |
| **References** | [Assessment §3.3–3.5, §8](00-architecture-feasibility-assessment.md) · [Threat model](01-security-threat-model.md) · ADR-0005 (providers) · ADR-0007 (AEAD) · ADR-0003 (FIPS/profiles) · ADR-0002 (custody) |

> **Honesty tags:** **[NORMATIVE]** a binding rule for conforming implementations · **[DRAFT]** likely
> to change in review · **[OPEN]** unresolved, tracked. This document uses RFC 2119 keywords
> (MUST/SHOULD/MAY) for [NORMATIVE] statements.
>
> This specification does **not** authorize implementation. Values marked *provisional* (e.g.
> numeric identifiers) are placeholders to be fixed in the frozen v1 with accompanying test vectors.

---

## 1. Goals & non-goals

**Goals**
1. **Crypto-agility:** algorithms, suites, keys, and providers are swappable without changing
   application code or stored data semantics.
2. **Self-describing, authenticated formats:** every ciphertext and signature carries enough
   *authenticated* metadata to be decrypted/verified and migrated later.
3. **Downgrade & confusion resistance:** an attacker cannot force a weaker algorithm or reinterpret
   one object as another [NORMATIVE].
4. **Interoperability:** identical results across SDKs/languages, pinned by shared test vectors.
5. **Secure defaults:** high-level APIs choose safe parameters; misuse (e.g. nonce reuse) is
   structurally prevented.

**Non-goals (this version):** PKI/certificate formats, TLS, secrets-engine formats, zero-knowledge/
E2E protocols, HSM/PKCS#11 provider wire details. These get their own specs.

## 2. Architecture overview

```
   High-level API (SDK/CLI)  ──┐   secure-by-default operations
   Low-level API            ──┘   (explicit primitives, opt-in)
            │
            ▼
   ┌──────────────── Kryptera Core ────────────────┐
   │  Policy engine (profiles)  ── ADR-0003          │
   │  Algorithm registry (+ lifecycle states)        │
   │  Provider registry  ── ADR-0005                 │
   │     SoftwareProvider (stdlib) | SLHSignProvider │
   │     | PKCS11 | CloudKMS | TPM  (future)         │
   │  Format codec (envelope + signature)            │
   │  Key manager (RPK→OMK→KEK→DEK, envelope enc)    │
   │  RNG (crypto/rand)                              │
   └─────────────────────────────────────────────────┘
```

Core has **no** dependency on server/dashboard/billing/cloud [NORMATIVE, assessment §10].

### 2.1 Provider abstraction [NORMATIVE]

A `Provider` exposes capabilities, not hard-coded algorithms. Conceptual interface:

```
Provider:
  Capabilities() -> {aead[], kem[], sign[], hash[], kdf[]}
  AEAD(alg)      -> seal/open
  KEM(alg)       -> encapsulate/decapsulate/keygen
  Signer(alg)    -> sign/verify/keygen
  Hash(alg) / KDF(alg) / RandomReader()
```

- The **default** is `SoftwareProvider` (Go stdlib: `crypto/mlkem`, `crypto/mldsa`, `crypto/aes`+GCM,
  `crypto/sha3`, `crypto/hkdf`, `crypto/ecdsa`, `crypto/ed25519`; `x/crypto` for Argon2id,
  XChaCha20-Poly1305) [ADR-0005].
- A `provider_id` MAY be bound in metadata when it affects interpretation (e.g. HSM-held keys), but
  algorithm identity MUST be provider-independent so the same ciphertext verifies across providers.
- RNG MUST be `crypto/rand` [NORMATIVE]; `math/rand` is banned for cryptographic use.

### 2.2 Algorithm registry & lifecycle [NORMATIVE]

Each algorithm has: stable `alg_id`, human name, category, parameters, supported providers, and a
**lifecycle state** (assessment §7.10): `Experimental · Under review · Approved · Recommended ·
Restricted · Deprecated · Disabled · Revoked`.

- **Experimental/Under review** algorithms MUST be disabled in production by default.
- New *encryption/signing* operations MUST refuse `Deprecated/Disabled/Revoked` algorithms; *decrypt/
  verify* MAY still process `Deprecated` (for migration) but MUST refuse `Revoked`.
- SLH-DSA is **Under review** until its external provider is independently reviewed [ADR-0005].

### 2.3 Cryptographic suites

A **suite** names a vetted bundle so callers pick intent, not primitives. Provisional set:

| Suite (name) | KEM / key-estab | AEAD | Sig | Hash/KDF | Notes |
|---|---|---|---|---|---|
| `AEAD-AES256GCM` | n/a (symmetric/DEK) | AES-256-GCM | — | SHA-256 / HKDF | Default data encryption [ADR-0007] |
| `AEAD-XCHACHA20` | n/a | XChaCha20-Poly1305 | — | SHA-256 / HKDF | Large/streaming, 192-bit nonce |
| `HPKE-MLKEM768-AES256GCM` | ML-KEM-768 | AES-256-GCM | — | HKDF-SHA256 | PQ public-key encryption (KEM→DEK) |
| `HYBRID-X25519MLKEM768-AES256GCM` | X25519 + ML-KEM-768 | AES-256-GCM | — | HKDF-SHA256 | Hybrid KEM (HNDL mitigation) |
| `SIG-MLDSA65` | — | — | ML-DSA-65 | SHA-512 | PQ signatures (default sig) |
| `SIG-ED25519` | — | — | Ed25519 | SHA-512 | Classical/interop |
| `SIG-HYBRID-ED25519-MLDSA65` | — | — | Ed25519 + ML-DSA-65 | SHA-512 | Hybrid signature (both MUST verify) |

[OPEN] Final suite list, defaults per policy profile, and ML-KEM-1024 / ML-DSA-87 high-security
variants to be confirmed with the Key Management spec.

### 2.4 Hybrid constructions [NORMATIVE]

- **Hybrid KEM:** combine shared secrets with a standardized construction (e.g. X25519MLKEM768 as in
  TLS). Kryptera MUST NOT invent a custom combiner [CONFIRMED assessment §7.4]; concatenate inputs
  into a single KDF per the referenced standard, with domain separation.
- **Hybrid signatures:** both component signatures MUST be present and MUST BOTH verify; failure of
  either is a verification failure. No custom signature-combination scheme.

## 3. Key hierarchy & operations

### 3.1 Hierarchy (envelope encryption) [NORMATIVE]

```
RPK (custody provider — software for MVP, ADR-0002)
  └─ OMK (per organization/tenant)   wrapped by RPK
       └─ KEK (per project/application) wrapped by OMK
            └─ DEK (per data unit)       wrapped by KEK
```

- Data is encrypted with a **DEK**; the DEK is wrapped (key-wrap/AEAD) by the KEK; KEKs by OMK; OMK
  by RPK. Plaintext DEKs/KEKs/OMK MUST NOT be persisted.
- Each key has: `key_id`, `key_version`, purpose, algorithm/suite, protection level
  (software/hardware/external/customer), and lifecycle state.
- **Rotation is non-destructive** [NORMATIVE, §13]: a new `key_version` is created; prior versions
  are retained (state `Deprecated`) so existing objects still decrypt/verify. Destruction is explicit
  and auditable.
- Tenants have **separate key hierarchies** (isolation, threat model TB-4).

### 3.2 Key operations

Encrypt/Decrypt, Sign/Verify, WrapKey/UnwrapKey, DeriveKey (HKDF), Hash, GenerateKey, RotateKey.
High-level `Encrypt` performs envelope encryption (generate DEK → encrypt data → wrap DEK) and emits
one self-describing envelope (§4).

### 3.3 Key derivation & domain separation [NORMATIVE]

- KDF is **HKDF** (extract/expand) with SHA-256/-512 per suite.
- Every derivation MUST include a **distinct, documented `info`/label** (domain separation) so keys
  for different purposes (wrap vs. MAC vs. subkey) are independent.
- Password hashing (auth, not key-wrap of data) uses **Argon2id** with benchmarked parameters; PBKDF2
  only where required for interop [ADR per §7.8].

## 4. Data format: `KryptEnvelope` v1

A self-describing, authenticated container for encrypted data. Binary, length-prefixed, with an
**authenticated header** (bound as AEAD associated data). [DRAFT — field sizes/ids provisional.]

### 4.1 Layout

```
KryptEnvelope v1
┌───────────────────────────────────────────────────────────────────────────┐
│ HEADER (authenticated as AEAD AAD — see §4.3)                               │
│  magic        : 4 bytes  = "KRY1"  (0x4B 0x52 0x59 0x31)                     │
│  type         : 1 byte   = 0x01 (enveloped-data)                            │
│  format_ver   : 1 byte   = 0x01                                             │
│  suite_id     : 2 bytes  (big-endian; from suite registry §2.3)             │
│  flags        : 2 bytes  (bitfield §4.2)                                     │
│  key_id       : 16 bytes (opaque key identifier)                            │
│  key_version  : 4 bytes  (big-endian uint32)                                │
│  provider_id  : 2 bytes  (0 = unspecified/portable)                         │
│  nonce_len    : 1 byte                                                       │
│  nonce        : nonce_len bytes (IV/nonce for the AEAD)                      │
│  encaps_len   : 2 bytes  (0 if no KEM)                                       │
│  encapsulation: encaps_len bytes (KEM ciphertext / wrapped-DEK, per suite)  │
│  aad_ext_len  : 2 bytes  (length of caller-supplied additional AAD)         │
│  aad_ext      : aad_ext_len bytes (optional caller context/purpose binding) │
├───────────────────────────────────────────────────────────────────────────┤
│ BODY                                                                        │
│  ct_len       : 8 bytes  (big-endian uint64; or 0xFFFF… for streamed)       │
│  ciphertext   : ct_len bytes                                                │
│  tag          : 16 bytes (AEAD authentication tag)                          │
└───────────────────────────────────────────────────────────────────────────┘
```

Text contexts (e.g. CLI output) MAY wrap the binary in a PEM-like armor
(`-----BEGIN KRYPTERA ENVELOPE-----`, base64) [DRAFT].

### 4.2 Flags (bitfield)

| Bit | Meaning |
|---|---|
| 0 | KEM/public-key mode (encapsulation present) |
| 1 | Hybrid KEM |
| 2 | Streaming/chunked body (see §4.4) |
| 3 | Caller AAD present (`aad_ext`) |
| 4 | Compressed plaintext **(reserved — OFF by default; see §7 security note on compression)** |
| 5–15 | Reserved, MUST be 0 |

### 4.3 Authentication & binding [NORMATIVE]

- The **entire HEADER** (magic … aad_ext) is passed as the AEAD **associated data**. Any tampering
  with `suite_id`, `key_id`, `key_version`, flags, nonce, encapsulation, or caller AAD therefore
  causes authentication failure. This is the primary **downgrade/confusion-resistance** mechanism
  (threat model §7.5).
- `magic` + `type` + `format_ver` + `suite_id` bind the object's identity so one object type/suite
  cannot be reinterpreted as another [NORMATIVE].
- Decryptors MUST verify the tag **before** releasing any plaintext, and MUST reject unknown
  `magic`/`type`/`format_ver` and `Disabled/Revoked` suites.

### 4.4 Nonce & streaming rules [NORMATIVE]

- Nonces MUST be unique per key. Default: random nonce from `crypto/rand` of the suite's size
  (AES-GCM 12 bytes; XChaCha20 24 bytes). Callers MUST NOT supply nonces via the default API.
- Per-key usage limits MUST be enforced (bounded number of encryptions per AES-GCM key) and rotation
  triggered before limits are approached (threat model §7.5).
- **Streaming:** large data is split into fixed-size chunks, each an independent AEAD segment whose
  AAD binds the header + a monotonically increasing chunk index + a final-chunk flag, preventing
  truncation/reordering [DRAFT — chunk scheme to be specified with vectors].

## 5. Data format: `KryptSignature` v1

A detached-or-embedded signature container. [DRAFT]

```
KryptSignature v1
  magic        : 4 bytes = "KRS1"
  type         : 1 byte  = 0x02 (signature)
  format_ver   : 1 byte  = 0x01
  suite_id     : 2 bytes (SIG-* suite)
  flags        : 2 bytes (bit0 detached, bit1 hybrid, bit2 has-timestamp)
  key_id       : 16 bytes
  key_version  : 4 bytes
  signed_attrs_len : 2 bytes
  signed_attrs : signed_attrs_len bytes (canonical; see §5.1)
  sig_len      : 4 bytes
  signature    : sig_len bytes (for hybrid: length-prefixed concatenation of components)
  [message]    : present iff not detached
```

### 5.1 Signed attributes & what is signed [NORMATIVE]

- The signature covers a canonical encoding of: `magic|type|format_ver|suite_id|key_id|key_version|
  signed_attrs|H(message)` where `H` is the suite hash. Including the suite + key identity in the
  signed data gives **algorithm-substitution / key-substitution resistance** (threat model §7.3, §7.5).
- `signed_attrs` MAY include purpose/context and a trusted timestamp reference (LTV/timestamping is a
  later Sign-specific extension). Verifiers MUST reject a signature whose `suite_id` is
  `Disabled/Revoked`.
- **Hybrid:** both component signatures MUST verify (§2.4).

## 6. Versioning & migration [NORMATIVE]

- `format_ver` increments on breaking format changes; readers MUST reject versions they don't
  implement rather than guess.
- `suite_id` + the algorithm registry drive algorithm migration: data can be **re-encrypted** to a
  new suite/key on rotation; `Deprecated` suites remain decryptable; `Revoked` suites are refused.
- No in-band downgrade signaling exists; there is no "negotiation" field an attacker could exploit.

## 7. Security considerations (summary; see [threat model](01-security-threat-model.md))

- **Downgrade/confusion:** header-as-AAD + identity binding (§4.3, §5.1). [NORMATIVE]
- **Nonce reuse:** structural prevention (§4.4), per-key limits, XChaCha for high volume.
- **Metadata minimization:** only fields needed for interpretation are included; no plaintext-derived
  or unnecessarily sensitive metadata [CONFIRMED §8]. `key_id` is opaque (not a filename/secret).
- **Compression:** OFF by default; compression-then-encryption can leak via length (CRIME/BREACH-style
  risks). Enabling it requires a documented, reviewed decision [DRAFT].
- **Memory:** Go cannot guarantee zeroization; keys MAY persist in memory [RESIDUAL].
- **PQC maturity:** suites isolate algorithms; migration is a suite/key change, not a rewrite.

## 8. Test vectors & interoperability [NORMATIVE]

Freezing v1 REQUIRES:
1. **NIST KATs** for ML-KEM, ML-DSA, SHA-2/3, and AEAD test vectors (AES-GCM, (X)ChaCha20-Poly1305).
2. **Kryptera envelope/signature vectors** (`kryptera-test-vectors`): known inputs → exact bytes, for
   each suite, including negative cases (tampered header, wrong key, downgraded suite, truncated
   stream) that MUST fail.
3. **Cross-language interop:** every SDK encodes/decodes identical vectors (ADR-0008, ADR-0011).

A conforming implementation MUST pass all three before any "frozen"/production claim.

## 9. Open items

- [OPEN] Final numeric `suite_id`/`alg_id`/`provider_id` assignments (fixed with the frozen v1).
- [OPEN] Streaming/chunk AEAD scheme detail + vectors.
- [OPEN] Key-wrap algorithm choice for DEK/KEK wrapping (AEAD vs. deterministic KW) — resolve in the
  Key Management Architecture spec.
- [OPEN] Canonical encoding rules for `signed_attrs` (deterministic serialization).
- [OPEN] Armor/PEM text encoding details.
- [OPEN] Independent cryptographic review of this spec before freeze (ADR-0011).

## 10. Maintenance

This document is frozen only when §8 vectors exist and independent review is complete. Changes after
freeze go through `format_ver`/suite-registry versioning, never silent reinterpretation. Mirror new
hazards into the [risk register](risks/).
