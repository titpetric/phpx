#!/usr/bin/env bash
# Runs an app's own phpunit test files through the phpunit in its vendor tree.
# The DOM binding loads a phpunit.xml since 2026-11-27; the app suites here pass
# --no-configuration and the env that file names on the command line, which is
# what every number in ../../docs/TESTING.md was measured with.
#
# CACHE_DRIVER and CACHE_STORE name the same store: Laravel 10 reads the first
# and 11 and later the second. Either left at the file default lets a cached
# report from an earlier run answer a request, so the request runs no app code
# and its events never fire; both are set to the in-process array store here.
# Usage: suite.sh <phpx> <app-dir> <test path> [phpunit args...]
set -u
PHPX=$(realpath "$1"); APP=$(realpath "$2"); shift 2
here=$(cd "$(dirname "$0")" && pwd)
cd "$APP" || exit 1
entry=${ENTRY:-vendor/bin/phpunit}
if [ ! -f "$entry" ]; then
	# A tree without phpunit's entry script runs the launcher, which calls the
	# application directly and skips the extension gate.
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
	"$PHPX" run "$entry" --no-configuration "$@"
status=$?
[ "$entry" = phpx_launcher.php ] && rm -f "$entry"
exit $status
