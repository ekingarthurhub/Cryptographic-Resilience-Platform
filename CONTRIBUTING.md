# Contributing

Thank you for your interest. The project is at an early stage, and design feedback is as useful as code.

## Ground rules

1. **Say only what is true.** A feature is marked **planned** until it has tests and has shipped in a release. Do not describe unfinished work as working, in code comments, docs or pull requests.
2. **No confidential material.** Do not contribute anything you are not free to share publicly. That includes vendor-internal documentation, material under non-disclosure agreements, unpublished manuscripts under review, and employer-confidential code.
3. **No customer or production data.** No real keys, credentials, CBOMs, logs, hostnames or account identifiers, in code, tests, issues or screenshots. Use synthetic data.
4. **Stay vendor-neutral.** Use PKCS#11 and KMIP for HSMs, and the cloud providers' public key-management APIs. Vendor-specific behavior may be handled in clearly separated adapters, based only on public documentation.
5. **Plain language.** Write for a busy security engineer. Prefer short sentences and avoid marketing terms.

## How to contribute

- **Questions and ideas:** GitHub Discussions.
- **Bugs and feature requests:** GitHub Issues. Check for existing ones first.
- **Security problems:** do not use public issues. See [SECURITY.md](SECURITY.md).
- **Code and docs:** fork, branch, and open a pull request. Link it to an issue where one exists.

## Pull request checklist

- [ ] Tests added or updated, and passing in CI
- [ ] Tests use software test tokens (SoftHSMv2, Kryoptic), mocks or test accounts only
- [ ] Documentation updated, with status labels kept accurate
- [ ] No secrets, real identifiers or confidential material
- [ ] Each commit signed off (see below)

## Developer Certificate of Origin

The project uses the [Developer Certificate of Origin](https://developercertificate.org/) (DCO) rather than a contributor license agreement. Add a sign-off line to each commit:

```
git commit -s -m "Describe the change"
```

This adds `Signed-off-by: Your Name <you@example.com>`, which confirms you have the right to submit the work under the Apache License 2.0.

The sign-off must be a single line, with the email address inside `< >`.

**Note on early commits.** The first four commits on `main` (up to and including 2568d1c) were made or approved by the maintainer, Ernest King Arthur, before the sign-off format was settled. Some have no sign-off line and others do not use the standard format. This note confirms that all four are covered by the DCO.

## Standards the code follows

- Algorithms: NIST FIPS 203, 204 and 205; transition dates from NIST IR 8547 and EO 14412, kept in configuration
- CBOM format: CycloneDX, adjusted to CISA's minimum elements once published
- Language: Go (see [decision record 0001](docs/decisions/0001-implementation-language.md))
- HSM access: PKCS#11 and KMIP only

## Releases and archiving

Releases are tagged with semantic versions (`vMAJOR.MINOR.PATCH`). Each GitHub release is archived on Zenodo, which gives it a DOI. Citation metadata is kept in `CITATION.cff` and `.zenodo.json`. Update both when authors or the description change.

## Code of conduct

Everyone taking part is expected to follow the [Code of Conduct](CODE_OF_CONDUCT.md). How decisions are made is described in [GOVERNANCE.md](GOVERNANCE.md).
