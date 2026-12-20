# Architecture

> **Status: draft design.** Nothing described here is implemented yet. This document will change as the work proceeds and as federal guidance is updated.

## 1. Goals

1. **Every key traces to an HSM.** Any key used in the cloud environment can be linked, through a recorded chain, to a root key generated and kept in a hardware security module.
2. **Algorithms can be swapped at the root.** Moving from one algorithm to another (for example from RSA or ECDSA to ML-DSA) is a planned, repeatable operation that starts at the HSM root. It should not need a redesign of the layers below.
3. **Vendor neutrality.** HSMs are reached only through PKCS#11 and KMIP. Cloud services are reached only through their published key-management APIs.
4. **Evidence, not assertions.** Every module produces output that a reviewer can check independently.

## 2. Non-goals

- Implementing cryptographic algorithms. The project uses algorithms provided by HSMs, cloud services and established libraries.
- Replacing an HSM vendor's management tools.
- Making changes to production systems in Phase 1.

## 3. Key hierarchy

```
Tier 0  HSM root of trust (on premises or dedicated cloud HSM)
        ├─ Root signing key          ML-DSA (FIPS 204); SLH-DSA (FIPS 205) as a conservative option
        └─ Root key-encryption key   ML-KEM (FIPS 203) for key transport; AES-256 for wrapping
              │
Tier 1  Cloud key-management layer (AWS KMS, Azure Key Vault / Managed HSM)
        └─ Customer-managed keys, imported from or held by Tier 0
           (bring-your-own-key, or external key stores where available)
              │
Tier 2  Service and workload keys
        └─ Data-encryption keys, TLS keys, code-signing keys, database keys
           wrapped or signed by Tier 1
```

Notes:

- **Symmetric keys.** AES-256 is treated as suitable for the post-quantum period. The quantum risk lies in public-key algorithms used for key establishment and signatures.
- **Hybrid modes.** Where a protocol or a regulator needs them, hybrid key establishment (NIST SP 800-56C) and dual or composite signatures may be used. NIST IR 8547 describes hybrids as generally temporary, so the design treats them as a transition step.
- **Cloud support varies.** Post-quantum support in cloud key-management services and in HSM firmware is still arriving. Discovery will report what each service and device actually supports, rather than assuming it.
- **Specification versions.** Post-quantum support in PKCS#11 and KMIP depends on the specification version and the vendor's implementation. The project will detect what a device exposes and record it in the CBOM.

### Lineage record

Each key carries metadata that names its parent key, the algorithm, the creation source (which HSM or service), and the policy that allowed it. The verification suite walks these records from any key up to Tier 0. A break in the chain is reported as a finding.

### Algorithm policy

Allowed algorithms are defined in a single policy file, versioned with the deployment. Changing the root algorithm means:

1. Update the policy to allow the new algorithm alongside the old one.
2. Generate new Tier 0 keys in the HSM.
3. Re-wrap or re-issue Tier 1 keys under the new root.
4. Rotate Tier 2 keys on their normal schedule, or sooner by priority from the migration planner.
5. Remove the old algorithm from the policy once verification shows nothing depends on it.

## 4. Modules

### 4.1 Discovery (planned)

- **Inputs:** read-only credentials for AWS KMS, Azure Key Vault / Managed HSM; PKCS#11 and KMIP access to HSMs.
- **Output:** a cryptographic bill of materials (CBOM) in CycloneDX format, plus the lineage records above.
- **CBOM fields:** will follow CISA's minimum elements once published (directed by EO 14412, Sec. 5(d)). Until then, CycloneDX's cryptographic asset fields are used.
- **Safety:** read-only. Discovery never exports key material; it records metadata only.

### 4.2 Reference architecture and templates (planned)

- This document, plus infrastructure-as-code templates (Terraform first; others considered) for AWS and Azure.
- The templates build test environments that follow the key hierarchy, so it can be checked by the verification suite.

### 4.3 Migration planner (planned)

- **Inputs:** the CBOM and a date profile.
- **Date profiles** (configuration, not code):
  - NIST IR 8547: quantum-vulnerable signatures and key establishment deprecated after 2030 and disallowed after 2035.
  - EO 14412 / OMB M-26-15 for high-value assets and high-impact systems: key establishment by December 31, 2030; signatures by December 31, 2031.
  - Organization-defined profiles. NIST announced in December 2026 that a faster timeline is coming, so profiles must be easy to update.
- **Ordering factors:** how long protected data must stay confidential ("harvest now, decrypt later" exposure), external exposure, dependencies between keys, and hardware refresh cycles.
- **Output:** a prioritized work list, in readable and machine-readable form.

### 4.4 Verification suite (planned)

- Checks that each key uses an algorithm allowed by the current policy.
- Checks that each key's lineage reaches a Tier 0 HSM root.
- Produces a report suitable as supporting evidence for internal review or audit. It is not a certification.

## 5. Trust boundaries and handling of sensitive data

- The tools run inside the user's environment. They do not send data to the project or any third party.
- Credentials are supplied by the user at run time and are never written to output files.
- CBOMs and reports can still be sensitive, because they describe an organization's security posture. Users should protect them accordingly.

## 6. Federal references

| Document | Date | How the project uses it |
|---|---|---|
| NIST FIPS 203 (ML-KEM), FIPS 204 (ML-DSA), FIPS 205 (SLH-DSA) | August 13, 2024 | Target algorithms in the algorithm policy |
| Executive Order 14412, *Securing the Nation Against Advanced Cryptographic Attacks* | June 22, 2026 | Deadlines for high-value and high-impact systems; CISA's CBOM minimum elements (Sec. 5(d)); support for critical infrastructure planning (Sec. 5(a)) |
| NIST IR 8547 (final), *Transition to Post-Quantum Cryptography Standards* | October 27, 2026 | Default deprecation and disallowance dates; guidance on hybrids and HSM upgrades |
| NSA, *Immediate Actions to Push Toward Post-Quantum* | December 2, 2026 | Prioritizing inventory and early action; directly addressed to National Security Systems |

The federal documents above apply directly to federal agencies, contractors and National Security Systems. How they apply to a given financial institution or operator is a matter for that organization and its regulators.
