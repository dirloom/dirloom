# Soak qualification for v0.4.0-rc1 (R5)

This record keeps the qualification of the soak repositories and machines of reservation **R5** of the v0.4.0-rc1 plan (`.plans/v0.4.0-rc1-implementation-plan.md`, §7). It started on 2026-11-30 under the CTO's GO, which confirmed the qualification without starting the soak; LLVM (P4) and Linux (P6) were measured on 2026-12-01, once their clones had finished. The profiles and their definitions are those of the [soak protocol](../../v0.4.0-rc1-soak.md#profiles). The soak itself starts only after G6, on an explicit G7 GO.

## Method

- **Machine:** the owner's Windows machine (below), on 2026-11-30 and 2026-12-01.
- **Dirloom:** a local build of `release/v0.4.0-rc1` at `91816cd`, with `go1.26.10` (`dirloom --version` prints `dirloom dev`). The qualification measures with it; the soak itself uses only the official `v0.4.0-rc1` archives.
- **Repositories:** the public candidates were cloned from GitHub on 2026-11-30. The local disks had 3.6 GB (C:) and 4.8 GB (D:) free, so the clones went to the only large volume, a network drive (X:). LLVM and Linux were cloned without trees or a checkout (`git clone --filter=tree:0 --no-checkout`), for their history; the clones took 58 and 136 minutes. The trees of the head they cloned were then fetched without blobs into a separate repository (`git fetch --filter=blob:none --depth=1 origin <SHA>`), for the measures of the tree. Neither was checked out.
- **Measures:**
  - the default branch and the SHA of its head;
  - `git rev-list --first-parent --count HEAD`;
  - `nodeCount` of `dirloom fingerprint <checkout> --format json`, on a fresh, clean checkout;
  - the symbolic links of the Git tree (mode `120000`);
  - the names outside ASCII and the longest path (`git -c core.quotepath=false ls-files`);
  - the `package.json` workspaces and their packages, and the Flutter SDK and platform directories, where the profile asks for them.
- **Without a checkout,** the entries of the Git tree (`git ls-tree -r -t HEAD | wc -l`) estimate `nodeCount`. On the four repositories measured both ways, `nodeCount` was 90.6% to 98.3% of that count:

  | Repository | Git tree entries | `nodeCount` |
  | --- | --- | --- |
  | Dirloom | 960 | 870 |
  | jest | 4,714 | 4,433 |
  | terminal | 4,288 | 4,217 |
  | winget-cli | 3,333 | 3,134 |

## Results by profile

