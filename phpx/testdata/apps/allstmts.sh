#!/usr/bin/env bash
# The whole-app statement denominator. Every app/ file is required under
# --cover, so the profile holds every executable statement in app/, at zero
# unless its declaration ran. A suite's hit count divides by this total.
# Usage: allstmts.sh <phpx> <app-dir>   prints one markdown row
set -u
PHPX=$(realpath "$1"); APP=$(realpath "$2"); here=$(cd "$(dirname "$0")" && pwd)
name=$(basename "$APP"); OUT=${OUT:-/tmp/allstmts-$name}; mkdir -p "$OUT"
script="$OUT/$name.php"
{
	echo '<?php'
	printf "require_once '%s/vendor/autoload.php';\n" "$APP"
	find "$APP/app" -name '*.php' | sort | sed "s#^#require_once '#; s#\$#';#"
} > "$script"
timeout "${TIMEOUT:-900}" "$PHPX" --cover --coverfile="$OUT/all.cov" run "$script" >"$OUT/all.txt" 2>&1
status=$?
read -r ahit atot fhit ftot vhit vtot afh afs aft < <(python3 "$here/stmts.py" "$OUT/all.cov" "$APP")
printf '| `%s` | %s | %s | %s | %s |\n' "$name" "${atot:-0}" "${afs:-0}" "${aft:-0}" "$(( ${aft:-0} - ${afs:-0} ))"
exit $status
