# Security Policy

## Supported versions

No version has been released yet. Once releases begin, security fixes will go to the latest release. Supported versions will be listed here.

| Version | Supported |
|---|---|
| None released yet | — |

## Reporting a vulnerability

Please **do not** open a public issue for a security problem.

Report it privately through GitHub's **"Report a vulnerability"** button under this repository's Security tab. If you cannot use that, email **security@techintellusa.com**.

Please include:

- What the problem is and where it is (file, module, version or commit)
- Steps to reproduce, using test keys and test environments only
- What an attacker could do with it, as far as you know

## What to expect

This is a small, volunteer-maintained project. The aim is to:

- acknowledge reports within 5 business days,
- give an initial assessment within 15 business days, and
- agree a disclosure date with the reporter, normally within 90 days.

Reporters will be credited in the release notes unless they prefer not to be.

## Scope

In scope:

- Code, templates and configuration in this repository
- Any way the tools could leak key material, credentials or CBOM contents
- Any way the verification suite could report a key as compliant when it is not

Out of scope:

- Vulnerabilities in HSMs, cloud services or third-party libraries. Report those to the vendor. We still want to know if one affects this project.
- Weaknesses in the NIST algorithms themselves. Report those to NIST.

## Rules for testing

- Test only against systems and HSMs you own or are authorized to test.
- Never send real key material, credentials, customer data or production CBOMs to the maintainers.
- Use a software test token (SoftHSMv2 or Kryoptic) or a test HSM partition where possible.