| Profile | Repository | Head measured | Measures | Definition |
| --- | --- | --- | --- | --- |
| P1 small Go CLI | [dirloom/dirloom](https://github.com/dirloom/dirloom), `release/v0.4.0-rc1` | `91816cddff7f6bcb7ecd346afc0767c1a8d97395` | a Go module; `nodeCount` 870; 96 first-parent commits | **met** (at most 1,000 nodes) |
| P2 TypeScript monorepo | [jestjs/jest](https://github.com/jestjs/jest), `main` | `aa88f7cf0bfc7a3a2efbfcab97914886b22d4454` | `package.json` workspaces, 55 packages under `packages/`, Yarn 4.18.0; `nodeCount` 4,433 without `node_modules`; 7,256 first-parent commits; 2 symbolic links | **not met yet:** no `node_modules`. Installing them (`yarn install`) downloads and runs third-party code; it waits for the owner's OK |
| P3 Flutter project | Sonora, the owner's project (local, not public) | `a58cb12c612c7a476aad9574ad3dd93fb2dd8c8a` | `pubspec.yaml` with the Flutter SDK; `android/`, `ios/`, `web/`, `windows/`, `macos/`, `linux/`; `nodeCount` 1,384; clean; checked out on a working branch, not its default branch | **met.** The branch to soak is the owner's choice |
| P4 large repository | [llvm/llvm-project](https://github.com/llvm/llvm-project), `main` | `ebcc78b0a159c778addc9b15da62b9a10d453c9a` | 210,200 Git tree entries (192,855 files, 17,345 directories), so an estimated `nodeCount` of about 190,000 to 207,000; 604,152 first-parent commits; 20 symbolic links; longest path 165 characters; no name outside ASCII | **met, by the estimate:** its low end is nearly twice the 100,000 nodes. `nodeCount` itself is measured on the checkout, at the start |
| P5 repository with symlinks | jest, as for P2, on Linux or macOS | `aa88f7c…` | 2 symbolic links in the Git tree: `e2e/transform-linked-modules/ignored/symlink.js`, `packages/jest-resolve/src/__mocks__/bar/node_modules/foo` | **met on Linux or macOS,** where Git checks links out as links. On Windows they are checked out as files (`core.symlinks=false`), so the profile is not met there. jest may serve P2 and P5 on the same machine once its `node_modules` are installed |
| P6 repository with a deep Git history | [torvalds/linux](https://github.com/torvalds/linux), `master` | `19cc08c1a6a650f8e54c0461ff198be6448f425d` | 77,781 first-parent commits, 1,509,209 in all; 103,726 Git tree entries (97,390 files, 6,336 directories); 106 symbolic links; 13 pairs of files whose paths differ only in case, such as `include/uapi/linux/netfilter/xt_CONNMARK.h` and `xt_connmark.h` | **met** (at least 5,000 first-parent commits). The pairs that differ in case need a case-sensitive file system, so the soak checks it out on Linux |
| P7 Windows-heavy repository | [microsoft/winget-cli](https://github.com/microsoft/winget-cli), `master` | `385269ac8938ef7dd62eec2f3ceb99fbc2f8f5c3` | checked out with `core.autocrlf=true`; 2 names outside ASCII (`src/AppInstallerCLIE2ETests/TestData/Manifests/TëstExeInstaller.yaml`, `src/AppInstallerCLIE2ETests/TestData/TëstPackage.msix`); longest path 140 characters; `nodeCount` 3,134; 1,714 first-parent commits | **met** on Windows. The soak checkout belongs on a local disk |

LLVM and Linux also meet the definitions of P5 (their links) and P6 (their first-parent chains), so on Linux either may serve two profiles.

Rejected: [microsoft/terminal](https://github.com/microsoft/terminal) at `84956dc468cd924b244218dc2f61be02dcd8c0d4`, first measured for P7. It has no name outside ASCII, and its longest path is 94 characters.

The head of each repository will have moved by the start of the soak. The protocol checks and records each profile at the start; the measures above qualify the repository, not the SHA the soak will use.

## Machines

| System | Machine | State |
| --- | --- | --- |
| Windows | the owner's: Windows 11 Pro, build 26300, amd64, Intel Core Ultra 9 275HX, 24 logical processors, 15.4 GiB | **qualified** for P1, P3 and P7. Its local disks lack the space for LLVM and Linux checkouts |
| Linux | to provide | needed for P4, P5 and P6 (below) |
| macOS | to provide | needed so that the soak uses macOS at least once |

What Linux needs, for P4, P5 and P6:

- x86-64 or ARM64, a current distribution;
- Git, and GNU time for `/usr/bin/time -v`;
- 16 GiB of memory, as the D8 reference machine; the hostile input committed up to 4.1 GiB there;
- a case-sensitive file system for the checkout of Linux, whose 13 pairs of paths differ only in case;
- at least 25 GB free on a local disk for full clones of LLVM and Linux with their checkouts (their packs are about 4.4 GB and 6.3 GB on GitHub), jest, and the snapshots and outputs of the soak.

What macOS needs:

- Apple silicon or Intel, a current macOS;
- Git, and `/usr/bin/time -l`, which macOS provides;
- 10 GB free.

It runs at least one profile, for example P1 or P5.

## Commands

```bash
git clone https://github.com/jestjs/jest.git
git clone -c core.autocrlf=true https://github.com/microsoft/winget-cli.git
git clone --filter=tree:0 --no-checkout https://github.com/llvm/llvm-project.git
git clone --filter=tree:0 --no-checkout https://github.com/torvalds/linux.git

# The trees of a measured head, without blobs (<repo> below is then <tree-repo>, and HEAD is FETCH_HEAD)
git init <tree-repo>
git -C <tree-repo> remote add origin <url>
git -C <tree-repo> fetch --filter=blob:none --depth=1 origin <SHA>

git -C <repo> rev-parse HEAD
git -C <repo> rev-list --first-parent --count HEAD
git -C <repo> ls-tree -r -t HEAD | wc -l
git -C <repo> ls-tree -r HEAD | awk '$1 == "120000"'
git -C <repo> -c core.quotepath=false ls-files | awk '{ if (length($0) > m) m = length($0) } END { print m }'
git -C <repo> -c core.quotepath=false ls-files | LC_ALL=C grep '[^ -~]'
git -C <repo> ls-tree -r -t --name-only HEAD | awk '{ c[tolower($0)]++ } END { for (k in c) if (c[k] > 1) n++; print n + 0 }'
dirloom fingerprint <checkout> --format json    # nodeCount
```

Git refused the clones on the network drive as owned by another user. Each command ran with `-c safe.directory='*'` on its command line; no configuration was changed.
