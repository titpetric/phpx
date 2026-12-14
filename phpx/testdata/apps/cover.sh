#!/usr/bin/env bash
# Test 5, the app's own suite: runs a suite under phpx with a statement
# profile and tallies what ran in app/, the Laravel framework and vendor/.
# Usage: cover.sh <phpx> <app-dir> <test path> [phpunit args...]
# Prints one markdown row and leaves the profile and the suite output in $OUT
# (default /tmp/cover-<app>).
set -u
PHPX=$(realpath "$1"); APP=$(realpath "$2"); shift 2
here=$(cd "$(dirname "$0")" && pwd)
name=$(basename "$APP"); slug=$(printf '%s' "${1:-tests}" | tr '/ ' '__')
OUT=${OUT:-/tmp/cover-$name-$slug}; mkdir -p "$OUT"
cd "$APP" || exit 1
entry=${ENTRY:-vendor/bin/phpunit}
if [ ! -f "$entry" ]; then
	entry=phpx_launcher.php
	cp "$here/../phpunit/launcher.php" "$entry" || exit 1
fi
APP_ENV=${APP_ENV:-testing} \
APP_KEY=${APP_KEY:-base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=} \
DB_CONNECTION=${DB_CONNECTION:-sqlite} \
DB_DATABASE=${DB_DATABASE:-:memory:} \
SESSION_DRIVER=${SESSION_DRIVER:-array} \
CACHE_STORE=${CACHE_STORE:-array} \
CACHE_DRIVER=${CACHE_DRIVER:-array} \
QUEUE_CONNECTION=${QUEUE_CONNECTION:-sync} \
MAIL_MAILER=${MAIL_MAILER:-array} \
BCRYPT_ROUNDS=${BCRYPT_ROUNDS:-4} \
	timeout "${TIMEOUT:-1800}" "$PHPX" --cover --coverfile="$OUT/suite.cov" run "$entry" --no-configuration "$@" >"$OUT/suite.txt" 2>&1
status=$?
[ "$entry" = phpx_launcher.php ] && rm -f "$entry"
read -r ahit atot fhit ftot vhit vtot afh afs aft < <(python3 "$here/stmts.py" "$OUT/suite.cov" "$APP")
echo "| \`$name\` | ${ahit:-0} / ${atot:-0} | ${fhit:-0} / ${ftot:-0} | ${vhit:-0} / ${vtot:-0} | ${afh:-0} / ${afs:-0} / ${aft:-0} |"
exit $status
