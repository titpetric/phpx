# loop

The interpreter's short paths, measured in one loop. `app_loop.php` runs 300,000 iterations of an int accumulation, a typed function call, a modulo test and a property increment. It reaches no extension and writes one line, so a difference is the interpreter.

`run.sh` hands the app to [the oop bench's measure.py](../oop/measure.py), which pins one CPU and reports the median and the minimum of N runs. `--phpx` names the binary. To compare two phpx builds, run it once per binary and read the two tables.

## Running

```sh
phpx/bench/loop/run.sh --phpx bin/phpx
phpx/bench/loop/run.sh --phpx /tmp/phpx-before --runs 6
```

## What it answers, 2026-12-10

php 8.4, 10 runs, one core. The baseline is the commit before sprint 42.

| stack           | median   | min      | peak RSS   | output      |
|-----------------|----------|----------|------------|-------------|
| php             | 46.2 ms  | 45.5 ms  | 38,960 KiB | reference   |
| phpx `6e23ba06` | 766.2 ms | 757.4 ms | 32,556 KiB | same as php |
| phpx `dfb54ce6` | 583.9 ms | 571.5 ms | 30,260 KiB | same as php |

Sprint 42 answers the loop in 24% less wall time and 7% less peak RSS. The changes are the small-int box, the arithmetic fast path, the direct evaluator, the hook-class cache, the canonical argument binding, the scalar default on `new`, the shared class-name box and the deadline read.
