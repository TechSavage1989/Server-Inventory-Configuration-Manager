#!/usr/bin/env bash
# Prints a fingerprint of the committed files the Windows test suite reads
# (AGENTS.md rule 85): the tree of HEAD without the files no Windows test reads.
# Two commits with the same fingerprint give the Windows suite the same input,
# so CI runs it once per fingerprint. Add a path here only when no Windows job,
# test or script reads it; when unsure, leave it in.
set -euo pipefail
index=$(mktemp)
trap 'rm -f "$index"' EXIT
export GIT_INDEX_FILE="$index"
git read-tree HEAD
if [ "${1:-}" = --linux ]; then
  # The Linux browser and agent jobs (ui, tour, disks, linuxagent) read every
  # file but release/VERSION, so their fingerprint leaves out only that.
  git rm -q --cached --ignore-unmatch -- release/VERSION >/dev/null
  git write-tree
  exit 0
fi
git rm -r -q --cached --ignore-unmatch -- \
  release/VERSION README.md DEVELOPMENT_HANDOFF.md AGENTS.md CLAUDE.md \
  docs/VALIDATION.md docs/APP_REVIEW.md docs/CODE_SIGNING.md docs/EDR-EXCLUSIONS.md \
  docs/NEW_MIGRATION_WIZARD.md docs/REPOSITORY_STANDARDS.md \
  docs/images docs/tour docs/demo docs/index.html docs/CNAME docs/.nojekyll >/dev/null
git write-tree
