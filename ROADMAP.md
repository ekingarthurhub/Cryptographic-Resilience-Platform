# Roadmap

This is a plan, not a promise. Dates are targets and may move. A module stays marked **planned** until a tested release ships, and then moves to **experimental** or **stable**. Progress is tracked in GitHub milestones.

| Status label | Meaning |
|---|---|
| Planned | Designed or described, not yet built |
| In progress | Code exists on the main branch, not yet released |
| Experimental | Released and tested, but interfaces may change |
| Stable | Released, tested and covered by the versioning policy |

## Phase 1: Build (January – December 2027)

Goal: a v1.0 release with all four modules working against AWS and Azure and at least two HSM setups. One of these will be open-source software test tokens, so anyone can reproduce the tests. They are SoftHSMv2 for classical keys, Kryoptic for ML-KEM and ML-DSA, and a mock token for SLH-DSA until a software token supports it (see [decision record 0001](docs/decisions/0001-implementation-language.md)).

### Q1 2027: Foundations and Discovery (v0.1)

- Repository, continuous integration, signed releases and Zenodo archiving
- Common key-and-algorithm data model shared by all modules
- Discovery, first version: read-only scans of AWS KMS and Azure Key Vault / Managed HSM, and of HSMs over PKCS#11
- CBOM output in CycloneDX format
- Track CISA's minimum elements for a CBOM (directed by EO 14412, Sec. 5(d); due about March 2027) and adopt them once published

### Q2 2027: Reference architecture and templates (v0.2)

- Written HSM-anchored key hierarchy (see [docs/architecture.md](docs/architecture.md))
- Infrastructure-as-code templates for AWS and Azure that build a test environment following that hierarchy
- Discovery: add KMIP and HSM configuration checks

### Q3 2027: Migration planner (v0.3)

- Compare the inventory with configurable date profiles:
  - NIST IR 8547: deprecated after 2030, disallowed after 2035
  - EO 14412 / OMB M-26-15 for high-value and high-impact systems: key establishment by December 31, 2030; digital signatures by December 31, 2031
  - Room for NIST's announced faster timeline and for organization-specific dates
- Order the work by data lifetime, exposure and dependency between keys
- Output as a readable report and as machine-readable data

### Q4 2027: Verification suite and v1.0

- Checks that only approved algorithms are in use, and that every key traces back to an HSM root
- End-to-end test: discover → plan → migrate a test environment → verify
- Documentation review, external review where possible
- **v1.0 release (target: December 2027)**

### Not in Phase 1

- Google Cloud and other providers
- Rotating or migrating production keys automatically; Phase 1 tools read and report, and the templates build test environments
- Certificate authority operation
- Any claim of FIPS 140-3 validation; the project relies on validated modules, it is not one

## Phase 2: Adoption and revision (January 2028 onward)

- Pilot use with financial institutions and critical infrastructure operators, under each organization's own rules
- Revise modules from that experience and from updated federal guidance
- Add providers and HSM integrations based on demand and contributions
- Publish lessons learned in plain terms, with no customer data

## How to influence the roadmap

Open an issue or a discussion. Requests backed by a concrete use case are the most helpful.
