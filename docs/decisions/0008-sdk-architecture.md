# ADR-0008 — SDK Architecture

| Field | Value |
|---|---|
| **Decision ID** | ADR-0008 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted** |
| **Resolves** | Decision #7 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

SDKs are the primary developer surface. Some operations are best done locally (client-side
encryption, offline verification, embedded use); others require the managed API (managed keys,
custody, audit). Languages differ in their ability to run PQC locally.

## Decision

**Hybrid local + remote SDKs**, with a consistent high-level API across languages.

- SDKs support **both** local cryptographic operations (where the language/runtime can do them
  safely) **and** remote API integration, behind one coherent interface (GenerateKey, Encrypt,
  Decrypt, Sign, Verify, Wrap/Unwrap, StoreSecret/RetrieveSecret, VerifyCertificate, DiscoverAlgorithms).
- **High-level, secure-by-default APIs** are separated from low-level primitives.
- **Priority:** Go SDK (local + remote) and CLI first; **PHP as a compatibility SDK** for existing
  apps (remote API; not a dependency of Core or the Go-first roadmap); other SDKs (Rust, Python, JS/TS,
  Dart, Java/Kotlin, C#, C/C++, Swift) per validated demand.
- Public **verification libraries** stay Apache-2.0 and support **offline verification**.

## Alternatives considered

1. **Remote-only (thin) SDKs.** Simpler, but blocks client-side encryption, offline/embedded, and
   zero-knowledge/local trust models (ADR-0009). Rejected.
2. **Local-only SDKs.** Can't reach managed custody/audit; rejected.
3. **Per-language bespoke APIs.** Rejected: inconsistent DX and interop risk.

## Technical justification

Hybrid SDKs serve both the developer-first local use case and the managed-service motion from one
mental model; local crypto reuses the same vetted primitives/formats as the server for interop.

## Security implications

- High-level defaults steer developers away from footguns; low-level ops are opt-in and documented.
- Local operations must use the same authenticated formats and pass the same interop vectors to
  prevent divergence and downgrade/confusion issues.
- Languages without safe PQC locally fall back to remote for those operations (documented clearly).

## Commercial implications

- Local/offline capability supports Embedded and Sovereign editions; remote supports Cloud.

## Known limitations

- Maintaining parity and interop across many languages is ongoing cost → gate new SDKs on demand.

## Dependencies

- Frozen format spec + cross-language test vectors (assessment §3.4); ADR-0005 (providers).

## Acceptance criteria

- [ ] Go SDK provides local + remote; CLI covers the §6.16 commands.
- [ ] Cross-language interop vectors pass between SDKs and server.
- [ ] High-level vs low-level API separation documented.

## Conditions for future reconsideration

- Demand data reprioritizes the SDK language order.
