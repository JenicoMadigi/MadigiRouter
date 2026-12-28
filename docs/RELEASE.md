# Release process (Release & GitHub Publishing)

This document stipulates MAR's version number rules, document synchronization, and fully automatic GitHub release and rollback methods. **After each iteration is completed, the release process of this document must be executed to ensure that the source code and documentation are uploaded to GitHub simultaneously, automatically, and standardizedly. **

---

## 1. Single source of truth

| Content | Single Source | Synchronization Method |
| --- | --- | --- |
| Product version number | `apps/desktop/package.json` → `version` | `publish-github.ps1` only replaces this field (`-Bump` / `-Version`) |
| Version release date and change instructions | `docs/CHANGELOG.md` | `publish-github.ps1 -Notes/-NotesFile` Automatically write `## [x.y.z] - YYYY-MM-DD` at the top |
| Kernel baseline | `KERNEL` constant in `scripts/sync-docs.mjs` | This constant, `docs/CHANGELOG.md`, `LICENSING.md` will be updated synchronously when upgrading the AstrLink kernel |
| README / Specification version block and source code statistics | Real-time scanning of source code tree | `node scripts/sync-docs.mjs` automatic rewriting `<!-- AUTO:*:START --> … <!-- AUTO:*:END -->` |
| Official installation package and SHA-256 | Official download directory / GitHub Release assets | `docs/CHANGELOG.md`’s “Release Products” table + `-Assets` upload |
| Git tags | `v<version>` (with annotation tags) | `publish-github.ps1` created and pushed |

Automation updates automatic blocks in the following files:

- `README.md`: version badge and overview (`AUTO:OVERVIEW`), source code statistics (`AUTO:STATS`), current release information (`AUTO:RELEASE`)
- - `docs/PRODUCT_SPEC.md`: version overview (`AUTO:OVERVIEW`) and source code statistics (`AUTO:STATS`)

> Please do not manually edit the content between `AUTO:*` marks; to modify the statistical caliber, please change `scripts/sync-docs.mjs`.

---

## 2. Version number rules (semantic version)

`MAJOR.MINOR.PATCH` (pre-release can be added with suffixes such as `-beta.1`):

| Change type | Version bit | Example |
| --- | --- | --- |
| Destructive changes, major kernel version upgrades, incompatible data/contract migration | `MAJOR` | 1.0.2 → 2.0.0 |
| New backward-compatible features (new policy capabilities, new protocols, new interface modules) | `MINOR` | 1.0.2 → 1.1.0 |
| Backward-compatible fixes, documentation, build and release automation | `PATCH` | 1.0.2 → 1.0.3 |

The same version number cannot be published repeatedly; the tag `v<version>` cannot be moved once it is pushed to GitHub. Use the new version number when resending is required.

---

## 3. One-time preparation: GitHub credentials

The publisher only pushes via `git push` (HTTPS) and uses the GitHub REST API to create Releases. Credentials are never written to the repository and are only stored in the native Windows Credential Manager (managed by Git Credential Manager, target `git:https://github.com`), or by the caller temporarily setting the environment variable `GH_TOKEN` / `GITHUB_TOKEN` in the current process.

**Recommended minimum permissions:**

| Credential Type | Permissions |
| --- | --- |
| Fine-grained personal access token (only select `JenicoMadigi/MadigiRouter`) | `Contents: Read and write`; `Workflows: Read and write` is required to modify `.github/workflows`; `Metadata: Read` (required) |
| GitHub CLI OAuth Device Authorization Token (`gho_…`) | `repo`, `workflow` Scope |

**Save to Git Credential Manager (interactive once):**

```powershell
$cred = "protocol=https`nhost=github.com`nusername=<github-username>`npassword=<token>`n"
# Execute in a trusted local terminal; do not write the real token into scripts, warehouses or chat records
$cred | git credential approve
```

Or only available temporarily in the current terminal session:

