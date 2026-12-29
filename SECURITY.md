# Security Policy

## Supported versions

| Version | Whether to receive security updates |
| --- | --- |
| 1.0.x (currently 1.0.2) | Yes |
| < 1.0 | No |

## Report a security vulnerability

We take safety issues seriously and appreciate responsible disclosure.

**Do not disclose vulnerability details or real sensitive data in public issues, discussion forums, or Pull Requests. **

Please contact the maintainer privately via the GitHub repository **Security → Report a vulnerability**.

Please try to include in your report:

- Affected MAR versions, kernel versions and operating systems;
- Vulnerability type and impact scope (for example: desensitization bypass, placeholder reversibility flaw, token/credential leak, upstream identity header leak, local port unauthorized access, etc.);
- Minimal reproduction steps or proof of concept (please use synthetic data, do not include real keys and personal information);
- If possible, include suggestions for fixes.

We will evaluate and feedback the processing progress as soon as possible after confirming receipt; after the fix is ​​released, we will thank you in the update log if you wish.

## Security Boundary (Scope)

Within the safety scope of this warehouse:

- `core/` gateway’s authentication, access token and control token isolation, routing, privacy policy enforcement, protocol conversion and outbound requests;
- Privacy detection and desensitization links: rule/model detection, policy decision-making, placeholder derivation (HMAC/HKDF), stand-in ledger, response streaming restoration;
- Upstream Request Identity: MAR/AstrLink branded identity headers, parameters or metadata must not be injected into any upstream;
- Desktop host: local IPC, credential storage, update mechanism, installer silent parameters and installation directory permissions;
- Supply chain security (tokens, keys, dependencies) for scripts and GitHub Actions workflows in this repository.

Not within the security scope of this warehouse (please contact the corresponding upstream or manufacturer directly):

- The security and availability of the upstream model service itself;
- Vulnerabilities in third-party AI clients;
- Model files of unknown origin imported by users themselves;
- The user's system has been invaded or the machine has been controlled by malware.

## Security and Privacy Controls in Design

- **Only local loopback monitoring**: The inference entrance is bound to `127.0.0.1:8317` by default and is not open to the LAN or public network.
- **Token Isolation**: The access token is used for inference entry and can be allocated and revoked independently by Agent; the control token is used for the local control plane and is passed to the core via stdin and does not appear in the command line parameters or logs.
- **Zero Silent Failure**: When the local privacy model fails to load or infer, the request is rejected and recorded, and the detection is never skipped to continue outgoing.
- **Non-enumerable reversible desensitization**: The placeholder uses HMAC stable derivation and the key is derived via HKDF from the device audit data key; no enumerable naked hashes are used.
- **Credential Protection**: Upstream credentials are saved in local protected storage or system credential storage; the interface does not echo the complete key; the log does not record tokens and sensitive original texts.
- **Text capture is turned off by default**: The request text is not saved by default. After it is turned on, it can be cleaned separately as needed.
- **Upstream Identity Neutral**: Preserves each client's existing identity policy and does not inject gateway brand headers, parameters, request IDs or system prompts into any upstream.
- **Licensing and Supply Chain**: Preserve third-party licenses and notices before publishing; the repository does not submit tokens, keys, model weights, application databases, or generated installation packages.

## Credentials and Release Automation Security Specifications

- GitHub push credentials are only saved locally in the **Windows Credential Manager** (managed by Git Credential Manager, target `git:https://github.com`) or temporarily provided by the caller via environment variables `GH_TOKEN` / `GITHUB_TOKEN`; writing to any files, scripts, logs, or chat logs in the repository is prohibited.
- It is recommended to use least privilege credentials: only `Contents: Read and write`, `Workflows: Read and write` (if modifying the workflow), `Metadata: Read` of warehouse `JenicoMadigi/MadigiRouter`; Fine-grained PAT or OAuth device authorization tokens are acceptable.
- Please rotate the token before it expires; if you find it is leaked, immediately revoke and re-authorize it in GitHub settings, and then run the release script verification.
- The publishing script blocks token output by default; the error message only displays the status of authentication failure and does not echo the token.

## Dependencies and third-party licenses

- Own source code: Apache License 2.0 (`LICENSE`).
- Core-linked RelayKit: GNU AGPL v3.0 (`LICENSES/AGPL-3.0.txt`); distribution of combined programs containing RelayKit is subject to [LICENSING.md] (LICENSING.md).
- For other third-party component licenses, see `LICENSES/` and the header statement of each source code file.

## Versions and Updates

Security fixes are rolled into the latest 1.0.x version and are noted in [docs/CHANGELOG.md](docs/CHANGELOG.md). It is strongly recommended that users only obtain the installation package from this repository's [GitHub Releases](https://github.com/JenicoMadigi/MadigiRouter/releases), and check SHA-256.