# Cryptographic Resilience Platform

[![DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.25468363.svg)](https://doi.org/10.5281/zenodo.25468363)

An open-source platform to help U.S. financial institutions and critical infrastructure operators move cloud systems to NIST post-quantum cryptography, with keys anchored in hardware security modules (HSMs).

> **Status: early development.** Work begins in January 2027. None of the four modules below is working yet; each is marked **planned** until it has a tested release. See [ROADMAP.md](ROADMAP.md).

## What it is for

NIST published the first post-quantum standards in August 2024: FIPS 203 (ML-KEM), FIPS 204 (ML-DSA) and FIPS 205 (SLH-DSA). Moving to them is a large job. Organizations need to know where their cryptography is, which keys and algorithms are at risk, what order to fix things in, and how to prove the result.

This project aims to help with that job in cloud environments where keys are generated, stored and governed in HSMs. It is built on two ideas:

- **HSM-anchored trust.** Every key in the cloud environment should trace back to a root held in an HSM.
- **Crypto-agility.** Algorithms should be replaceable at the HSM root without redesigning everything below it.

The project is vendor-neutral. It talks to HSMs through the open standards PKCS#11 and KMIP, and to cloud providers through their published key-management APIs.

## Modules

| Module | What it will do | Status |
|---|---|---|
| 1. Discovery | Scan cloud key-management services and HSM configurations, and produce a cryptographic bill of materials (CBOM). | Planned |
| 2. Reference architecture and templates | Describe an HSM-anchored key hierarchy, and provide infrastructure-as-code templates for AWS and Azure. | Planned |
| 3. Migration planner | Compare the inventory against federal transition dates and suggest an order of work. | Planned |
| 4. Verification suite | Check automatically that approved algorithms are in use and that every key traces back to the HSM. | Planned |

The design is described in [docs/architecture.md](docs/architecture.md).

## Why now

These federal documents shape the project. Brief notes on how each one is used are in [docs/architecture.md](docs/architecture.md#federal-references).

- **NIST FIPS 203, 204 and 205** (August 13, 2024): the post-quantum algorithm standards.
- **Executive Order 14412**, *Securing the Nation Against Advanced Cryptographic Attacks* (June 22, 2026): sets federal deadlines for high-value and high-impact systems, asks Sector Risk Management Agencies to help critical infrastructure owners plan their transitions, and directs CISA to publish minimum elements for a cryptographic bill of materials.
- **NIST IR 8547**, *Transition to Post-Quantum Cryptography Standards* (final, October 27, 2026): quantum-vulnerable algorithms deprecated after 2030 and disallowed after 2035.
- **NSA advisory**, *Immediate Actions to Push Toward Post-Quantum* (December 2, 2026): urges owners, operators and vendors of National Security Systems to speed up their migration.

NIST said in December 2026 that it intends to publish a faster timeline. For that reason the migration planner will treat dates as configuration, not code.

## Who it is for

- Security and cryptography teams at banks, credit unions, insurers, payment processors and market utilities
- Operators of critical infrastructure that runs on AWS or Azure
- Auditors and assessors who need evidence of the state of an organization's cryptography

The project does not give legal or compliance advice. Its output is meant to help qualified people make decisions; it does not replace them.

## Getting started

There is nothing to install yet. Until the first release:

- Read the [roadmap](ROADMAP.md) and the [architecture](docs/architecture.md).
- Developers can build the empty command-line tool from source with Go 1.25 or later. It only reports the status of each module:

  ```
  go run ./cmd/crp status
  ```

- Comment on the design in GitHub Issues or Discussions.
- See [CONTRIBUTING.md](CONTRIBUTING.md) if you would like to help.

## Security

Please do not report security problems in public issues. See [SECURITY.md](SECURITY.md).

## Citing this project

Each release is archived on Zenodo. To cite the project as a whole, use DOI [10.5281/zenodo.25468363](https://doi.org/10.5281/zenodo.25468363), which always points to the latest release. Each release also has its own DOI, listed on the Zenodo record. Citation details are in [CITATION.cff](CITATION.cff).

## License

Apache License 2.0. See [LICENSE](LICENSE).

## Maintainer

Ernest King Arthur, CISSP, CCSP