```powershell
$env:GH_TOKEN = '<token>' # Only visible to this process, no disk placement
```

Verify that the credentials are available:

```powershell
git ls-remote https://github.com/JenicoMadigi/MadigiRouter.git
```

Rotate credentials before they expire; immediately revoke and resave in GitHub settings if compromised.

---

## 4. Standard release process for each iteration (one command)

### 4.1 After the iterative development is completed

1. Complete code modifications and local verification (at least run checks related to the changes; it is recommended to run `make check` before publishing).
2. Confirm that `origin` in `git remote -v` points to `https://github.com/JenicoMadigi/MadigiRouter.git`, and the current branch is `main`.
3. Execute in the root directory of the warehouse (Windows comes with PowerShell 5.1, no need to install additional tools):

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "Summary of changes in this iteration"
```

Multi-line description, Markdown or installation package attachment:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 `
  -Bump minor `
  -NotesFile .\docs\release-notes.md `
  -Assets C:\path\mar-setup-1.1.0-amd64.exe
```

### 4.2 Work automatically completed by the script

| Steps | Actions |
| --- | --- |
| 1/6 Version and Log | Update `apps/desktop/package.json` according to `-Bump`/`-Version`; write `## [new version] - date` and change description at the top of `docs/CHANGELOG.md`, and update the comparison/release link |
| 2/6 Document Synchronization | Run `node scripts/sync-docs.mjs` to rewrite the automatic blocks of README.md and docs/PRODUCT_SPEC.md, and then verify with `--check` |
| 3/6 Quality Check | Document synchronization verification is included by default; execute `make check` when attaching `-RunTests`, and abort publishing if it fails |
| 4/6 Submissions and tags | `git add -A` → `git commit -m "release: v<version> — <summary>"` → Create annotation tag `v<version>` (if it already exists and points to the same submission, it will be reused, if it points to other submissions, an error will be reported and aborted) |
| 5/6 push | `git push origin HEAD:refs/heads/main` and `git push origin refs/tags/v<version>` |
| 6/6 GitHub Release | Use the REST API to create a Release (title `MAR v<version>`, the text is taken from the CHANGELOG version entry); the file specified by `-Assets` is uploaded as a Release asset; if it already exists, reuse and skip the asset with the same name |

### 4.3 Common parameters

| Parameters | Description |
| --- | --- |
| `-Bump patch\|minor\|major` | Automatically increment version number (default `none`: keep the current version, only synchronize documents and publish the current version) |
| `-Version x.y.z` | Explicitly specify the version number (mutually exclusive with `-Bump`) |
| `-Notes "..."` / `-NotesFile path` | Change summary; required when the version is upgraded and CHANGELOG does not yet have an entry for this version |
| `-Assets path1,path2` | Local files attached to GitHub Release (such as installation packages) |
| `-DryRun` | Preview: Only check version, document synchronization status and output plan, do not modify files or push |
| `-RunTests` | Execute before publishing `make check` |
| `-SkipPush` | Only local upgrade, synchronization, submission, labeling, no push; can be run again with saved credentials `-SkipPush` only builds Release |
| `-SkipRelease` | Push the source code and tags, but do not create a Release |
| `-Remote origin` | Specify git remote (default `origin`) |
| `-Repository owner/repo` | Specify GitHub repository (default `JenicoMadigi/MadigiRouter`) |

### 4.4 Exit code

| Exit code | Meaning |
| ---: | --- |
| `0` | Published successfully (or `-DryRun` previewed successfully) |
| `1` | Verification/submit/push/Release creation failed (check the red error message; the source code and tags may have been partially pushed, please handle it according to §6) |
| `2` | The source code and tags have been pushed successfully, but the GitHub API credentials were not found and the Release was not created; save the credentials and run `-SkipPush` to build |

---

## 5. Pre-launch checklist

