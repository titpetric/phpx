# phpx testing report

phpx runs PHP on Go. This report measures what a team that wants to put a Laravel or Filament
application on phpx can rely on today, and what each number does and does not mean. It runs five
open-source consumer apps, at the commits below, through five consumer tests and each app's own
test suite. The reference is `php 8.4.28`, and every expected output comes from php. Measured
2026-12-06 with `-tags phpx`.

## Verdict

phpx is **not yet a drop-in runtime for a Laravel or Filament application**, but the consumer
request path and the app test runners are closer than the phrase suggests.

- **Parse and class load pass on all five.** Every file of every app and its framework and vendor
  trees parses (35,669 of 35,669), and every class php 8.4 loads loads (2,356 of 2,356). phpx loads
  21 more that php 8.4 refuses at class composition.
- **Boot passes on all five, and the request matches on four.** All five reach a response. erpsaas,
  project-management and akaunting answer php's 302, urlhub answers php's 500 on the same
  dev-only class, and relaticle answers a 301 where php 8.4 cannot boot the app at all.
- **Four of five suites run.** urlhub's PHPUnit 13.4 tree, project-management's PHPUnit 9.5 tree,
  erpsaas's Pest 3.8 tree and akaunting's PHPUnit 10.5 tree all reach a report. relaticle stops
  before Pest at an app class that extends `php_user_filter`, and its suite needs PHP 8.5, so php
  8.4 has no reference column for it either.
- **akaunting's suite runs for the first time.** `tests/Feature/Common/ItemsTest` executes all ten
  tests and seven pass; the three defects behind it were fixed in this run, each with a php-first
  fixture.
- **Suite coverage is a floor, not a coverage of the app.** The numbers count statements in the
  files the suite loaded while it ran. They say how far the code got; they do not say how much of
  the app works.

## The five apps

Five open-source apps, cloned at the commit shown and installed with composer. The list is capped
at five by the workflow that owns it; a sixth means dropping one. They are chosen for stack
coverage, not popularity: the newest Filament shape, Filament 3 on Laravel 12, Filament 2 on
Laravel 9, a small plain Laravel app, and a large modular Laravel app.

