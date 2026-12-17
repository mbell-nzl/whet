#!/bin/sh
set -eu
tag=$(git describe --tags --exact-match HEAD)
awk -v version="[${tag#v}]" '
  /^## / { if (found) exit; found = ($2 == version); next }
  /^\[.*\]: / { exit }
  found { print; if (NF) content = 1 }
  END { if (!content) exit 1 }
' CHANGELOG.md
