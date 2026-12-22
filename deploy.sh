#!/usr/bin/env bash
# Copies build/curiovault to the tablet's AppLoad folder over SSH, on Linux and
# macOS; uploads a settings file only when one is named. Close CurioVault on
# the tablet first. The steps are the shared module's deploy-app.sh.
#
#   ./deploy.sh <tablet address> [settings file]
set -euo pipefail
[ "$#" -ge 1 ] || { echo 'Usage: ./deploy.sh <tablet address> [settings file]'; exit 1; }
here=$(cd "$(dirname "$0")" && pwd)
common=$("$here/common.sh")
exec "$common/deploy-app.sh" "$here" curiovault curiovault "$1" "${2:-}"