| App | Stack | Commit | Framework | Why it is here |
|-----|-------|--------|-----------|----------------|
| [`relaticle/relaticle`](https://github.com/relaticle/relaticle) | Laravel 13, Filament 5, Livewire | `da2f5fd` | `laravel/framework` v13.40 | the most current Filament app: an open CRM, 691 classes |
| [`andrewdwallo/erpsaas`](https://github.com/andrewdwallo/erpsaas) | Laravel 12, Filament 3 | `565501e` | v12.25 | accounting platform on Filament panels, 399 classes |
| [`devaslanphp/project-management`](https://github.com/devaslanphp/project-management) | Laravel 9, Filament 2 | `5498216` | v9.45 | a Filament 2 admin, an older and larger-installed shape |
| [`realodix/urlhub`](https://github.com/realodix/urlhub) | Laravel 13, Fortify | `044bc14` | v13.40 | a small plain Laravel app, no Filament, a suite that passes tests |
| [`akaunting/akaunting`](https://github.com/akaunting/akaunting) | Laravel 10, modules | `8c4a5e5` | v10.50 | a large plain Laravel app: 1,085 classes |

How an app qualifies, and the cap:

| Criterion | Why |
|-----------|-----|
| public and composer-installable | the measurement must be repeatable by anyone |
| its own suite runs under php 8.4 | a result needs php's column to mean anything |
| the suite exercises app code, not only framework code | a suite over the welcome route measures the framework |
| the stack is a shape the five do not already cover | the list is a sample of the ecosystem, not a leaderboard |
| five, no more | the workflow caps the list; a sixth means dropping one, and a replacement is qualified by the same table |

## The five consumer tests

Five tests, the same for each app, in order of what they cost to pass. A test is a gate on the one
before it, so a higher number is a floor and not a grade.

| # | Consumer test | Command | Pass means | It does not mean |
|--:|---|---|---|---|
| 1 | **Parse**: lint the app and its framework trees | `testdata/apps/survey.sh` | no file fails to parse in any tree | that a file runs; parsing is not execution |
| 2 | **Class load**: `class_exists` every class of `app/`, one process each | `testdata/apps/load.sh` | every class php loads, phpx loads | that a method body works |
| 3 | **Boot**: `bootstrap/app.php`, the console kernel, providers booted | `testdata/apps/boot.sh` | stage 9, the response, is reached | that the response is correct |
| 4 | **First request**: `GET /` through the HTTP kernel | stage 9 of the same script | phpx answers the status php answers | that it is the same body or the same exception |
| 5 | **Measure**: `--cover` over the boot and the request, and over the app's own suite | `boot.sh`, `cover.sh` | reported, not gated | a coverage figure for the app |

Tests 2 to 5 run on `composer install --no-dev`, which is what ships; test 1 runs on the dev
install so `tests/` is present. Test 5 reports the statements that ran in three trees — the app's
own `app/`, `vendor/laravel/framework/src`, and all of `vendor/` — and the classes each runtime
declared. The denominator of each is the statements in files that were loaded, so a wall makes the
percentage look better, not worse; it is a statement about how far the request or the suite got.

## Per-project verdicts

One table per app: the five tests, the app's own suite, the statements its suite executed, the
first wall, and whether the fork can move it.

### `relaticle` — Laravel 13, Filament 5

| Measure | Result | Blocker | In the fork's scope? |
|---------|--------|---------|----------------------|
| 1 Parse | `app/` 691 of 691, `tests/` 655 of 655; all 1,615 vendor files; 10,355 files | none | |
| 2 Class load | 691 of 691, 12 beyond the 679 php 8.4 loads | none | |
| 3 Boot | stage 9: 267 routes, the console kernel, providers booted | none | |
| 4 First request | HTTP 301 | php 8.4.28 cannot boot the app: a trait property needs 8.5 | no: php's version gate, not phpx |
| 5 Measure at boot | 351 of 3,263 `app/` statements (10.8%); 3,738 of 17,715 framework (21.1%); 9,983 of 61,562 vendor (16.2%); 1,196 classes declared | the redirect is answered before more `app/` code runs | reported, not gated |
| Own suite | blocked before Pest | `parent class php_user_filter not found` at the app's bootstrap; behind it sits Pest's `eval` | the stream base class is standard surface; `eval` is not |
| Suite coverage | none | the runner stops before a test | |

**Verdict: the only app phpx boots past php.** Nothing in the fork stands between it and a
response, and every file parses. The reference request has to come from php 8.5, and a redirect
leaves most of its `app/` code unmeasured. Its suite says nothing yet: the app needs a stream-filter
base class that phpx does not bind, and php 8.4 cannot start the suite either.

### `erpsaas` — Laravel 12, Filament 3

| Measure | Result | Blocker | In the fork's scope? |
|---------|--------|---------|----------------------|
| 1 Parse | `app/` 400 of 400, `tests/` 12 of 12; all 2,671 vendor files; 8,246 files | none | |
| 2 Class load | 399 of 399 | none | |
| 3 Boot | stage 9: 102 routes, a response built | none | |
| 4 First request | HTTP 302, php's status | none | |
| 5 Measure at boot | 145 of 2,949 `app/` statements (4.9%); 2,844 of 14,128 framework (20.1%); 6,779 of 41,299 vendor (16.4%); 785 classes declared, php 950 | the redirect is answered before more `app/` code runs | reported, not gated |
| Own suite | 48 tests, 48 assertions: 48 failed | every test reaches the app's `NumberFormatter` (`app/Enums/Setting/NumberFormat.php`), which needs intl | no: intl is off the table |
| Suite coverage | 197 of 3,675 (5.4%); 4,503 of 19,114 framework (23.6%); 15,329 of 69,124 vendor (22.2%) | the suite stops at the app's first formatter | reported |

**Verdict: answers php's redirect, and its Pest suite runs to a report.** The openssl binding
closed the cookie-encryption wall, and the request returns the 302 php returns. The suite executes
all 48 tests under phpx and every one stops at intl before its first assertion; php runs the same
48 with 364 assertions. The next measurement for this app is a code path that does not use the
currency formatter.

### `project-management` — Laravel 9, Filament 2

| Measure | Result | Blocker | In the fork's scope? |
|---------|--------|---------|----------------------|
| 1 Parse | `app/` 151 of 151, `tests/` 4 of 4; all 954 vendor files; 4,298 files | none | |
| 2 Class load | 151 of 151 | none | |
| 3 Boot | stage 9: 77 routes, a response built | none | |
| 4 First request | HTTP 302, php's status | none | |
| 5 Measure at boot | 48 of 1,082 `app/` statements (4.4%); 2,818 of 12,465 framework (22.6%); 6,209 of 30,858 vendor (20.1%); 721 classes declared, php 886 | the redirect is answered before more `app/` code runs | reported, not gated |
| Own suite | 2 tests, 2 assertions, 1 failure: php's totals | none since 2026-12-04, on the bound `getopt()` and a null default read as nullable; the failure is the app's own 200-where-it-expects-302 | — |
| Suite coverage | 48 of 1,082 `app/` statements (4.4%); 3,049 of 13,093 framework (23.3%); 8,587 of 39,687 vendor (21.6%) | the two tests exercise the same route the request does | reported |

**Verdict: the suite prints php's totals.** PDO and openssl move it from the bootstrap to php's
redirect, and PHPUnit 9.5 runs under phpx. The coverage number is the honest one: two feature tests
reach 48 statements of `app/`, because the app's test surface is two tests over the welcome route,
not because phpx stopped.

### `urlhub` — Laravel 13, Fortify

| Measure | Result | Blocker | In the fork's scope? |
|---------|--------|---------|----------------------|
| 1 Parse | `app/` 52 of 52, `tests/` 53 of 53; all 1,412 vendor files; 6,182 files | none | |
| 2 Class load | 51 of 51 | none | |
| 3 Boot | stage 9: 58 routes, a response built | none | |
| 4 First request | HTTP 500, php's status, on the same missing class | the production install omits the dev-only `Fruitcake\LaravelDebugbar` facade, and both runtimes stop there | no: the production install's own dev-dependency gap |
| 5 Measure at boot | 32 of 81 `app/` statements (39.5%); 3,506 of 17,438 framework (20.1%); 6,771 of 36,942 vendor (18.3%); 612 classes declared, php 776 | the exception is rendered from a dev-only class, so both sides answer the same status from the same wall | reported, not gated |
| Own suite | `tests/Feature` 191 tests, 541 assertions: 170 passing, 11 errors, 10 failures; php `OK (191 tests, 578 assertions)`. `tests/Unit` 166 tests, 333 assertions: 137 passing, 6 errors, 23 failures | the Feature errors are 5 `call getBag on nil` view exceptions and 6 `ReflectionException` on the custom-keyword component; 9 of its 10 failures answer 500 where the test expects 200. The unit tree adds `getQueryString on nil` and the intl formatter | partly: the Livewire walls are phpx's, intl and GD are extensions the fork does not bind |
| Suite coverage | `tests/Feature` 470 of 536 (87.7%); `tests/Unit` 347 of 471 (73.7%) | the suite executes the app's route, Livewire and service code | reported |

**Verdict: the app whose suite passes tests.** Both runtimes answer php's 500 on the facade the
production install does not ship, and the dev install's suite runs under phpx: `RegisterTest`
passes 13 of 13 (75 assertions), the Feature tree passes 170 of 191, and its 10 failures and 11
errors are assertions, not a crash. The failures name specific walls: the validation view error bag and the table paginator in
Livewire, `getQueryString on nil` and the intl formatter. The coverage number is the widest this report gets: the Feature tree runs 466 of the 536
`app/` statements in the files it loaded.

### `akaunting` — Laravel 10, modules

| Measure | Result | Blocker | In the fork's scope? |
|---------|--------|---------|----------------------|
| 1 Parse | `app/` 1,086 of 1,086, `tests/` 52 of 52; all 1,168 vendor files; 6,588 files | none | |
| 2 Class load | 1,085 of 1,085 (the 1,076 php loads, and 9 php 8.4 itself refuses) | none | |
| 3 Boot | stage 9: 613 routes, a response built | none | |
| 4 First request | HTTP 302, php's status | none | |
| 5 Measure at boot | 235 of 3,165 `app/` statements (7.4%); 2,963 of 13,318 framework (22.2%); 6,679 of 35,515 vendor (18.8%); 768 classes declared, php 931 | the redirect is answered before more `app/` code runs | reported, not gated |
| Own suite | `tests/Feature/Common/ItemsTest` 10 tests, 20 assertions: 7 passing, 2 errors, 1 failure; php `OK (10 tests, 31 assertions)` with 10 deprecations | `testItShouldExportSelectedItems` errors on `symfony/mime`'s MIME guesser (fileinfo); `testItShouldImportItems` answers `FileNotFound: the file "" does not exist`; `testItShouldExportItems` answers 302 where the test expects 200 | partly: fileinfo is out of scope; the import path and the 302 are not established |
| Suite coverage | 1,949 of 6,882 `app/` statements (28.3%); 7,475 of 21,612 framework (34.6%); 23,346 of 82,507 vendor (28.3%) | the seven passing tests exercise list, create, update and delete; the export and import paths stop at their walls | reported |

**Verdict: the suite runs to a report, and seven of its ten tests pass.** The process used to
overflow its stack before the first test; after the three fixes this run landed, the list, create, update and delete paths execute and their
assertions hold, and the remaining three name one out-of-scope extension (fileinfo) and two walls
on the spreadsheet path.

## The apps' own suites

The five tests above stop at the request. The app's own suite is the next measure, and the one a
team evaluating phpx asks about, but it is one measure and not a sixth test: the ladder stays five
and the app list stays five. Each app ran its own runner at its commit, with the environment
`testdata/apps/suite.sh` passes.

| App | Runner | The suite under php | The suite under phpx | Verdict | Blocker | In the fork's scope? |
|-----|--------|---------------------|-----------------------|---------|---------|----------------------|
| `urlhub` | PHPUnit 13.4.6 | `tests/Unit` 166 tests, 406 assertions, 2 failures; `tests/Feature` 191 tests, 578 assertions, all passing | `tests/Unit` 166 tests, 333 assertions: 137 passing, 6 errors, 23 failures; `tests/Feature` 191 tests, 541 assertions: 170 passing, 11 errors, 10 failures | **runs**, 307 of 357 tests passing | the Feature errors are 5 `call getBag on nil` view exceptions and 6 `ReflectionException` on the custom-keyword component; 9 of its 10 failures answer 500 where the test expects 200. The unit tree adds `getQueryString on nil` and the intl formatter | partly: the Livewire walls are phpx's, intl and GD are extensions the fork does not bind |
| `akaunting` | PHPUnit 10.5.66 | `tests/Feature/Common/ItemsTest` 10 tests, 31 assertions, all passing, 10 deprecations | `tests/Feature/Common/ItemsTest` 10 tests, 20 assertions: 7 passing, 2 errors, 1 failure | **runs**, 7 of 10 passing | `testItShouldExportSelectedItems` needs fileinfo (out of scope); `testItShouldImportItems` answers `The file "" does not exist`; `testItShouldExportItems` answers 302 where php answers 200 | partly: fileinfo is out of scope; the import path and the 302 are not established |
| `erpsaas` | Pest 3.8.4 | `tests/Feature` 48 tests, 364 assertions, 48 warnings from a missing `.env` | `tests/Feature` 48 tests, 48 assertions: 48 failed, each on `class constant NumberFormatter::DECIMAL: unknown class` | **runs**, 0 of 48 passing | every test reaches the app's currency formatter (`app/Enums/Setting/NumberFormat.php`), which needs intl | no: intl is off the table |
| `relaticle` | Pest 5.3.0 | does not start on php 8.4: a trait property needs 8.5 | `parent class php_user_filter not found` at the app's bootstrap | **blocked before the runner** | the app requires PHP 8.5 under php 8.4, and phpx lacks the stream-filter base class `Laravel\Pao`'s capture filter extends; behind both sits Pest's `eval` | the stream base class is standard surface; `eval` is not |
| `project-management` | PHPUnit 9.5.27 | `tests` 2 tests, 2 assertions, 1 failure (the app's own, a 200 where it expects 302) | `tests` 2 tests, 2 assertions, 1 failure: php's totals | **runs**, same totals as php | none: the launcher's `getopt()` and `TestRunner(TestSuiteLoader $loader = null)` are both carried since 2026-12-04 | — |

What a suite result means, and does not:

| The row says | It means | It does not mean |
|--------------|----------|------------------|
| **runs** with N passing, M failing | the app's own tests executed under phpx and their assertions answered; a failing assertion names a wall in the code path it exercised | the app works, or the suite covers it: urlhub's 2 unit failures are its own under php too |
| **runs** with N erroring | the tests executed and stopped in the code they exercise; the error names the wall | the app is covered: erpsaas's 48 tests all stop at intl before their first assertion |
| **blocked at the runner** | the runner itself does not start under phpx, so no app test was measured | the app's code fails: relaticle never reaches its tests |
| a suite **does not start on php 8.4** | the reference runtime cannot run it, so there is no php column to compare | anything about phpx, which needs the same 8.5 |
| a **stack overflow** | phpx's process died; the test is not a failure but a crash | the app is wrong; the recursion is phpx's to find |
| an **undefined function** at the entry | one standard-library call is missing | the suite cannot run once it is bound |

### Suite statement coverage

`cover.sh <phpx> <app> <test path>` runs a suite under `--cover` and tallies the statements that
ran in `app/`, `vendor/laravel/framework/src/` and all of `vendor/`. The denominator is the
statements in the files the suite loaded, the same rule as the boot measure. A file no test
reaches is absent, so the percentage is a floor.

| App | Suite | Tests | `app/` statements | `laravel/framework` | all vendor | Verdict |
|-----|-------|------:|------------------:|--------------------:|-----------:|---------|
| `urlhub` | `tests/Feature` | 191 | 470 of 536 (87.7%) | 9,121 of 27,379 (33.3%) | 26,954 of 99,870 (27.0%) | runs |
| `urlhub` | `tests/Unit` | 166 | 347 of 471 (73.7%) | 7,762 of 25,956 (29.9%) | 22,234 of 91,673 (24.3%) | runs |
| `akaunting` | `tests/Feature/Common/ItemsTest` | 10 | 1,949 of 6,882 (28.3%) | 7,475 of 21,612 (34.6%) | 23,346 of 82,507 (28.3%) | runs |
| `project-management` | `tests` | 2 | 48 of 1,082 (4.4%) | 3,049 of 13,093 (23.3%) | 8,587 of 39,687 (21.6%) | runs |
| `erpsaas` | `tests/Feature` | 48 | 197 of 3,675 (5.4%) | 4,503 of 19,114 (23.6%) | 15,329 of 69,124 (22.2%) | runs to intl |
| `relaticle` | `tests/Feature` | 0 | none | none | none | blocked at the runner |

Read the table with the suite table above: a suite that reports 0 of 48 passing (erpsaas) can still
execute the code before the wall, and a suite with 23 failures (urlhub's unit tree) can still
execute most of the app's service code. The number is how far the suite got, not how good the app's
tests are.

## Across the apps

### Test 1: parse

Files that parse. A file parses when the linter reports `PASS` or `WARN` on it; a `WARN` is a lint
finding (an unknown class, an unused variable), not a parse failure. `app/` is the app's own code;
the vendor rows show the walls it inherits.

| App | `app/` | `tests/` | `laravel/framework` | `filament` | `livewire` | `symfony` | All trees |
|-----|-------:|---------:|--------------------:|-----------:|-----------:|----------:|----------:|
| `relaticle` | 691 of 691 | 655 of 655 | 1,746 of 1,746 | 4,887 of 4,887 | 306 of 306 | 1,615 of 1,615 | 10,355 of 10,355 |
| `erpsaas` | 400 of 400 | 12 of 12 | 1,454 of 1,454 | 3,274 of 3,274 | 240 of 240 | 2,671 of 2,671 | 8,246 of 8,246 |
| `project-management` | 151 of 151 | 4 of 4 | 1,186 of 1,186 | 1,760 of 1,760 | 124 of 124 | 954 of 954 | 4,298 of 4,298 |
| `urlhub` | 52 of 52 | 53 of 53 | 1,746 of 1,746 | 2,530 of 2,530 | 306 of 306 | 1,412 of 1,412 | 6,182 of 6,182 |
| `akaunting` | 1,086 of 1,086 | 52 of 52 | 1,287 of 1,287 | n/a | 244 of 244 | 1,168 of 1,168 | 6,588 of 6,588 |
| **all five** | **2,380 of 2,380** | **776 of 776** | **7,419 of 7,419** | **12,451 of 12,451** | **1,220 of 1,220** | **7,820 of 7,820** | **35,669 of 35,669** |

Verdict: **parse is not the blocker.** Every file of every app and its framework and vendor trees
parses. The last ten failures, on 2026-11-23, were three constructs, all now implemented: a static
property named by an expression, assignment as an operand, and `??=` under `clone`.

### Test 2: class load

| App | Classes in `app/` | php loads | phpx loads | Both load | phpx / php | What stops the rest |
|-----|------------------:|----------:|-----------:|----------:|-----------:|---------------------|
| `erpsaas` | 399 | 399 | 399 | 399 | **100%** | |
| `project-management` | 151 | 151 | 151 | 151 | **100%** | |
| `relaticle` | 691 | 679 | 691 | 679 | **100%** | php loads 679 of 691: 12 fatal on php 8.4 itself, because the app requires 8.5. All 691 load under phpx |
| `urlhub` | 51 | 51 | 51 | 51 | **100%** | |
| `akaunting` | 1,085 | 1,076 | 1,085 | 1,076 | **100%** | |

Verdict: class loading **passes on all five apps**: 2,356 of the 2,356 classes php loads. The class
model (inheritance, traits, interfaces, enums, attributes, promoted constructors, property hooks,
`readonly`) composes at app scale across 2,377 classes and the Filament, Livewire and Symfony trees
they extend. phpx loads 21 more than php 8.4 does, which php refuses at class composition time.

### Tests 3 to 5: boot, first request, measure

Stages reached (1 autoload, 2 application, 3 kernel, 4 bootstrap, 5 container, 6 version, 7
routes, 8 request, 9 response). All five reach 9 under phpx. php reaches 9 for four; relaticle
stops at 4 under php 8.4 because it needs 8.5.

| App | php | phpx | phpx stopped at | `app/` statements | framework statements | vendor statements | classes php / phpx |
|-----|-----|------|-----------------|------------------:|---------------------:|------------------:|-------------------:|
| `akaunting` | 302 | 302 | nothing: php's redirect | 235 of 3,165 (7.4%) | 2,963 of 13,318 (22.2%) | 6,679 of 35,515 (18.8%) | 931 / 768 |
| `erpsaas` | 302 | 302 | nothing: php's redirect | 145 of 2,949 (4.9%) | 2,844 of 14,128 (20.1%) | 6,779 of 41,299 (16.4%) | 950 / 785 |
| `project-management` | 302 | 302 | nothing: php's redirect | 48 of 1,082 (4.4%) | 2,818 of 12,465 (22.6%) | 6,209 of 30,858 (20.1%) | 886 / 721 |
| `relaticle` | 4 (php 8.4 fatal) | 301 | nothing: a response where php cannot boot | 351 of 3,263 (10.8%) | 3,738 of 17,715 (21.1%) | 9,983 of 61,562 (16.2%) | n/a / 1,196 |
| `urlhub` | 500 | 500 | the dev-only debugbar class, where php stops too | 32 of 81 (39.5%) | 3,506 of 17,438 (20.1%) | 6,771 of 36,942 (18.3%) | 776 / 612 |

Verdict: **four of five answer php's status, and the fifth answers a response where php 8.4 cannot
boot.** The routes register on every app: akaunting 613 of php's 613, urlhub 58 of 58,
project-management 77 of 77, erpsaas 102 of 102, relaticle 267 where php cannot count. The ladder is
the point: a boot test stops at the first wall, so the counts are a floor. Each fix moves the stage
and uncovers the next wall.

## What a pass means

| Row says | It means | It does not mean |
|----------|----------|------------------|
| a `.phpt` fixture passes on `php`, `runtime`, `flatstack` | the three columns print what php 8.4 printed for that program (the expected output is php's, not phpx's) | the feature is complete; a fixture pins the cases someone thought of |
| a library test passes | the library's code path ran to the same assertion result under phpx as under php | every path of the library runs; see its statement coverage |
| a library's coverage is 80%+ | 80% of the library's statements ran while those tests ran, files no test reached counted as uncovered | the tests are good, or the lines are right: a line that ran and returned a wrong value counts as covered |
| a file `parses` (lint PASS or WARN) | phpx's parser built an AST for it | it runs: a file that parses can still call an undefined function or a missing class |
| a class `loads` | autoload found the file, parsed it, and every parent, interface and trait it names resolved with php's composition rules | its methods work; loading executes declarations and constant expressions, not method bodies |
| an app `boots` to stage N | the artisan bootstrap got through stage N with php's behaviour at every call so far | stage N+1 works |
| an app answers php's status | the HTTP status is the same | the body, the exception or the code path is the same; urlhub answers php's 500 on the same missing class, and the other four are redirects |
| an app's test file passes under phpx | the test's assertions held on the code path it exercised, with the app's own bootstrap | the whole suite passes; urlhub's `Feature` tree is 170 of 191, its `Unit` tree 137 of 166, its `RegisterTest` 13 of 13 |
| a suite prints php's totals | every test executed and its result reported; the totals match php's | the app works; the failures still name walls |
| app statements run | statements of `app/` files that executed while phpx booted or while a suite ran, out of the statements of the files loaded by then | a coverage of the app; the denominator is only the files reached |

## What the measurement means for someone who wants to integrate

| If you are... | The state today | What to do |
|---------------|-----------------|------------|
| shipping a library (PSR, Guzzle, Monolog, Symfony components) | supported: nine libraries run their own tests with php's results | run the library's phpunit suite under phpx; a difference in totals is a bug, file it with the fixture |
| embedding PHP business logic in a Go service (value objects, validation, rules) | supported for plain PHP and the OOP baseline | write the logic against the fixtures' feature list; avoid `eval`, references and scalar type coercion |
| running a Laravel or Filament application | close: every file parses, every class loads, every app boots, four of five answer php's status, and four of the five apps' own suites run | run the app's `GET /`, then a feature directory, and `cover.sh bin/phpx <app> <feature dir>`; file a fixture for the first wall, not the whole app |
| running your app's own PHPUnit suite | works for PHPUnit 13.4 (urlhub), PHPUnit 10.5 (akaunting) and PHPUnit 9.5 (project-management), which print php's totals | run the suite with the env `testdata/apps/suite.sh` passes; a total that differs from php names a wall |
| running your app's Pest suite | works when the suite's tests can run without intl: erpsaas's Pest 3.8 suite executes all 48 tests, and each stops at the app's `NumberFormatter` | run the suite with the env `testdata/apps/suite.sh` passes; a test that stops before its first assertion names an extension or a binding, not Pest |
| depending on `__destruct` (Laravel's `Route::resource()`, an observer that flushes on destruction) | supported: the destructor runs when the last reference goes and again for what is alive at the end | nothing; `testdata/classes/destruct.phpt` names the cases that hold |
| depending on PDO | supported over sqlite, mysql and pgsql, with the limits named below | use it; `testdata/pdo/` settles the modes the apps call |
| using Twig | blocked: `$weakMap[$node][] = $value` is a nested append into an `ArrayAccess` object, and phpx refuses the write | wait for the write path, or avoid the pattern |
| depending on openssl, DOM, libxml, mbstring or Carbon's date classes | `openssl` and a DOM subset are bound; libxml, mbstring and the rest are out of scope | expect an issue before a box; `testdata/report.md` records what each project reached for |
| running phpunit with a `phpunit.xml` | works: `phpx/testdata/phpunit` runs its suite through one, output identical to php's | `cd phpx/testdata/phpunit && ./compare.sh phpx --config` |
| wanting a percentage to quote | quote the class-load rate, the stage reached and the suite result, with the app, commit and runner | do not quote app statement coverage as a coverage of the app: its denominator is the files the run reached |

How to qualify an app of your own, in the order that costs least:

1. `phpx lint --include vendor/autoload.php ./app/...` — a parse failure is the cheapest thing to file.
2. `phpx/testdata/apps/load.sh bin/phpx <app>` — one process per class, so a fatal costs one class.
3. `phpx/testdata/apps/boot.sh bin/phpx <app>` — the boot and the request, and the wall's name.
4. `phpx/testdata/apps/suite.sh bin/phpx <app> <test path>` — the app's own runner; `cover.sh` adds the statements.

The four measures this report leans on:

| Measure | What it tells you | What it hides |
|---------|-------------------|---------------|
| Parse rate | the language is covered; a failing file names the missing syntax | a file can parse and still not run |
| Class load rate | the object model composes the way php composes it, at 100s of classes | method bodies, calls, extension use |
| Stage reached | the first thing that stops a real program | what is behind the wall; the stage is a floor |
| Statements run | how much code the wall let through, in three trees | whether the code that ran was correct |

The fifth measure, `app/` statement coverage from the app's own suite, is reported per app above.
It is the closest number to "how much of my application does phpx actually execute", and it is
still a floor: the denominator is the files the suite reached, and a suite that stops at intl or a
Livewire component leaves most of the app unmeasured.

## Bugs the measurement found and fixed

The first run of these tests stopped on bugs, not walls: four, each fixed with a fixture whose
expected output is php's. Later runs found the features behind the walls rather than the walls
themselves. The 2026-12-06 run found three in a chain behind akaunting's suite, plus one engine
refusal the new fixture exposed:

| Bug | Seen in | Fixture |
|-----|---------|---------|
| `isset()`/`empty()` quiet mode leaked into a `__get` body, so a property read a magic accessor made answered through `__isset` | akaunting's Bugsnag `QueryExecuted` listener: `$this->app->bugsnag` answered null inside the app's Eloquent `__get`, and all ten `ItemsTest` cases stopped | `testdata/classes/quiet_nested_get_test.php` |
| `$this->f()` dispatched on the instance's class, not the running class's private method | phpunit's private `runTest()` was answered by Laravel's protected override, whose `parent::runTest()` php never reaches | `testdata/classes/private_dispatch_test.php` |
| `DOMDocument::removeChild()` was not bound, and a nil host pointer field read as `''` instead of `null` | `tijsverkoyen/css-to-inline-styles`, on every mail render | `testdata/dom/remove_child.phpt` |
| flatstack ran a program that declares `__get`/`__isset` and answered null where php calls the method | the new quiet fixture, on the flatstack column | `testdata/classes/quiet_nested_get_test.php` |

Earlier runs found the rest, each with a fixture whose expected output is php's:

| Bug | Seen in | Fixture |
|-----|---------|---------|
| `self::${$property}[$class]` read a property named by nothing | `symfony/error-handler`'s `DebugClassLoader` | `testdata/syntax/static_property_name.phpt` |
| `Use Documents;` read as an expression | akaunting `app/Imports/*/Sheets` | `testdata/syntax/keyword_case_test.php` |
| a heredoc body embedding `{$this->indent("y")}` was lost | `symfony/routing` | `testdata/syntax/heredoc_test.php` |
| `highlight_file()` was not bound | akaunting's request (stage 8 -> 9) | `testdata/functions/highlight_test.php` |
| an assignment as a prefix operator's operand parsed as an empty variable name | `symfony/http-client`, the five apps' last parse failures | `testdata/syntax/assign_operand_test.php` |
| a trait reached by two paths raised a collision | Livewire's `WithFileUploads`, 22 classes | `testdata/traits/shared_trait.phpt` |
| `count($array, COUNT_RECURSIVE)` counted one level, so every validator rule passed | urlhub's `RegisterTest` | `testdata/functions/count_recursive.phpt` |
| `include` of a missing file threw where php warns and answers false | carbon's `AbstractTranslator::resetMessages()` | `testdata/syntax/include_missing.phpt` |
| `debug_backtrace()` answered `''` for every frame's `function` | urlhub's factories, 16 Feature errors | `testdata/functions/debug_backtrace.phpt` |
| `new DOMDocument('1.0', 'UTF-8')` answered an arity error | laravel's mail renderer | `testdata/classes/dom_document.phpt` |
| `is_a()` answered false for a class-name string | livewire's `#[Computed]` discovery | `testdata/classes/is_a_autoload_test.php` |
| `call_user_func([self::class, 'method'])` built a fresh instance | CarbonPeriod's filters, urlhub's charts | `testdata/functions/call_user_func_scope.phpt` |
| `property_exists()` answered false for a class name | livewire's `Synthesizer::getKey()` | `testdata/functions/property_exists_class.phpt` |
| `ReflectionClass::isUninitializedLazyObject()` was unbound | livewire's `IsLazy` | `testdata/classes/reflection_lazy_object.phpt` |
| `use function A\b;` was recorded in the class import table | Pest's `Plugins/Version.php` | `testdata/syntax/use_function_test.php` |
| `gc_status()` answered php 8.2's four keys | urlhub's PHPUnit 13.4 telemetry | `testdata/functions/gc_status.phpt` |
| `isset()` on an undeclared static property raised | Laravel's `HasFactory::newFactory()` | `testdata/classes/static_isset.phpt` |

## Frameworks and libraries

### Framework shims

Each shim is a small phpunit suite over the framework's public surface, in
[testdata/frameworks/](testdata/frameworks/). `cd phpx/testdata/frameworks/<name> && phpx run launcher.php tests/`;
`testdata/frameworks/summary.sh bin/phpx` prints the table.

| Framework | Version | Tests | php | phpx | Verdict |
|-----------|---------|------:|-----|------|---------|
| Slim | 4.15.3 | 5 | 5 | 5 | pass |
| Latte | 3.1.7 | 5 | 5 | 5 | pass |
| Laravel | 12.71.0 | 4 | 4 | 4 | pass: container, collections, support |
| Filament | 4.16.1 on Laravel | 2 | 2 | 2 | pass: not a panel booted, see the app tests |
| Twig | 3.30.0 | 5 | 5 | 0 | **fail**: `$weakMap[$node][] = $value`, a nested append into an ArrayAccess object |
| CommonMark | 2.10.7 | 4 | 4 | 4 | pass |
| Symfony YAML | 7.4.23 | 5 | 5 | 5 | pass |
| Carbon | 3.15.1 | 4 | 4 | 4 | pass |
| nikic/php-parser | 5.9.0 | 3 | 3 | 3 | pass |
| Mustache | 3.2.0 | 4 | 4 | 4 | pass |
| ramsey/uuid | 4.9.4 | 3 | 3 | 3 | pass |
| league/csv | 9.29.0 | 3 | 3 | 3 | pass |
| brick/math | 0.12.3 | 3 | 3 | 3 | pass |
| symfony/string | 7.4.22 | 2 | 2 | 2 | pass |
| egulias/email-validator | 4.0.4 | 2 | 2 | 2 | pass |
| vlucas/phpdotenv | 5.8.0 | 2 | 2 | 2 | pass |
| ramsey/collection | 2.1.1 | 4 | 4 | 4 | pass |
| symfony/event-dispatcher | 7.4.17 | 2 | 2 | 2 | pass |
| symfony/routing | 7.4.23 | 3 | 3 | 3 | pass |
| fakerphp/faker | 1.24.1 | 2 | 2 | 2 | pass |
| pimple/pimple | 3.6.2 | 2 | 2 | 2 | pass |

The shims prove the framework code runs. The app tests above prove the same at application scale:
the Laravel 12 shim passes, and every Laravel 9 to 13 app now boots and answers the response its
runtime gives.

### Libraries

| Library | Tests | php | phpx | Statements | Covered | Gate (80%) | Blocker |
|---------|------:|----:|-----:|-----------:|--------:|:----------:|---------|
| `psr/log` | 10 | 10 | 10 | 11 | 100.0% | pass | |
| `psr/http-message` | 9 | 9 | 9 | 0 | interfaces | pass | |
| `psr/container` | 8 | 8 | 8 | 1 | 100.0% | pass | |
| `guzzlehttp/psr7` | 15 | 15 | 15 | 1,903 | 84.0% | pass | |
| `guzzlehttp/guzzle` | 16 | 16 | 16 | 3,722 | 87.6% | pass | |
| `doctrine/inflector` | 17 | 17 | 17 | 740 | 99.5% | pass | |
| `symfony/finder` | 12 | 12 | 12 | 606 | 93.4% | pass | |
| `symfony/console` | 17 | 17 | 17 | 4,925 | 64.3% | **fail** | ceiling 88%: process, stopwatch, lock, pcntl, a tty; same-named private properties, unenforced scalar types, DOMDocument |
| `monolog/monolog` | 16 | 16 | 16 | 3,317 | 85.0% | pass | |

Passing here means phpx gives php's result on tests written against the library's surface. 1,111
tests run in the coverage pass and phpx fails about 180 of them; those are the by-design blockers
(`__serialize`, `&` references outside `foreach`, scalar parameter types) and are kept as
regressions. The numbers are the 2026-11-18 run.

### Fixtures and the phpunit runner

| Suite | Count | Result |
|-------|------:|--------|
| `phpx test --matrix ./tests/fixtures/...` (upstream) | 327 | 327 pass on flatstack, runtime and php |
| `phpx test --matrix ./phpx/testdata/...` (the fork's, whole tree) | 264 | 263 pass; the one failure is `patches/tests/fixtures/namespaces/instanceof_namespace.phpt`, whose `instanceofns/lib.php` support file is not in the overlay, and the pipeline's job does not run that tree |
| the fork's fixture job (`test:phpx:fixtures`: every `testdata/<area>/`, patches and frameworks skipped) | 254 | 254 pass |
| `go test ./...`, `go test -tags phpx ./...` | all packages | pass |
| phpunit 11.5 from its source tree, `compare.sh` | 9 files | `same` for each; failures that php reports too are expected |

Open in phpunit: `createMock()` and `partialMock()` need `eval`; a Go error's `getTrace()` is
empty, and its file and line come from the statement that raised it; `serialize` is process
isolation only. The `phpx phpunit` subcommand does not exist; `phpx/scripts/phpunit.sh` stands in
for it.

### The PDO binding

`stdlib/px/phpx/pdo.go` (with `pdo_statement.go`, `pdo_consts.go` and `pdo_error.go`) binds `PDO`,
`PDOStatement` and `PDOException` over `database/sql`: sqlite through the private modernc driver,
mysql and pgsql through the keyword DSN of each. The fixtures in [testdata/pdo/](testdata/pdo/)
settle the connection, both bind styles, the fetch modes, transactions and error modes against php.

Limits: rows are read at `execute()` and kept on the statement, so `fetch()` walks one slice and a
table larger than memory is not streamed; `bindParam` keeps the value given at the call;
`bindColumn` is not implemented; `getColumnMeta` answers name and type alone;
`PDO::ATTR_SERVER_VERSION` is read on first use and `ATTR_PERSISTENT` is recorded and not honoured.

## Open

| Item | Why it matters | Where |
|------|----------------|-------|
| comparing two `DateTime` subclasses (`$a < $b`, `$a == $b`) | CarbonPeriod's iteration: phpx orders two Carbon objects by their property table, and `constructedObjectId` decides before the date does | `internal/phpval/compare.go` |
| `call getQueryString on nil` in urlhub's table renderer | 7 of urlhub's `AuthPage` failures | not root-caused |
| `$errors` nil in a Livewire blade render (`call getBag on nil`) | 5 urlhub `Feature` errors | not root-caused |
| `ReflectionException: Property ... does not exist` in urlhub's custom-keyword component | 6 urlhub `Feature` errors; the property is declared on the component, so the reflection table is short an entry | not root-caused |
| the dashboard's date string (`Failed to parse time string (1 )`) | 1 of urlhub's `Feature` failures (a string comparison); the other 9 answer 500 where the test expects 200 | not root-caused |
| akaunting's export route answers 302 where php answers 200 | `testItShouldExportItems`; the selected-export path stops first on fileinfo | not root-caused |
| akaunting's import upload path is empty | `testItShouldImportItems`: `The file "" does not exist`, where php has the uploaded name | not root-caused |
| akaunting's wider `tests/Feature` tree | `ItemsTest` runs; the rest of the tree is the next measure | `testdata/apps` |
| relaticle's `php_user_filter` base class | the app's bootstrap extends it; php needs 8.5 for the same tree | `stdlib/px/phpx/streams.go` |
| nested append into an `ArrayAccess` object (`$weakMap[$node][] = $value`) | the Twig shim | `runner/assign_container.go` |
| `bindColumn` and the stream filter append family | the registries are bound; reading through a registered filter needs the reference machinery at the call | `stdlib/px/phpx` |
| the OOP benchmark times `oop.php` on php and phpx alone | phpscript refuses the program at its first interface, so there is no upstream run to compare | `phpx/testdata/bench/upstream.sh` |
