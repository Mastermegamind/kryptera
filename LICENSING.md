# Kryptera Licensing

**A product of MegaMind Technologies LTD.**

> ⚠️ **DRAFT — pending legal review.** The licensing *direction* below is approved for
> architecture planning (Decision #1 / [ADR-0001](docs/decisions/0001-licensing-and-ip-architecture.md)).
> **Final legal wording, the BSL Additional Use Grant, the Commercial Licence text, and the
> Contributor License Agreement are NOT yet in effect** and must be reviewed by a qualified
> licensing lawyer before they bind anyone. No Business-Source- or Commercial-licensed source
> exists in this repository yet.

Kryptera uses a **multi-licence open-core** model. Which licence applies depends on the
component. Source files carry an **SPDX** identifier; each top-level component directory will
carry its own `LICENSE` file as it is created.

## Tiers

| Tier | Licence | SPDX | Components |
|---|---|---|---|
| Open-source foundation | **Apache License 2.0** | `Apache-2.0` | Core, SDKs, CLI, protocol specs, **verification libraries**, test vectors, examples, docs |
| Source-available server | **Business Source License 1.1** | `BUSL-1.1` | Server, Keys, Vault, Gateway, PKI, Audit — **converts to Apache-2.0 four years** after each version's first public release |
| Proprietary / commercial | **Kryptera Commercial License** | `LicenseRef-Kryptera-Commercial` | Enterprise, Cloud, Sovereign, Drive, Backup, Connect, Shield; Sign signing *service*; IoT (dual) |

Licence texts live in [`LICENSES/`](LICENSES/): `Apache-2.0.txt`, `BSL-1.1.txt`, `Commercial.txt`.
The root [`LICENSE`](LICENSE) is Apache-2.0, the licence of the open foundation that forms the
bulk of the public codebase; **this does not place BSL or Commercial components under Apache-2.0** —
those are governed by their own directory `LICENSE` and SPDX headers.

## BSL 1.1 parameters (proposed)

| Parameter | Value |
|---|---|
| Licensor | MegaMind Technologies LTD |
| Licensed Work | Kryptera Server and selected key-management services |
| Additional Use Grant | Personal, educational, internal-commercial, and self-hosted use permitted; **offering a competing managed/hosted service, or reselling the server, is not permitted** (exact wording pending counsel) |
| Change Date | Four (4) years after the applicable version's first public distribution |
| Change License | Apache License 2.0 |

## Open legal questions (for counsel — tracked as ADR-0001 OI-4)

1. **BSL change-licence compatibility.** The BSL 1.1 covenant requires the Change License to be
   **GPL-compatible**. Apache-2.0 is compatible with **GPLv3** but **not GPLv2**. Confirm this
   satisfies the covenant, or select a change licence/version that does.
2. **"Competing service" definition.** The Additional Use Grant must define the restricted
   activity precisely enough to be enforceable without chilling legitimate self-hosting.
3. **Sign split (ADR-0001 OI-1).** Verification libraries/APIs and offline/QR verification stay
   **Apache-2.0**; only the signing *service/orchestration* is BSL/Commercial.
4. **BSL is "source-available," not OSI "open source."** Public messaging must not call BSL
   components "open source" before the Change Date.
5. **Trademark.** "Kryptera" and branding are retained by MegaMind, separate from code licences
   (see [`TRADEMARK.md`](TRADEMARK.md)).

## Using Kryptera

- **Embedding the Apache-2.0 Core/SDK/CLI** in your own application (including proprietary and
  commercial applications) is permitted under Apache-2.0, with its patent grant, once those
  components are published.
- **Contributions** are accepted under the [CLA](CLA.md) (pending legal review).
- For **commercial licensing** or BSL exceptions, contact MegaMind Technologies LTD.
