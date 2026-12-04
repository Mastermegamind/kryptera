# Initial risk register
| ID | Risk | Mitigation / gate | Status |
|---|---|---|---|
| R01 | Unfinalized licensing/CLA | Legal review before distribution or external contributions | Open |
| R02 | Software root custody compromise | Threat model, reviewed wrapping and recovery, hardware roadmap | Open |
| R03 | Incorrect FIPS claims | Verify exact module and certificate; fail closed | Open |
| R04 | Unprotected main | Configure and verify GitHub rules | Open |
| R05 | No independent reviewer | Identify reviewer and budget before pilot | Open |
| R06 | Public repository exposure | Verify visibility; keep proprietary material out; owner decides visibility | Open |
| R07 | Nonce reuse / unsafe framing | Reviewed format and nonce strategy; XChaCha is not nonce-misuse resistant | Open |
| R08 | Provider capability or validation mismatch | Verify exact versions and policy tests | Open |
| R09 | Cross-region leakage | Residency threat model including telemetry/backups | Open |
| R10 | Advanced trust model downgrade | Separate reviewed protocols and explicit modes | Open |

## Phase 0 threat register
See [Security Threat Model](../phase-0/01-security-threat-model.md) for T01–T24, controls and verification gates. All threats remain open pending design, implementation evidence and review. Risk owners and residual acceptance are not yet assigned.