The publishing script has automatically completed document synchronization, CHANGELOG verification and tag management. The following are items that still require manual confirmation outside of the script:- [ ] The repository does not contain access tokens, keys, real model weights, application databases, generated installation packages, or native logs (check `git status --short`).
- [ ] If AstrLink kernel is upgraded: Update `KERNEL` constants for `scripts/sync-docs.mjs`, upstream versions/commits in `docs/CHANGELOG.md`, `LICENSING.md` and `NOTICE`.
- [ ] If `.github/workflows/` is modified: Make sure your GitHub credentials have `workflow` write permissions.
- [ ] If `-Assets` is provided: Confirm that the installation package SHA-256 has been written into the "Release Products" table of `docs/CHANGELOG.md`, and the Release assets are uploaded successfully.
- [ ] Confirm on the GitHub repository homepage after release: version badge, README automatic block, latest Release, and tag `v<version>` have all been updated.
- [ ] If this iteration also updates the official website download: synchronize the official website version number and the installation package SHA-256 to ensure that it is consistent with the GitHub Release assets.

### 5.1 Only synchronize documents (do not publish new versions)

```powershell
node scripts/sync-docs.mjs # Regenerate automatic blocks
node scripts/sync-docs.mjs --check # Verify whether it is the latest (CI/local access control)
```

### 5.2 Preview

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "Example" -DryRun
```

---

## 6. Failure handling and rollback

| Scene | Processing |
| --- | --- |
| Push to main failed (authentication/network) | Local commits and tags exist, workspace is clean. Rerun the same command after fixing the credentials (or `-SkipPush:$false` with the same version); the script will skip the submitted content and push |
| Failed to push the label | Rerun the script; if the label already exists and points to the current HEAD, it will be reused and the push will be retried |
| Release creation failed (API/Permissions) | The source code and tags have been pushed successfully; run `powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -SkipPush` to build the Release after repairing the credentials/permissions. If the wrong content has been pushed by mistake in this version, please use the new version number and do not move the pushed label |
| Asset upload failed | Release has been created but assets are missing; rerun `-SkipPush` after repairing the network (assets with the same name already exist will be skipped, missing ones will be uploaded) |
| CHANGELOG already contains the target version but the content needs to be corrected | After manually editing the corresponding entry of `docs/CHANGELOG.md`, run `node scripts/sync-docs.mjs` and submit; the Release body will not automatically overwrite the existing Release. You can edit or re-run the script on the GitHub page (the script only reuses the existing Release and does not overwrite the body) |
| Need to undo a release | Do not delete or move the pushed tag; mark the Release as pre-release or retract it on GitHub, then fix and republish in the new version number |
| Document `--check` failed | Run `node scripts/sync-docs.mjs` to check the differences after generation and submit; manual modification of the content in the `AUTO:*` block is prohibited |

---

## 7. Local Git history and first release instructions

The first release of this warehouse uses a clean history: using the initial commit of the GitHub warehouse (README / LICENSE / .gitignore) as the parent submission, pushing the complete source code and document snapshot of MAR 1.0.2 without carrying any local intermediate logs or internal script history. After that, `publish-github.ps1` generates linear release submissions and tags for each iteration.

## 8. Related documents

| File | Function |
| --- | --- |
| `scripts/publish-github.ps1` | One-click publishing: upgrade version, write CHANGELOG, synchronize documents, submit, label, push, Release + asset upload |
| `scripts/sync-docs.mjs` | Automatically synchronize README/specification version, statistics and release information |
| `docs/CHANGELOG.md` | Version history and release artifacts (SHA-256) |
| `docs/PRD.md` · `docs/PRODUCT_SPEC.md` · `docs/ARCHITECTURE.md` | Product and engineering documents, released together with source code |
| `SECURITY.md` | Credential Management and Vulnerability Disclosure Specification |

<p align="center"><sub>© 2026 Madigi · MAR Release Process · Version 1.1</sub></p>