# 0001. Implementation language

- **Status:** Accepted (December 21, 2026)
- **Decision owner:** Ernest King Arthur (maintainer)
- **Issue:** #2
- **Library information checked:** December 2026

## Context

All four modules share one codebase. The language matters most for:

1. **PKCS#11 3.2.** This is the version that adds ML-KEM, ML-DSA and SLH-DSA. Discovery must be able to read these key types from HSMs.
2. **KMIP.** This is the second way to reach HSMs and key managers. Discovery needs a maintained client library under an open-source license.
3. **Cloud SDKs.** Official, supported SDKs for AWS KMS and Azure Key Vault / Managed HSM.
4. **CycloneDX.** A library that writes CycloneDX 1.6 or later, the versions that include cryptographic assets (CBOM).
5. **Audit and distribution.** Security teams at banks and operators must be able to review the code and run the tool easily, ideally as a single file with few dependencies.

The infrastructure-as-code templates (Terraform) are separate from this choice.

## Options compared

| | Go | Rust | Python |
|---|---|---|---|
| **PKCS#11 3.2 with post-quantum key types** | Yes: `eclipse-keypont/pkcs11-go` (v1.6, MIT) covers ML-KEM, ML-DSA and SLH-DSA. The established `miekg/pkcs11` targets PKCS#11 2.x. | Yes: `cryptoki` (v0.12, Apache-2.0, Parsec project) covers ML-KEM, ML-DSA and SLH-DSA. | Not confirmed: `python-pkcs11` lists support up to PKCS#11 2.40. |
| **KMIP client** | Good: `ovh/kmip-go` (Apache-2.0, actively released) supports KMIP 1.0–1.4. | Weak: the most complete crate, `cosmian_kmip`, uses the Business Source License, which is not open source. Open alternatives describe themselves as immature or work in progress. | Weak: `PyKMIP` has had no release for about five years and supports a subset of KMIP 1.x. |
| **Official cloud SDKs** | Yes, AWS and Azure, both long established. | Yes, AWS and Azure. The Azure SDK for Rust is newer; it left beta for a stable release after early 2025. | Yes, AWS and Azure, both long established. |
| **CycloneDX 1.6+ with CBOM** | Yes: `cyclonedx-go` v0.12 supports spec 1.0–1.7, including cryptographic properties. | Partly: `cyclonedx-bom` v0.9 supports spec 1.3–1.7; CBOM support not confirmed. | Yes: `cyclonedx-python-lib` includes the 1.6 cryptographic properties. |
| **Distribution** | Single binary. PKCS#11 needs cgo, so builds need a C toolchain. | Single binary. | Needs a Python runtime and installed packages. |
| **Review and contribution** | Simple, widely read in security and cloud tooling. | Strong memory safety; steeper learning curve and fewer potential reviewers. | Easiest to read; largest pool of contributors. |

Java was not compared in depth. Its post-quantum PKCS#11 support depends on the specific JDK build, and it brings a large runtime for a command-line tool.

## Decision

**Use Go.**

Go is the only option with maintained, open-source libraries for all four needs: PKCS#11 3.2 with post-quantum key types, KMIP, both cloud SDKs, and CycloneDX with CBOM. It also produces a single file that a security team can review and run.

Rust is a close second and leads on PKCS#11 maturity and memory safety. It falls behind because no open-source KMIP client is ready, so the project would have to build one. Python is the easiest to read but has the weakest support for the two protocols the project depends on most.

## Risks and how to limit them

- **`pkcs11-go` is a young project.** Keep all PKCS#11 calls behind one internal interface, so the binding can be replaced. Use `miekg/pkcs11` as a fallback for classical key types if needed.
- **`kmip-go` supports KMIP 1.0–1.4 only.** Newer KMIP versions may carry post-quantum attributes. Record the KMIP version in every scan result, and revisit when needed.
- **cgo complicates builds.** Build releases in CI for each supported platform, and document the requirements.
- **Library facts change.** Recheck the table before v1.0 and record any change here.

## Consequences for testing

Discovery is tested against **software tokens**: programs that behave like an HSM over PKCS#11 but run on an ordinary computer, including CI machines. No single open-source software token covers every key type the project reports, so the tests use three:

| Key types | Test token |
|---|---|
| Classical: RSA, ECDSA, AES | **SoftHSMv2** |
| ML-KEM (FIPS 203), ML-DSA (FIPS 204) | **Kryoptic**, which offers the PKCS#11 3.2 interface by default |
| SLH-DSA (FIPS 205) | **Mock token** (see below) |

SoftHSMv2 2.7.0 updated its PKCS#11 headers to version 3.2, but its release notes mention no ML-KEM, ML-DSA or SLH-DSA support. That is why a second token is needed.

**SLH-DSA.** No open-source software token with confirmed SLH-DSA support was found. Discovery only reads key metadata (key type and parameter set); it does not sign. So SLH-DSA handling is tested with a mock token that returns the attributes PKCS#11 3.2 defines for SLH-DSA keys. This fully tests the project's own code. It does not show how a real device behaves; that is checked against real HSMs during the Phase 2 pilots, and the documentation says so. SLH-DSA is also the conservative backup in the architecture, with ML-DSA as the main signature algorithm. Issue #26 tracks finding a software token that supports it.

In short: classical keys are tested with SoftHSMv2, ML-KEM and ML-DSA with Kryoptic, and SLH-DSA with a standards-based mock token until an open-source software token supports it; behavior on real hardware is confirmed during pilots.

## Follow-up work

1. Commit an empty Go project skeleton with folders for the four modules (the last item of issue #2).
2. Update issue #8 and ROADMAP.md to name the three test tokens.

## References

- eclipse-keypont/pkcs11-go: https://pkg.go.dev/github.com/eclipse-keypont/pkcs11-go
- miekg/pkcs11: https://github.com/miekg/pkcs11
- cryptoki (Rust): https://docs.rs/cryptoki
- python-pkcs11: https://github.com/pyauth/python-pkcs11
- ovh/kmip-go: https://github.com/ovh/kmip-go
- cosmian_kmip (BUSL-1.1): https://lib.rs/crates/cosmian_kmip
- PyKMIP: https://pypi.org/project/PyKMIP/
- Azure SDK for Rust, stable release: https://devblogs.microsoft.com/azure-sdk/from-beta-to-stable-announcing-the-azure-sdk-for-rust-ga/
- cyclonedx-go: https://pkg.go.dev/github.com/CycloneDX/cyclonedx-go
- cyclonedx-bom (Rust): https://docs.rs/crate/cyclonedx-bom/latest
- cyclonedx-python-lib: https://cyclonedx-python-library.readthedocs.io/
- SoftHSMv2 releases: https://github.com/softhsm/SoftHSMv2/releases
- Kryoptic: https://github.com/latchset/kryoptic
