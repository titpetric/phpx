# bench

A comparison of one workload written two ways: `flat.php` in phpscript's style (two unrelated classes), `oop.php` in phpx's (an interface, an abstract base, a trait, `extends`, `parent::`, `static::`). Both build 200,000 shapes and print the same sum, which php prints too. `./run.sh [binary]` takes the best of three.

`./upstream.sh [phpx] [phpscript]` adds the runtime the fork came from. It builds
`upstream/main` from this checkout when no phpscript binary is given, and answers one question the php column
cannot: what the fork costs over phpscript on the flat program, and what it buys that phpscript refuses.

| Run (2026-12-06, `-tags phpx`, interpreter, best of 3) | php | phpscript | phpx |
|---|---:|---:|---:|
| `flat.php` | 66 ms | 629 ms | 936 ms |
| `oop.php` | 69 ms | refused | 1095 ms |

phpscript refuses `oop.php` at line 4, `interface Shape { function area(): float; }`, with `expected "(", got
3("name")`. The OOP program is the one feature this table cannot time on upstream: there is no run to time. The
fork runs both and prints php's sum on both.

The fork is **49% slower than phpscript on the flat program**, which uses none of the fork's features. The
inheritance, trait and `static::` machinery costs phpx about 17% over its own flat program, where php pays 5%. The
engine declines `extends`, traits and a destructor, so `oop.php` has no bytecode path; that is the next lever, and
it would move the 1.1 s and not the 0.07 s.

The quiet-mode suspend added to every call on 2026-12-06, which clears the flag an `isset()`
argument sets before a callee body runs, was measured against a build without it: best-of-three
runs put `oop.php` at 1,095 ms against 1,100-1,113 ms and `flat.php` at 931-951 ms against
944-945 ms. The difference is inside the run-to-run spread, so the closure the suspend allocates
per call stays; a guard that allocates nothing only when the flag is clear would buy nothing this
table can see.
