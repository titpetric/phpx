# phpx documentation

The fork's own documentation tree. Upstream owns `docs/`, and a follow writes upstream's version over it; a page under `phpx/` survives every follow.

| Page                                     | What it holds                                                                                              |
|------------------------------------------|------------------------------------------------------------------------------------------------------------|
| [AREAS.md](AREAS.md)                     | every area, its path, what settles it, and the sprint rows with previous and next                          |
| [TESTING.md](TESTING.md)                 | the current compatibility measure: the five apps, the framework shims, phpunit, and what each number means |
| [MEASUREMENTS.md](MEASUREMENTS.md)       | statement coverage per fixture area and per phpunit file                                                   |
| [FLATSTACK-WALLS.md](FLATSTACK-WALLS.md) | what the bytecode engine needs before a phpunit suite runs natively                                        |
| [CHANGELOG.md](CHANGELOG.md)             | user requests and the work in flight, newest first                                                         |

The compatibility table a reader meets first is the root [README.md](../../README.md), written from [README.phpx.md](../../README.phpx.md). The root [CHANGELOG.md](../../CHANGELOG.md) records the upstream follows and the migration steps; this tree's [CHANGELOG.md](CHANGELOG.md) records the requests and the work.
