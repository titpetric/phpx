#!/usr/bin/env bash
#
# Times the interpreter's short paths under php and phpx: an int accumulator,
# a typed function call, a modulo test and a property increment in one loop.
# The harness is the oop bench's measure.py, which pins a CPU and reports the
# median and the minimum of N runs.
#
#   phpx/bench/loop/run.sh --phpx bin/phpx
#   phpx/bench/loop/run.sh --phpx /tmp/phpx-before --runs 6
#
# To compare two phpx builds, run it once per binary and read the two tables.
set -u -o pipefail

here="$(cd "$(dirname "$0")" && pwd)"
exec python3 -I "${here}/../oop/measure.py" --apps "${here}/app_loop.php" "$@"
