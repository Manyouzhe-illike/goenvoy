#!/usr/bin/env bash
# Planted cases for the commit-msg hook: the run line of lefthook.yml judges a message file.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

# Why: read the line the hook runs, so the test cannot drift from lefthook.yml.
RUN="$(awk '
  /^[^ #]/ { stage = ($0 ~ /^commit-msg:/); cmd = 0; next }
  stage && /^    [^ ]/ { cmd = ($0 ~ /^    message-policy:/); next }
  stage && cmd && /^      run: / { sub(/^      run: /, ""); print; exit }
' "$ROOT/lefthook.yml")"
[ -n "$RUN" ] || { echo "FAIL: commit-msg / message-policy run line missing in lefthook.yml" >&2; exit 1; }
case "$RUN" in *'{1}'*) ;; *) echo "FAIL: run line has no {1}: $RUN" >&2; exit 1 ;; esac
echo "ok   hook run line: $RUN"

# Why: the policy exempts one unbreakable word, so the line is words, 72 columns in all.
line72="$(printf 'abcdefg %.0s' $(seq 1 8))abcdefgh"
# write_message writes a signed message with the given body line to a file.
write_message() { # $1 file, $2 body line
  printf 'feat: add example\n\nShort first line.\n%s\n\nSigned-off-by: Example Person <person@example.com>\n' "$2" >"$1"
}
write_message "$WORK/good.txt" "$line72"
write_message "$WORK/wide.txt" "${line72}x"

# engine_installed reports whether engine.sh finds an engine without installing one: its cache or PATH.
engine_installed() {
  local cached
  for cached in "${XDG_CACHE_HOME:-${HOME:-}/.cache}"/praetor/engine/*/{praetorctl,standardsctl}{,.exe}; do
    [ -x "$cached" ] && return 0
  done
  command -v praetorctl >/dev/null 2>&1 || command -v standardsctl >/dev/null 2>&1
}
if ! engine_installed; then
  echo 'skip good, wide: no engine in the hook cache or on PATH; CI runners install none, the lefthook.yml reading above still ran'
  exit 0
fi

# run_line runs the hook line from the repository root; the message file is one argument, so its path may hold spaces.
run_line() { (cd "$ROOT" && sh -c "${RUN//\{1\}/\"\$1\"}" sh "$1" 2>&1); }

if out="$(run_line "$WORK/good.txt")"; then echo "ok   good: exit 0"; else
  echo "FAIL good: expected exit 0: $out" >&2; exit 1
fi
if out="$(run_line "$WORK/wide.txt")"; then
  echo "FAIL wide: expected non-zero exit: $out" >&2; exit 1
fi
case "$out" in *"73 columns"*) echo "ok   wide: non-zero, names 73 columns" ;; *)
  echo "FAIL wide: output does not name 73 columns: $out" >&2; exit 1 ;; esac
