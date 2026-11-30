#!/usr/bin/env bash
set -euo pipefail

# Refuse a tag that is not a stable SemVer 2.0.0 release. Scoop, Homebrew and
# Winget carry stable releases only, also when a maintainer runs the package
# workflow by hand (CTO, 2026-11-30; v0.4.0-rc1 plan, §3.10). A pre-release is
# never distributed through them; a stable release can still be distributed
# again by hand.

TAG="${TAG:?tag is required}"
VERSION="${TAG#v}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib/semver.sh
source "${SCRIPT_DIR}/lib/semver.sh"

if ! semver_valid "$VERSION"; then
  echo "Not a SemVer 2.0.0 version: ${TAG}" >&2
  exit 1
fi
if ! semver_is_stable "$VERSION"; then
  echo "Refusing a pre-release in the stable package channels: ${TAG}" >&2
  exit 1
fi
echo "Stable release: ${TAG}"
