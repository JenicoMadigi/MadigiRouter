# Participate in development

<!-- markdownlint-configure-file { "MD013": { "tables": false } } -->

Thank you for participating in MAR (Madigi Router - AstrLink). Please attach the operating system, application version, and reproduction steps when providing problem feedback; please desensitize logs and request examples first.

## Environmental requirements

- Go 1.27.5 or newer.
- Bun 1.3.14 or newer.
- Rust stable, at least 1.88, for building two model workers.
- `make`; Ruby is also required to run contract verification.

The first build requires an Internet connection to download language dependencies, ONNX
Runtime and platform runtime libraries. Model weights are not downloaded with the build, they are only installed after the user selects them in the app.

## Run from source

```sh
git clone https://github.com/JenicoMadigi/MadigiRouter.git
cd MadigiRouter
make dev
```

This command installs the front-end dependencies, builds the gateway and workers, and then starts an isolated development instance. It has its own data and configuration directory, the default port is 18318, and can be used with the official version or
`make start`
run simultaneously. Client configuration and Agent tools are still written in the current user's home directory and are shared with other instances.

After writing the client configuration in the development instance, the client will change the connection to the development instance; when the configuration is originally connected to another gateway instance, it will be confirmed first. When the two instances are started, they only update the configuration written by themselves and will not change each other back. `astrlink`
The command line connects to the last instance started.

To run MAR with the original data and ports, execute
`make start`. It only builds the front end once and does not monitor files. It will only take effect after changing the code and re-executing it.

When Windows does not have `make`, you can execute the following after installing the above tools:

```sh
cd apps/desktop
bun install --frozen-lockfile
bun run desktop:dev
```

`bun run desktop:start` corresponds to `make start`.

Running under `apps/desktop` when debugging the front end only
`bun run dev`. Pure browser preview does not have a native desktop interface and requires simulated data; for full functionality, please go through
Used by `desktop:dev`.

On macOS, `make dev` runs the
`AstrLink Dev.app`, the system identity is
`com.astrlink.desktop.dev`, notification permissions are separated from the official version; `make start` builds and runs
`apps/desktop/build/<platform>/AstrLink.app`. The development version is rebuilt and restarted after changes to the Go code, and front-end changes are reloaded by the development server.

## Check for changes

Run changes-related checks in the repository root directory:

```sh
make desktop-install
make core-check convo-check contracts-check
make desktop-check
make core-race convo-race contracts-race
```

`make check`
It also builds the sidecar and performs checks on both model workers and the desktop Go host (`make desktop-go-check`), which requires a full native build environment.

Test using mock upstream and small synthetic models, no real API required
Key. Do not include access tokens, model weights, application databases, or generated installation packages in your submission.

## Build installation package

Execute on the target operating system:

```sh
cd apps/desktop
bun install --frozen-lockfile
bun run desktop:build
```

The build product is located at `apps/desktop/build/<system>-<architecture>/`, e.g.
`build/darwin-arm64/`. Application signing, notarization, and official release require additional configuration.

## Publishing and GitHub Automation

The version release of MAR is subject to [docs/RELEASE.md](docs/RELEASE.md). After each iteration is completed, execute a command in the root directory of the warehouse to automatically complete version upgrade, CHANGELOG update, document synchronization, submission, labeling, push source code to GitHub and create GitHub Release:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "Summary of changes in this iteration"
```

- Automatic document synchronization: `node scripts/sync-docs.mjs` (`--check` is used for verification), automatically updating the version, source code statistics and release information of `README.md` and `docs/PRODUCT_SPEC.md`.
- The only source of version number: `apps/desktop/package.json`; change record: `docs/CHANGELOG.md`.
- Credentials are only provided via Git Credential Manager or the process environment variable `GH_TOKEN`, and are not written to the repository; see [SECURITY.md](SECURITY.md) for details.
- The three-platform packaging workflow (macOS / Linux / Windows package) retained by the upstream can still be run manually on the Actions page; the upstream Release automatic packaging process is limited to the upstream warehouse and does not apply to this warehouse. The official release of MAR uniformly uses the above release script.

## Code directory

| Table of Contents | Contents |
|------------------------|------------------------|
| `apps/desktop` | React interface and Go desktop host |
| `apps/privacy-worker` | Local privacy model inference |
| `apps/classifier-worker` | Local routing classification model inference |
| `core` | Go Gateway and Diagnostic MCP Program |
| `convo` | Session and user turn identification library |
| `contracts` | Management interface and protocol capability definition |
| `docs` | Product documentation (PRD, specifications, architecture, release process) and user guide |
| `scripts` | Document synchronization and GitHub release automation |
| `docs/guides` | User Guide |

Desktop interface priority reuse `apps/desktop/src/components`
components in . When modifying the persistent configuration or interface, check the contract, compatibility and related tests simultaneously. Commit instructions should describe user-observable changes and how to verify them.