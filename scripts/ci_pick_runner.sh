#!/usr/bin/env bash
# Chooses where the Windows jobs run (AGENTS.md rule 178). Prints the JSON that
# `runs-on: ${{ fromJSON(...) }}` takes: the self-hosted runner's labels, or
# "windows-latest" (GitHub's own machines).
#
#   SIMM_LABELS   repository variable SIMM_WINDOWS_RUNNER: comma-separated labels
#                 of the owner's runners (for example self-hosted,windows,simm).
#                 Empty: always GitHub's machines.
#   SIMM_MIN      repository variable SIMM_WINDOWS_RUNNER_MIN: how many of those
#                 runners must be online (default 1).
#   STATUS_TOKEN  secret RUNNER_STATUS_TOKEN: a fine-grained token for this
#                 repository with Administration read only. With it, the runners
#                 are used only while enough of them are online; without it the
#                 variable alone decides (turn it off by clearing the variable).
#   EVENT_NAME, HEAD_REPO, REPO: a pull request from another repository (a fork)
#                 never runs on the self-hosted runners, because this repository
#                 is public.
set -u
hosted='"windows-latest"'
labels=$(printf '%s' "${SIMM_LABELS:-}" | tr -d ' ')
if [ -z "$labels" ]; then echo "$hosted"; exit 0; fi
if [ "${EVENT_NAME:-}" = pull_request ] && [ "${HEAD_REPO:-}" != "${REPO:-}" ]; then
  echo "::notice title=GitHub machines::Pull requests from forks never run on the self-hosted runners." >&2
  echo "$hosted"; exit 0
fi
json=$(printf '%s' "$labels" | jq -Rc 'split(",")|map(select(length>0))')
if [ -n "${STATUS_TOKEN:-}" ]; then
  min=${SIMM_MIN:-1}
  online=$(GH_TOKEN="$STATUS_TOKEN" gh api "repos/$REPO/actions/runners?per_page=100" 2>/dev/null \
    | jq --argjson want "$json" '[.runners[]|select(.status=="online")|select([.labels[].name|ascii_downcase] as $have|all($want[]|ascii_downcase; . as $w|$have|index($w)))]|length' 2>/dev/null) || online=0
  if [ "${online:-0}" -lt "$min" ]; then
    echo "::notice title=GitHub machines::${online:-0} self-hosted runner(s) online, $min needed; the Windows jobs run on GitHub's machines." >&2
    echo "$hosted"; exit 0
  fi
  echo "::notice title=Self-hosted runners::$online runner(s) online with labels $labels; the Windows jobs run there." >&2
fi
echo "$json"
