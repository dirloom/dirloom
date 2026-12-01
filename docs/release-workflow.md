# Release workflow

Dirloom follows the Ginov **release branch** model documented in the
[Release workflow & Git-Ops hub](https://knowledge.floxio.ai/doc/guide-release-workflow-git-ops-hub-6ERj1DbE2s).

Release notes policy lives in
[CHANGELOG policy](release/changelog-policy.md) and
[Release notes template](release/release-notes-template.md).
`CHANGELOG.md` is the unique source of truth. GoReleaser does not generate a
changelog from Git history (`changelog.disable: true`).

> When preparing a release, the agent never writes an independent GitHub
> Release description. It updates `CHANGELOG.md` according to
> `docs/release/changelog-policy.md`. The workflow then extracts the section
> that matches the tag. Any divergence between `CHANGELOG.md` and the GitHub
> Release is a release defect.

## Pre-1.0 versioning policy

While Dirloom remains in 0.x:

- `0.Y.0` marks a product milestone or capability boundary.
- `0.Y.Z` is a backward-compatible maintenance release within that milestone.

Patch releases may include bug fixes, UX refinements, CLI ergonomics,
documentation/discoverability improvements, and small additive capabilities
that do not redefine the milestone.

Examples:

- `v0.3.0` — PRESENTATION
- `v0.3.1` — PRESENTATION refinement / Contextual Help & CLI Guidance
- `v0.3.2` — PRESENTATION refinement / Icon Capability Contract & Portable ASCII Icons
- `v0.3.3` — PRESENTATION refinement / Nerd Catalog Fidelity, Provenance & Classification Refinement
- `v0.4.0-a1` — CHANGE alpha / Artifact Identity & Fingerprint
- `v0.4.0-rc1` — CHANGE release candidate / no new feature: consistency, hardening, documentation and the contract freeze
- `v0.4.0` — CHANGE / Structural Version Control: Fingerprint, Snapshot, Verify, Diff, moves, Git sources, History, experimental Watch

`v0.4.0` stays reserved for the CHANGE milestone. Contextual help and the icon
capability contract belong to the PRESENTATION refinement line and must not be
requalified as v0.4.

## Release branch integration

This rule is normative.

> Every change that belongs to `vX.Y.Z` is integrated by pull request into
> `release/vX.Y.Z`. Only `release/vX.Y.Z`, once complete, frozen, and
> validated, opens the final pull request to `main`. The annotated tag
> `vX.Y.Z` is created on `main` after that merge.

```text
main
  │
  └── create release/vX.Y.Z
          │
          └── create feat/… from release/vX.Y.Z
                    │
                    └── PR → release/vX.Y.Z
                              │
                              └── … other vX.Y.Z work
                                      │
                                      ▼
                               freeze and validate
                                      │
                                      └── PR finale → main
                                                   │
                                                   ▼
                                                tag vX.Y.Z
```

Do not open versioned feature or fix pull requests against `main`. Do not
develop on `main` or on a previous `release/v*` branch for the current
version. Do not tag from a feature branch.

Open `release/vX.Y.Z` from the intended `main` SHA **before** the first
feature branch of that version:

```bash
git fetch --prune origin
git switch main
git pull --ff-only origin main
git switch -c release/vX.Y.Z
git push -u origin release/vX.Y.Z
```

Then create work from that release branch:

```bash
git fetch --prune origin
git switch release/vX.Y.Z
git pull --ff-only origin release/vX.Y.Z
git switch -c feat/vX.Y.Z-<topic>
# … commit, push, open PR → release/vX.Y.Z
```

If a feature branch was started from `main` by mistake, repair it without
retargeting to `main`. Create `release/vX.Y.Z` from the **same** base SHA as
the feature, then retarget the pull request to `release/vX.Y.Z`. Rebase onto
the release branch only when that branch already contains commits the feature
does not have.

## Publishable increments

Each GitHub-publishable version is its own release-branch unit, including
alphas and release candidates:

```text
v0.4.0-a1  →  release/v0.4.0-a1
v0.4.0-a2  →  release/v0.4.0-a2
v0.4.0-a3  →  release/v0.4.0-a3
v0.4.0-rc1 →  release/v0.4.0-rc1
v0.4.0     →  release/v0.4.0
```

Do not land several publishable increments on one shared `release/v0.4.0`
branch. After freeze and validation, that increment's branch opens the final
pull request to `main`. The annotated tag is created on the real merge
commit in `main`.

## GitHub Pre-releases and package managers

GoReleaser leaves every tag as a **draft** and sets `prerelease: auto`. A
SemVer prerelease identifier (`-a1`, `-rc1`, …) becomes a GitHub
Pre-release; a stable tag such as `v0.4.0` does not.

```text
v0.4.0-a1 published
  → GitHub Pre-release
  → 13 artifacts / SBOM / attestations
  → Scoop / Homebrew / Winget stable channels unchanged

v0.4.0 published
  → GitHub Release
  → Scoop / Homebrew / Winget update PRs
```

The `Update package managers` jobs run on `release: published` only when
`github.event.release.prerelease` is false, or on `workflow_dispatch`. They
carry stable releases only: a first job refuses a tag that is not a SemVer
version without a prerelease identifier, on `workflow_dispatch` and on a
published release that GitHub does not flag as a prerelease. A manual run can
distribute a stable release again, never a prerelease (CTO, 2026-11-30).

## Current release state

`v0.4.0-a8` is the latest published GitHub Pre-release and is closed. The
latest stable release is `v0.3.3`. Scoop, Homebrew and Winget remain on
`v0.3.3`. The first v0.4 release candidate, `v0.4.0-rc1`, is in preparation
on `release/v0.4.0-rc1`: its work lands there by pull request, and its
contracts are candidates for the v0.4 freeze, not yet frozen. The freeze,
the merge into `main`, the tag and the publication each need their own
explicit GO. `CHANGELOG.md` remains the unique source of truth for release
notes. Do not open versioned feature pull requests against `main`.

The [v0.4.0-rc1 release record](release/v0.4.0-rc1-release-record.md) follows
the release candidate gate by gate, with its
[acceptance packs](release/v0.4.0-rc1-acceptance.md) and its
[soak protocol](release/v0.4.0-rc1-soak.md).

| Field | Value |
| --- | --- |
| Latest published GitHub Pre-release | `v0.4.0-a8` |
| Latest stable release | `v0.3.3` |
| Active release branch | `release/v0.4.0-rc1` |
| Integration branch | `main` |
| Profile | prerelease / CLI package |
| v0.4 release candidate | IN PREPARATION, not frozen |

```text
v0.4.0-a8 published / closed
latest stable v0.3.3
active release branch: release/v0.4.0-rc1
v0.4.0-rc1 IN PREPARATION, not frozen
```

## v0.4.0-a8 release record

v0.4.0-a8 is published and closed. The checklist below is the completed
ceremony, kept for audit. It is not the current active release state.
Do not create `chore/v0.4.0-a8-freeze`. The scope freeze lived on
`release/v0.4.0-a8`.

```text
feature → release                DONE
release CI                       PASS
freeze                           DONE
freeze CI                        PASS
release → main                   DONE
main CI                          PASS
tag v0.4.0-a8                    DONE
draft prerelease                 DONE
draft audit                      PASS
publication                      DONE (after the explicit human GO)
package managers                 SKIPPED
branches                         DELETED
A8                               CLOSED
```

Recorded identifiers:

- Feature branch `feat/v0.4.0-a8-watch` at `36075c4117c2050d9f7babd74730374157db0c95`, merged by pull request #66 into `release/v0.4.0-a8` at `50d4c32437122c5b7ddf9ddbc53ba822b7afdebb` (2026-11-03T19:02:24Z).
- Feature CI: https://github.com/dirloom/dirloom/actions/runs/41696257435 (9 checks, the new watch shell smoke and watch race steps included)
- Release CI before freeze: https://github.com/dirloom/dirloom/actions/runs/41699495144
- Freeze commit: `5f222d64e41ae1e890e9ba5dce4ebf037284b295`
- Freeze CI: https://github.com/dirloom/dirloom/actions/runs/41700927138
- Release pull request #67 merged to `main` at `7bf04b2423cd45e86a1d751bcfcda1402e6ad142` (2026-11-03T19:48:24Z); its pull request CI: https://github.com/dirloom/dirloom/actions/runs/41705295534
- Main CI: https://github.com/dirloom/dirloom/actions/runs/41706691406
- Annotated tag `v0.4.0-a8` (`da742f025e3def360a0e288014e9cf2950063dda`) points at `7bf04b2423cd45e86a1d751bcfcda1402e6ad142`
- Release workflow: https://github.com/dirloom/dirloom/actions/runs/41708054687 (ended 2026-11-03T19:59:45Z on "Leave draft for human GO")
- Published pre-release: https://github.com/dirloom/dirloom/releases/tag/v0.4.0-a8 (`publishedAt` `2026-11-03T20:22:30Z`)
- Package-manager workflow skipped: https://github.com/dirloom/dirloom/actions/runs/41711980876
- `release/v0.4.0-a8`, `feat/v0.4.0-a8-watch` and `chore/close-v0.4.0-a8` deleted on `origin` after the closure (#68), at the owner's explicit request; `release/v0.4.0-a8` through the owner bypass of the `protect-release-branches` deletion rule.

Ruleset bypasses used by the repository owner:

- Pull request #66 merged by its author without an approving review (`protect-release-branches` requires one; the only collaborator is the author). The agent did not merge it: its merge policy forbids bypassing a required review.
- Freeze commit pushed directly to `release/v0.4.0-a8` (pull request rule), as the freeze procedure prescribes.
- Tag `v0.4.0-a8` created under `protect-release-tags` (creation restricted).
- Branch `release/v0.4.0-a8` deleted under the `protect-release-branches` deletion rule, after the closure.

Pull request #67 into `main` needed no bypass; the agent merged it with a
merge commit, on the owner's explicit GO, after its CI was green.

Draft audit before publication: 13 artefacts (6 archives, 6 SPDX SBOMs,
`checksums.txt`); the 12 SHA-256 checksums; `release-artifacts verify`;
13 attestations verified against the `release.yml` workflow and
`refs/tags/v0.4.0-a8` (a first pass failed on 12 files without an error
message, as GitHub API calls did several times that day; the repeat verified
all 13); the same nine licence and notice files in all six archives
(`LICENSE`, seven `LICENSES/*` and `THIRD_PARTY_NOTICES.md`, which lists
`golang.org/x/sys` v0.47.0); release notes identical to the `[0.4.0-a8]`
section of `CHANGELOG.md` at the tag, but for the trailing blank line GitHub
also adds to the v0.4.0-a7 notes; the Windows x86_64 binary reporting
`dirloom 0.4.0-a8`, its `watch` help starting with `EXPERIMENTAL`, a missing
root exiting 5 with the two-line startup-failure stream and an empty
stderr, `--format json` exiting 2, a polling watch reporting a created
directory, and `dirloom diff git:v0.4.0-a7 git:v0.4.0-a8` exiting 1 with 95
additions and no other change.

Publication: the draft stayed a draft until the explicit human GO, then was
published at 2026-11-03T20:22:30Z with the owner's credentials through
`gh release edit --draft=false --prerelease --latest=false`. The release API
still names `github-actions[bot]`, which created the draft. GitHub's latest
release remains `v0.3.3`.

## v0.4.0-a7 release record

v0.4.0-a7 is published and closed. The checklist below is the completed
ceremony, kept for audit. It is not the current active release state.
Do not create `chore/v0.4.0-a7-freeze`. The scope freeze lived on
`release/v0.4.0-a7`.

```text
feature → release                DONE
release CI                       PASS
freeze                           DONE
freeze CI                        PASS
release → main                   DONE
main CI                          PASS
tag v0.4.0-a7                    DONE
draft prerelease                 DONE
draft audit                      PASS
publication                      DONE (after the explicit human GO)
package managers                 SKIPPED
branches                         DELETED
A7                               CLOSED
```

Recorded identifiers:

- Feature branch `feat/v0.4.0-a7-history` at `03de4badbf377b70f0e66aff69a9b227b5777eff`, merged by pull request #62 into `release/v0.4.0-a7` at `2f3124ab6de75945b52a0903a7fa3df29687b3dc` (2026-10-31T12:05:11Z).
- Feature CI: https://github.com/dirloom/dirloom/actions/runs/41197808480 (9 checks; the first head `f0c9ec1` was also green before the two review fixes)
- Release CI before freeze: https://github.com/dirloom/dirloom/actions/runs/41199539224
- Freeze commit: `89a195dac2b826b2aee6d64786e252abbc5cd8c7`
- Freeze CI: https://github.com/dirloom/dirloom/actions/runs/41200502841
- Release pull request #63 merged to `main` at `e0c9c721ebb39328ce00c649a8fce2f7f04640d5` (2026-11-01T14:01:07Z); its pull request CI: https://github.com/dirloom/dirloom/actions/runs/41313811906
- Main CI: https://github.com/dirloom/dirloom/actions/runs/41314058222
- Annotated tag `v0.4.0-a7` (`8b5b6f45b928a60a37cc0f854b557d18d1cb2e9a`) points at `e0c9c721ebb39328ce00c649a8fce2f7f04640d5`
- Release workflow: https://github.com/dirloom/dirloom/actions/runs/41314643035 (ended 2026-11-01T14:10:09Z on "Leave draft for human GO")
- Published pre-release: https://github.com/dirloom/dirloom/releases/tag/v0.4.0-a7 (`publishedAt` `2026-11-01T14:23:24Z`)
- Package-manager workflow skipped: https://github.com/dirloom/dirloom/actions/runs/41315952437
- `release/v0.4.0-a7`, `feat/v0.4.0-a7-history` and `chore/close-v0.4.0-a7` deleted on `origin` after the closure (#64), at the owner's explicit request; `release/v0.4.0-a7` through the owner bypass of the `protect-release-branches` deletion rule.

Ruleset bypasses used by the repository owner:

- Pull request #62 merged by its author without an approving review (`protect-release-branches` requires one; the only collaborator is the author). The agent did not merge it: its merge policy forbids bypassing a required review.
- Freeze commit pushed directly to `release/v0.4.0-a7` (pull request rule), as the freeze procedure prescribes.
- Tag `v0.4.0-a7` created under `protect-release-tags` (creation restricted).
- Branch `release/v0.4.0-a7` deleted under the `protect-release-branches` deletion rule, after the closure.

Pull request #63 into `main` needed no bypass.

Draft audit before publication: 13 artefacts (6 archives, 6 SPDX SBOMs,
`checksums.txt`); the 12 SHA-256 checksums; `release-artifacts verify`;
13 attestations verified against the `release.yml` workflow and
`refs/tags/v0.4.0-a7`; the same nine licence and notice files in all six
archives (`LICENSE`, seven `LICENSES/*` and `THIRD_PARTY_NOTICES.md`, which
lists `golang.org/x/text` v0.41.0); release notes identical to the
`[0.4.0-a7]` section of `CHANGELOG.md` at the tag; the Windows x86_64 binary
reporting `dirloom 0.4.0-a7`, listing `dirloom history v0.4.0-a7 --from
v0.4.0-a6` (six commits, `end: from`, History Result Schema v1, exit 0)
whose only structural commit, the release merge, counts the same 39
additions as `dirloom diff git:v0.4.0-a6 git:v0.4.0-a7` (exit 1, Diff Result
Schema v3), and exiting 5 on an unknown revision and 2 on `--limit 0`.

Publication: the draft stayed a draft until the explicit human GO, then was
published at 2026-11-01T14:23:24Z with the owner's credentials through
`gh release edit --draft=false --prerelease --latest=false`. The release API
still names `github-actions[bot]`, which created the draft. GitHub's latest
release remains `v0.3.3`.

## v0.4.0-a6 release record

v0.4.0-a6 is published and closed. The checklist below is the completed
ceremony, kept for audit. It is not the current active release state.
Do not create `chore/v0.4.0-a6-freeze`. The scope freeze lived on
`release/v0.4.0-a6`.

```text
feature → release                DONE
release CI                       PASS
freeze                           DONE
freeze CI                        PASS
release → main                   DONE
main CI                          PASS
tag v0.4.0-a6                    DONE
draft prerelease                 DONE
draft audit                      PASS
publication                      DONE (after the explicit human GO)
package managers                 SKIPPED
branches                         DELETED
A6                               CLOSED
```

Recorded identifiers:

- Feature branch `feat/v0.4.0-a6-git-sources` at `199f529c05070365a48e29ae70fcb9babd79a8f7`, merged by pull request #55 into `release/v0.4.0-a6` at `31c02e3cb5a3a773ef363b55a12d9bfa39f6f7bd` (2026-10-30T19:40:09Z).
- Feature CI: https://github.com/dirloom/dirloom/actions/runs/41116663071 (9 checks, Git 2.56 on every runner)
- Release CI before freeze: https://github.com/dirloom/dirloom/actions/runs/41117122147
- Freeze commit: `d87d03ba927fda826d8d27a458ae2f4ccaf14225`
- Freeze CI: https://github.com/dirloom/dirloom/actions/runs/41118614670
- Release pull request #56 merged to `main` at `563a677ad7fd5c14ea5d1d0b5dbca5b6fa65e432` (2026-10-30T20:47:34Z)
- Main CI: https://github.com/dirloom/dirloom/actions/runs/41126008795
- Annotated tag `v0.4.0-a6` (`b1e55da62f3d3807ba995840e3b90f895ba39580`) points at `563a677ad7fd5c14ea5d1d0b5dbca5b6fa65e432`
- Release workflow: https://github.com/dirloom/dirloom/actions/runs/41126617254 (ended 2026-10-30T20:54:13Z on "Leave draft for human GO")
- Published pre-release: https://github.com/dirloom/dirloom/releases/tag/v0.4.0-a6 (`publishedAt` `2026-10-30T21:13:30Z`)
- Package-manager workflow skipped: https://github.com/dirloom/dirloom/actions/runs/41129407223
- `release/v0.4.0-a6` and `feat/v0.4.0-a6-git-sources` deleted by the owner after publication.

Ruleset bypasses used by the repository owner:

- Pull request #55 merged by its author without an approving review (`protect-release-branches` requires one; the only collaborator is the author).
- Freeze commit pushed directly to `release/v0.4.0-a6` (pull request rule), as the freeze procedure prescribes.
- Tag `v0.4.0-a6` created under `protect-release-tags` (creation restricted).

Pull request #56 into `main` needed no bypass.

Draft audit before publication: 13 artefacts (6 archives, 6 SPDX SBOMs,
`checksums.txt`); the 12 SHA-256 checksums; `release-artifacts verify`;
13 attestations verified against the `release.yml` workflow and
`refs/tags/v0.4.0-a6`; the same nine licence files in all six archives;
release notes identical to the `[0.4.0-a6]` section of `CHANGELOG.md` at
the tag; the Windows x86_64 binary reporting `dirloom 0.4.0-a6`, comparing
`git:v0.4.0-a5` with `git:v0.4.0-a6` (exit 1, Diff Result Schema v3) and
refusing `git:` against `live:` (exit 2).

Publication: the draft stayed a draft until the explicit human GO, then was
published at 2026-10-30T21:13:30Z with the owner's credentials through
`gh release edit --draft=false --prerelease --latest=false`. The release API
still names `github-actions[bot]`, which created the draft. GitHub's latest
release remains `v0.3.3`.

## v0.4.0-a5 release record

v0.4.0-a5 is published and closed. The checklist below is the completed
ceremony, kept for audit. It is not the current active release state.
Do not create `chore/v0.4.0-a5-freeze`. The scope freeze lived on
`release/v0.4.0-a5`.

```text
toolchain go1.26.10 → main       DONE (#50)
feature → release                DONE
release CI                       PASS
freeze                           DONE
freeze CI                        PASS
release → main                   DONE
main CI                          PASS
tag v0.4.0-a5                    DONE
draft prerelease                 PUBLISHED BEFORE HUMAN GO
publication audit                PASS
publication                      DONE (GO confirmed after audit)
package managers                 SKIPPED
branches                         DELETED
A5                               CLOSED
```

Recorded identifiers:

- Toolchain pull request #50 merged to `main` at `6bbb2740c2e6eabf3b214911cf4a8d5949d34d7b` (`go 1.26.10`).
- Feature branch `feat/v0.4.0-a5-move-detection` at `5b309e2877f8023eb2e6b54461ac250321cc732f`, merged by pull request #51 into `release/v0.4.0-a5` at `74844b0a067cfa59055dd2c4165ce534ed692f13`.
- Release CI before freeze: https://github.com/dirloom/dirloom/actions/runs/40940034439
- Freeze commit: `40fce342cb62da9bbf361e7ed49efa2bf63d0a5f`
- Freeze CI: https://github.com/dirloom/dirloom/actions/runs/40940353068
- Release pull request #52 merged to `main` at `07338a47af308b7903d515e2ef8b3004d23d705a`
- Main CI: https://github.com/dirloom/dirloom/actions/runs/40940927637
- Annotated tag `v0.4.0-a5` (`fa441ce2060fd7b16ca579c014254c5819a16d78`) points at `07338a47af308b7903d515e2ef8b3004d23d705a`
- Release workflow: https://github.com/dirloom/dirloom/actions/runs/40944277887 (ended 2026-10-29T19:56:24Z on "Leave draft for human GO")
- Published pre-release: https://github.com/dirloom/dirloom/releases/tag/v0.4.0-a5 (`publishedAt` `2026-10-29T20:00:01Z`)
- Package-manager workflow skipped: https://github.com/dirloom/dirloom/actions/runs/40945074507
- `release/v0.4.0-a5` and `feat/v0.4.0-a5-move-detection` deleted after publication.

Ruleset bypasses used by the repository owner, each authorized explicitly
for this release:

- Pull request #51 merged without an approving review (`protect-release-branches` requires one; the only collaborator is the author).
- Freeze commit pushed directly to `release/v0.4.0-a5` (pull request rule), as the freeze procedure prescribes.
- Tag `v0.4.0-a5` created under `protect-release-tags` (creation restricted).

Publication deviation: the draft was published at 2026-10-29T20:00:01Z,
3 min 37 s after the release workflow had left it as a draft, and before
the recorded human GO. The repository event attributes it to
`github-actions[bot]`, as for `v0.4.0-a4`, so the publisher is not
identified. No workflow in this repository publishes releases. The 13
published artefacts were then audited (inventory, 12 SHA-256 checksums,
`release-artifacts verify`, 13 attestations, licences in all six archives,
release notes against `CHANGELOG.md`, Windows binary reporting
`dirloom 0.4.0-a5`), and the owner confirmed the publication.

## v0.4.0-a4 release record

v0.4.0-a4 is published and closed. The checklist below is the completed
ceremony, kept for audit. It is not the current active release state.
Do not create `chore/v0.4.0-a4-freeze`. The scope freeze lived on
`release/v0.4.0-a4`.

```text
feature → release                DONE
freeze                           DONE
release CI                       PASS
release → main                   DONE
main CI                          PASS
tag v0.4.0-a4                    DONE
draft prerelease                 VERIFIED
publication                      DONE
package managers                 SKIPPED
branches                         DELETED
A4                               CLOSED
```

Recorded identifiers:

- Feature branch `feat/v0.4.0-a4-structural-diff` at `a2499b20a02269582901a7385f21b588b87f6419`, merged by pull request #47 into `release/v0.4.0-a4` at `af007c816c8c6f5ae3c87dbf1fe6dcb1c95f1f00`.
- Release CI before freeze: https://github.com/dirloom/dirloom/actions/runs/36758222099
- Freeze commit: `da23bc4a455d6e87b1f19bcb90a7e34060128aef`
- Freeze CI: https://github.com/dirloom/dirloom/actions/runs/36761263881
- Release pull request #48 merged to `main` at `0b0b51e631795715dd96d81294532e35263d81ad`
- Main CI: https://github.com/dirloom/dirloom/actions/runs/36761711579
- Annotated tag `v0.4.0-a4` points at `0b0b51e631795715dd96d81294532e35263d81ad`
- Release workflow: https://github.com/dirloom/dirloom/actions/runs/36761938148
- Published pre-release: https://github.com/dirloom/dirloom/releases/tag/v0.4.0-a4 (`publishedAt` `2026-09-30T18:57:45Z`)
- Package-manager workflow skipped: https://github.com/dirloom/dirloom/actions/runs/36762306813
- `release/v0.4.0-a4` and `feat/v0.4.0-a4-structural-diff` deleted after publication.

## v0.4.0-a2 release record

v0.4.0-a2 is published and closed. The freeze checklist below is the
completed ceremony, kept for audit. It is not the current active release
state.

The **scope freeze** lived on `release/v0.4.0-a2`.

```text
feature → release/v0.4.0-a2
release/v0.4.0-a2 → main
main → annotated tag v0.4.0-a2
tag workflow → draft GitHub Pre-release
human GO → publish Pre-release
stable package managers stay silent
```

Historical freeze workflow (completed):

```bash
git fetch --prune origin
git switch release/v0.4.0-a2
git pull --ff-only origin release/v0.4.0-a2
# freeze-only commits: changelog, product status, snapshot, smoke
# land directly on release/v0.4.0-a2 — no extra feature or chore branch
```

Do not add v0.4.0-a2 product scope after the freeze. Do not create
`chore/v0.4.0-a2-freeze`.

## v0.4.0-a2 freeze checklist

The freeze was completed on `release/v0.4.0-a2`.

```text
snapshot → smoke → freeze reviewed → CI green → RELEASE READY
  → merge release → main → tag v0.4.0-a2 → draft Pre-release
  → verification → human GO → publish Pre-release
```

1. Keep the freeze changelog (`[0.4.0-a2] - 2026-09-24`, empty
   `[Unreleased]`) on `release/v0.4.0-a2`. Do not tag or publish from this
   step. Do not merge to `main` before Human GO.
2. Run the full validation matrix (CI including `release/**`, race, lint,
   vuln, completion syntax, GoReleaser check, snapshot, 13-artifact
   verify).
3. Record GO/NO-GO with commit SHA, CI run, smoke results and artifact
   inventory.
4. After Human GO, merge `release/v0.4.0-a2` → `main` with a merge commit.
5. Tag annotated `v0.4.0-a2` on `main` only after smoke tests on candidate
   archives. The binary reports `dirloom 0.4.0-a2` (no leading `v`).
6. The tag workflow leaves a **draft** GitHub Pre-release (`prerelease:
   auto`). Verify 13 artifacts, 12 checksum lines, SBOMs, licences inside
   archives, and `gh attestation verify` on all 13 subjects. Do not
   publish from CI.
7. Human GO publishes the draft Pre-release. Then delete
   `release/v0.4.0-a2` after closure.
8. Publication must **not** open Scoop, Homebrew or Winget PRs. Stable
   package channels stay on `v0.3.3` until a non-prerelease tag.

Do not create `chore/v0.4.0-a2-freeze`. Do not start A3.

## v0.4.0-a1 release record

v0.4.0-a1 is published. The freeze checklist below is the completed ceremony,
kept for audit. It is not the current active release state.

The **scope freeze** lived on `release/v0.4.0-a1`.

```text
feature → release/v0.4.0-a1
release/v0.4.0-a1 → main
main → annotated tag v0.4.0-a1
tag workflow → draft GitHub Pre-release
human GO → publish Pre-release
stable package managers stay silent
```

Historical freeze workflow (completed):

```bash
git fetch --prune origin
git switch release/v0.4.0-a1
git pull --ff-only origin release/v0.4.0-a1
# freeze-only commits: changelog, product status, snapshot, smoke
# land directly on release/v0.4.0-a1 — no extra feature or chore branch
```

Do not add v0.4.0-a1 product scope after the freeze. Do not open a pull
request to `main` until the Release Owner starts the final
`release/v0.4.0-a1` → `main` merge. Do not create `chore/v0.4.0-a1-freeze`.

## v0.4.0-a1 freeze checklist

The freeze was completed on `release/v0.4.0-a1`.

```text
snapshot → smoke → freeze reviewed → CI green → RELEASE READY
  → merge release → main → tag v0.4.0-a1 → draft Pre-release
  → verification → human GO → publish Pre-release
```

1. Keep the freeze changelog (`[0.4.0-a1] - 2026-09-20`, empty
   `[Unreleased]`) on `release/v0.4.0-a1`. Do not tag or publish from this
   step.
2. Run the full validation matrix (CI including `release/**`, race, lint,
   vuln, completion syntax, GoReleaser check, snapshot, 13-artifact
   verify).
3. Record GO/NO-GO with commit SHA and artifact checksums.
4. Merge `release/v0.4.0-a1` → `main` with a merge commit.
5. Tag annotated `v0.4.0-a1` on `main` only after smoke tests on candidate
   archives. The binary reports `dirloom 0.4.0-a1` (no leading `v`).
6. The tag workflow leaves a **draft** GitHub Pre-release (`prerelease:
   auto`). Verify 13 artifacts, 12 checksum lines, SBOMs, licences inside
   archives, and `gh attestation verify` on all 13 subjects. Do not
   publish from CI.
7. Human GO publishes the draft Pre-release. Then delete
   `release/v0.4.0-a1` after closure.
8. Publication must **not** open Scoop, Homebrew or Winget PRs. Stable
   package channels stay on `v0.3.3` until a non-prerelease tag.

Do not create `chore/v0.4.0-a1-freeze`.

## v0.3.3 release record

v0.3.3 is published. The checklist below is the completed ceremony, kept
for audit. It is not the current active release state.

The **scope freeze** lived on `release/v0.3.3`.

```text
snapshot → smoke → freeze reviewed → CI green → RELEASE READY
  → merge release → main → tag v0.3.3 → draft → verification → human GO → publish
```

1. Keep the freeze changelog (`[0.3.3] - 2026-09-18`, empty `[Unreleased]`) on
   `release/v0.3.3`. Do not tag or publish from this step.
2. Run the full validation matrix (CI including `release/**`, race, lint, vuln,
   completion syntax, GoReleaser check, snapshot, 13-artifact verify).
3. Record GO/NO-GO with commit SHA and artifact checksums.
4. Merge `release/v0.3.3` → `main` with a merge commit.
5. Tag annotated `v0.3.3` on `main` only after smoke tests on candidate archives.
   The binary reports `dirloom 0.3.3` (no leading `v`).
6. The tag workflow leaves a **draft**. Verify 13 artifacts, 12 checksum lines,
   SBOMs, licences inside archives, and `gh attestation verify` on all 13
   subjects. Do not publish from CI.
7. Human GO publishes the draft. Then delete `release/v0.3.3` after closure.
8. Publication opens Scoop, Homebrew and Winget PRs. **Release Done** does not
   wait for the Winget merge.

Required visual gate was Windows Terminal with a compatible Nerd Font. The
extended WezTerm/Alacritty matrix is optional and is not a release blocker.

```text
Manual terminal validation
- Windows Terminal / Nerd Font: PASS
- style=unicode × icons=nerd: PASS
- style=ascii × icons=nerd: PASS
- vivid × nerd: PASS

Optional extended terminal matrix
- WezTerm / Mono: NOT RUN — terminal unavailable
- WezTerm / non-Mono: NOT RUN — terminal unavailable
- Alacritty / Mono: NOT RUN — terminal unavailable
- Alacritty / non-Mono: NOT RUN — terminal unavailable
- Release blocker: NO
```

WezTerm and Alacritty were not available. Absence did not block v0.3.3
because Nerd glyph/codepoint validity is covered automatically, Nerd Fonts
v3.5.1 provenance is pinned, ASCII and Unicode channels are frozen by tests,
spacing behavior is tested, Dirloom makes no terminal-width assumption, and
the full CI matrix is green.

Do not create `chore/v0.3.3-freeze`. That freeze is closed.

## v0.3.2 release record

v0.3.2 is published. The checklist below is the completed ceremony, kept for
audit. It is not the current active release state.

The **scope freeze** lived on `release/v0.3.2`.

```text
snapshot → smoke → freeze reviewed → CI green → RELEASE READY
  → merge release → main → tag v0.3.2 → draft → verification → human GO → publish
```

1. Keep the freeze changelog (`[0.3.2] - 2026-09-18`, empty `[Unreleased]`) on
   `release/v0.3.2`. Do not tag or publish from this step.
2. Run the full validation matrix (CI including `release/**`, race, lint, vuln,
   completion syntax, GoReleaser check, snapshot, 13-artifact verify).
3. Record GO/NO-GO with commit SHA and artifact checksums.
4. Merge `release/v0.3.2` → `main` with a merge commit.
5. Tag annotated `v0.3.2` on `main` only after smoke tests on candidate archives.
   The binary reports `dirloom 0.3.2` (no leading `v`).
6. The tag workflow leaves a **draft**. Verify 13 artifacts, 12 checksum lines,
   SBOMs, licences inside archives, and `gh attestation verify` on all 13
   subjects. Do not publish from CI.
7. Human GO publishes the draft. Then delete `release/v0.3.2` after closure.
8. Publication opens Scoop, Homebrew and Winget PRs. **Release Done** does not
   wait for the Winget merge.

Do not create `chore/v0.3.2-freeze`. That freeze is closed.

## Pins and approvals

Every GitHub Action in this repository is pinned by full commit SHA. Every
tool downloaded in CI or release workflows has a deterministic version (and a
checksum when the file is fetched as a binary):

| Tool | Pin |
| --- | --- |
| GoReleaser | `2.17.1` |
| Syft | `1.50.0` |
| WingetCreate | `1.12.13.0` |
| `actions/attest` | `v4.2.1` (SHA `508db95dd578ae2727ebd6217d5ba78e4fbda05d`) |
| golangci-lint | `v2.12.2` |
| govulncheck | `v1.6.0` |
| D2 (diagram syntax job) | `v0.7.1` (linux amd64 archive SHA-256 `eb172adf59f38d1e5a70ab177591356754ffaf9bebb84e0ca8b767dfb421dad7`) |

Changes to `.github/workflows/release.yml`, `.github/workflows/update-packages.yml`,
or packaging automation require **two independent approvals**. Mechanical
version PRs in Scoop, Homebrew and Winget repositories require one maintainer
approval.

The Winget submission token lives in the GitHub Environment `package-publishing`.
It is not available to pull-request workflows.

## v0.3.1 release record

v0.3.1 is published. The checklist below is the completed ceremony, kept for
audit. It is not the current active release state.

```text
snapshot → smoke → freeze reviewed → CI green → RELEASE READY
  → merge release → main → tag v0.3.1 → draft → verification → human GO → publish
```

1. Keep the freeze changelog (`[0.3.1] - 2026-09-18`, empty `[Unreleased]`) on
   `release/v0.3.1`. Do not tag or publish from this step.
2. Run the full validation matrix (CI including `release/**`, race, lint, vuln,
   completion syntax, GoReleaser check, snapshot, 13-artifact verify).
3. Record GO/NO-GO with commit SHA and artifact checksums.
4. Merge `release/v0.3.1` → `main` with a merge commit.
5. Tag annotated `v0.3.1` on `main` only after smoke tests on candidate archives.
   The binary reports `dirloom 0.3.1` (no leading `v`).
6. The tag workflow leaves a **draft**. Verify 13 artifacts, 12 checksum lines,
   SBOMs, licences inside archives, and `gh attestation verify` on all 13
   subjects. Do not publish from CI.
7. Human GO publishes the draft. Then delete `release/v0.3.1` after closure.
8. Publication opens Scoop, Homebrew and Winget PRs. **Release Done** does not
   wait for the Winget merge.

## v0.3.0 release record

v0.3.0 is published. The checklist below is the completed ceremony, kept for
audit. It is not the current active release state.

v0.3 kept the transitional human GO after the draft is attested.

```text
snapshot → smoke → freeze reviewed → CI green → RELEASE READY
  → merge release → main → tag v0.3.0 → draft → verification → human GO → publish
```

1. Keep the freeze changelog (`[0.3.0] - 2026-09-17`, empty `[Unreleased]`) on
   `release/v0.3.0`. Do not tag or publish from this step.
2. Run the full validation matrix (CI including `release/**`, race, lint, vuln,
   completion syntax, GoReleaser check, snapshot, 13-artifact verify).
3. Record GO/NO-GO with commit SHA and artifact checksums.
4. Merge `release/v0.3.0` → `main` with a merge commit.
5. Tag annotated `v0.3.0` on `main` only after smoke tests on candidate archives.
   The binary reports `dirloom 0.3.0` (no leading `v`).
6. The tag workflow leaves a **draft**. Verify 13 artifacts, 12 checksum lines,
   SBOMs, licences inside archives, and `gh attestation verify` on all 13
   subjects. Do not publish from CI.
7. Human GO publishes the draft. Then delete `release/v0.3.0` after closure.
8. Publication opens Scoop, Homebrew and Winget PRs. **Release Done** does not
   wait for the Winget merge. Flip each channel to Distribution Verified after
   install/upgrade/uninstall smoke.

See [Distribution](distribution.md). The latest published GitHub tag is `v0.3.3`.

## Inventory

A published release is immutable. Expected artifacts:

```text
6 archives + 6 SBOM + checksums.txt = 13
checksums.txt has 12 hashes and excludes itself
```

After publication, never replace artifacts under the same tag. A binary defect
requires a new version such as v0.3.2. A broken package recipe is fixed in its
own repository and does not undo Release Done.

Retain CI evidence for at least 90 days: commit SHA, tag, checksums, SBOMs,
attestations, CI results, approvals, distribution PR smokes, then per-channel
install smokes.

## Rollback

- Before publication: revert the relevant freeze commits on that version's
  release branch.
- After publication: no artifact replacement; ship a corrective version.
- A failing manager can remain on the last Distribution Verified version while
  it is repaired.

## Process correction (2026-09-18)

Pull request #29 (`feat/v0.3.2-icon-capabilities`) targeted `main` before
`release/v0.3.2` existed. `release/v0.3.2` was opened from `main` at
`a1dcf800906cb97dc7d012fa6e0dbe26a5349e58` and #29 was retargeted to
`release/v0.3.2`. Versioned work must not be merged to `main` except through
that release branch.

## Process correction (2026-08-17)

Pull requests #8–#12 were merged into `main` before `release/v0.2.0` was
opened. The scope was moved onto `release/v0.2.0` and `main` was restored to
`v0.1.1` so the repository again matches the release-branch contract used for
`v0.1.1` (`release/v0.1.1` → `main`).
