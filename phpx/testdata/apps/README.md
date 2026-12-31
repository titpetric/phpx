# Real apps

Five open-source Laravel and Filament apps, run through five consumer tests under php and under phpx. The results
and what they mean are in [../../docs/TESTING.md](../../docs/TESTING.md). The five tests stop at the request; each app's own
suite and the statements it executes are the measure beside them, and `cover.sh` reports both.

```sh
mkdir -p /data/apps && cd /data/apps
for r in ozdemirburak/simple-cms andrewdwallo/erpsaas SeptiawanAjiP/dewakoding-project-management realodix/urlhub akaunting/akaunting; do
  git clone --depth 1 https://github.com/$r
done
for a in */; do (cd $a && composer install --no-interaction --no-scripts --ignore-platform-reqs); done
# the production tree: the same commit with no dev dependencies
mkdir /data/apps-prod && for a in */; do mkdir /data/apps-prod/$a && (cd $a && git archive HEAD | tar -x -C /data/apps-prod/$a) \
  && (cd /data/apps-prod/$a && composer install --no-dev --no-interaction --no-scripts --ignore-platform-reqs); done
phpx/testdata/apps/run.sh bin/phpx /data/apps /data/apps-prod
```

| File | Test |
|------|------|
| `survey.sh` | 1. Parse: `phpx lint` over `app/`, `routes/`, `database/`, `config/`, `tests/`, `resources/` and the framework trees. |
| `load.php`, `load.sh` | 2. Class load: one process per class under php and phpx, `class_exists` on every class of `app/`. |
| `boot.php`, `boot.sh` | 3. Boot, 4. First request, 5. Measure: the artisan bootstrap, a `GET /` through the HTTP kernel, the statements of `app/`, the Laravel framework and all of `vendor/` that ran (`--cover`), and the classes the run declared on each runtime. |
| `cover.sh`, `stmts.py`, `mergecov.py` | 5. Measure, on the app's own suite: the suite under `--cover`, tallied in the same three trees, plus the `app/` files the run hit, the files it loaded and every `app/` file on disk. `stmts.py` reads a profile, so `boot.sh` and `cover.sh` report one denominator. `ENTRY=vendor/bin/pest` runs a Pest suite. A path that names the app's whole `tests` tree profiles every test in one run, which is the union row: no statement a second tree also ran is counted twice. `mergecov.py out.cov one.cov two.cov ...` merges per-file or per-chunk profiles with the same maximum-count rule when a suite is split across processes, as the new sprint-86 candidates were. |
| `allstmts.sh` | The whole-app denominator: requires every `app/` file under `--cover`, so the profile's `app/` total is every executable statement on disk. A suite's hit count divides by that total; the files the profile lacks have no executable statement. |

The scripts are copied into the app root for a run (phpx resolves `require` against the script's directory) and removed after.

## An app's own suite

A suite runs through the phpunit in the app's own `vendor/`. The runs below pass `--no-configuration` and put the
bootstrap and the env the file names on the command line; the DOM binding loads a `phpunit.xml` since 2026-11-27,
and the app suites are due a re-measure against it. `suite.sh <phpx> <app> <test path>` passes that env and falls
back to the minimal
[launcher](../phpunit/launcher.php) for a tree that has no `vendor/bin/phpunit`:

```sh
cd /data/apps/urlhub
APP_ENV=testing APP_KEY=base64:... DB_CONNECTION=sqlite DB_DATABASE=:memory: \
  SESSION_DRIVER=array CACHE_STORE=array QUEUE_CONNECTION=sync \
  phpx run vendor/bin/phpunit --no-configuration tests/Feature/Auth/RegisterTest.php
# or: phpx/testdata/apps/suite.sh bin/phpx /data/apps/urlhub tests/Feature/Auth/RegisterTest.php
```

On 2026-12-04 that prints `OK (13 tests, 75 assertions)` for urlhub's `RegisterTest`, where the same command under
php prints the same totals. `CACHE_DRIVER` and `CACHE_STORE` are both the in-process store, because Laravel 10 reads
the first and 11 and later the second: left at the file default, a cached page from an earlier run answers a request
and the suite runs no app code for it. `cover.sh <phpx> <app> <test path>` runs a suite under `--cover` and prints the
statements that ran in the app's `app/` tree, in `laravel/framework` and in all of vendor, and the `app/` files
the run hit, loaded and could have reached: urlhub's `tests/Feature` reaches the numbers in
[../../docs/TESTING.md](../../docs/TESTING.md#suite-statement-coverage). The statement denominator is the files the run
loaded; the file count is the whole `app/` tree, so those two answer depth inside the files reached and breadth across the app.
`allstmts.sh <phpx> <app>` requires every `app/` file under `--cover`, so the profile's `app/` total is every
executable statement on disk. The suite's hit count divides by that total to answer how much of the whole app it
ran, not only of the files it reached. `stmts.py` is the tally every script reads, so the boot, the suite and the
whole-app denominator agree.
`stmts.py <profile> <app-root> --missed` prints the `app/` files the run did
not reach, one `miss <path>` line each, which names the list behind the file
count.

The runner decides whether a suite starts at all. PHPUnit 13.4 suites run (urlhub), PHPUnit 9.5 runs
(project-management since 2026-12-04, on the bound `getopt()` and a null default read as nullable), PHPUnit 10.5
runs (akaunting since 2026-12-06: `tests/Feature/Common/ReportsTest` passes 9 of 9, `ItemsTest` 10 of 10 and
`TabPinTest` 1 of 1 at php's totals), and a Pest 3.8 suite runs too since 2026-11-27: erpsaas's 48 tests execute
and each stops at the app's `NumberFormatter`, which needs intl. akaunting's whole `tests/Feature/Common`
directory (53 tests; php runs it in 1:31) runs in one phpx process in 42:17 at 2.92 GB, 51 tests passing and 2
errors on the intl dashboards; the host value frees with its object, so one case holds about 280 MB live and each
extra case adds about 30 MB. The PDF render runs to the serializer, and the spreadsheet export writes through
ZipStream and ZipArchive and reads back through SimpleXML. The per-project verdicts are in
[../../docs/TESTING.md](../../docs/TESTING.md#the-apps-own-suites).
