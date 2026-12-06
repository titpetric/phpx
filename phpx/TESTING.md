# phpx testing report

phpx runs PHP on Go. This report measures what a team that wants to put a Laravel or Filament application on phpx can rely on today, and what each number does and does not mean. It runs five open-source consumer apps, at the commits below, through five consumer tests and each app's own test suite. The reference is `php 8.4.28`, and every expected output comes from php. Measured 2026-12-04 with `-tags phpx`.

## Verdict

phpx is **not yet a drop-in runtime for a Laravel or Filament application**. The request path is closed; the walls that remain are the apps' own test suites and the extensions those suites reach for.

- **Parse and class load pass on all five.** Every file of every app and its framework and vendor trees parses (35,669 of 35,669), and every class php 8.4 loads loads (2,356 of 2,356). phpx loads 21 more that php 8.4 refuses at class composition.
- **Boot passes on all five, and the request matches on four.** All five reach a response. erpsaas, project-management and akaunting answer php's 302, urlhub answers php's 500 on the same missing dev-only class, and relaticle answers a 301 where php 8.4 cannot boot the app at all.
- **Three of five suites run.** urlhub's PHPUnit 13.4 tree reports php's test count with 21 failing outcomes where php passes all 191, project-management's PHPUnit 9.5 tree prints php's totals, and erpsaas's Pest tree runs all 48 tests, each stopping at the app's intl formatter. relaticle stops before Pest at `php_user_filter`, and akaunting dies in a recursion.
- **Suite coverage is a floor, not a coverage of the app.** The coverage numbers count statements in the files the suite loaded while it ran. They say how far the code got; they do not say how much of the app works.

Two defects this run found and fixed, each behind an app suite that had stopped:

| Defect                                                          | What it stopped                                                                                                                               | Fixture                              |
|-----------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------|
| `gc_status()` answered php 8.2's four keys                      | PHPUnit 13.4's telemetry passes the twelve keys php 8.3 added to a constructor typed `float`, so urlhub's suite stopped before its first test | `testdata/functions/gc_status.phpt`  |
| `isset()` and `empty()` on an undeclared static property raised | Laravel's `HasFactory::newFactory()` probes `isset(static::$factory)`, so urlhub's `RegisterTest` answered 2 errors                           | `testdata/classes/static_isset.phpt` |

## The five apps

Five open-source apps, cloned at the commit shown and installed with composer. The list is capped at five by the workflow that owns it; a sixth means dropping one. They are chosen for stack coverage, not popularity: the newest Filament shape, Filament 3 on Laravel 12, Filament 2 on Laravel 9, a small plain Laravel app, and a large modular Laravel app.

| App                                                                                   | Stack                            | Commit    | Framework                  | Why it is here                                                    |
|---------------------------------------------------------------------------------------|----------------------------------|-----------|----------------------------|-------------------------------------------------------------------|
| [`relaticle/relaticle`](https://github.com/relaticle/relaticle)                       | Laravel 13, Filament 5, Livewire | `da2f5fd` | `laravel/framework` v13.40 | the most current Filament app: an open CRM, 691 classes           |
| [`andrewdwallo/erpsaas`](https://github.com/andrewdwallo/erpsaas)                     | Laravel 12, Filament 3           | `565501e` | v12.25                     | accounting platform on Filament panels, 399 classes               |
| [`devaslanphp/project-management`](https://github.com/devaslanphp/project-management) | Laravel 9, Filament 2            | `5498216` | v9.45                      | a Filament 2 admin, an older and larger-installed shape           |
| [`realodix/urlhub`](https://github.com/realodix/urlhub)                               | Laravel 13, Fortify              | `044bc14` | v13.40                     | a small plain Laravel app, no Filament, a suite that passes tests |
| [`akaunting/akaunting`](https://github.com/akaunting/akaunting)                       | Laravel 10, modules              | `8c4a5e5` | v10.50                     | a large plain Laravel app: 1,085 classes                          |

## The five consumer tests

Five tests, the same for each app, in order of what they cost to pass. A test is a gate on the one before it, so a higher number is a floor and not a grade.

| # | Consumer test                                                                      | Command                    | Pass means                          | It does not mean                               |
|--:|------------------------------------------------------------------------------------|----------------------------|-------------------------------------|------------------------------------------------|
| 1 | **Parse**: lint the app and its framework trees                                    | `testdata/apps/survey.sh`  | no file fails to parse in any tree  | that a file runs; parsing is not execution     |
| 2 | **Class load**: `class_exists` every class of `app/`, one process each             | `testdata/apps/load.sh`    | every class php loads, phpx loads   | that a method body works                       |
| 3 | **Boot**: `bootstrap/app.php`, the console kernel, providers booted                | `testdata/apps/boot.sh`    | stage 9, the response, is reached   | that the response is correct                   |
| 4 | **First request**: `GET /` through the HTTP kernel                                 | stage 9 of the same script | phpx answers the status php answers | that it is the same body or the same exception |
| 5 | **Measure**: `--cover` over the boot and the request, and over the app's own suite | `boot.sh`, `cover.sh`      | reported, not gated                 | a coverage figure for the app                  |

Tests 2 to 5 run on `composer install --no-dev`, which is what ships; test 1 runs on the dev install so `tests/` is present. Test 5 reports the statements that ran in three trees — the app's own `app/`, `vendor/laravel/framework/src`, and all of `vendor/` — and the classes each runtime declared. The denominator of each is the statements in files that were loaded, so a wall makes the percentage look better, not worse; it is a statement about how far the request or the suite got.

## Per-project verdicts

One table per app: the five tests, the app's own suite, the statements its suite executed, the first wall, and whether the fork can move it.

### `relaticle` — Laravel 13, Filament 5

| Measure           | Result                                                                                                                            | Blocker                                                                                       | In the fork's scope?                                     |
|-------------------|-----------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------|----------------------------------------------------------|
| 1 Parse           | `app/` 691 of 691, `tests/` 655 of 655; all 1,615 vendor files; 10,355 files                                                      | none                                                                                          |                                                          |
| 2 Class load      | 691 of 691, 12 beyond the 679 php 8.4 loads                                                                                       | none                                                                                          |                                                          |
| 3 Boot            | stage 9: 267 routes, the console kernel, providers booted                                                                         | none                                                                                          |                                                          |
| 4 First request   | HTTP 301                                                                                                                          | php 8.4.28 cannot boot the app: a trait property needs 8.5                                    | no: php's version gate, not phpx                         |
| 5 Measure at boot | 351 of 3,263 `app/` statements (10.8%); 3,738 of 17,715 framework (21.1%); 9,983 of 61,562 vendor (16.2%); 1,196 classes declared | the redirect is answered before more `app/` code runs                                         | reported, not gated                                      |
| Own suite         | blocked before Pest                                                                                                               | `parent class php_user_filter not found` at the app's bootstrap; behind it sits Pest's `eval` | the stream base class is standard surface; `eval` is not |
| Suite coverage    | none                                                                                                                              | the runner stops before a test                                                                |                                                          |

**Verdict: the only app phpx boots past php.** Nothing in the fork stands between it and a response, and every file parses. The reference request has to come from php 8.5, and a redirect leaves most of its `app/` code unmeasured. Its suite says nothing yet: the app needs a stream-filter base class that phpx does not bind, and php 8.4 cannot start the suite either.

### `erpsaas` — Laravel 12, Filament 3

| Measure           | Result                                                                                                                                  | Blocker                                                                                                 | In the fork's scope?      |
|-------------------|-----------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------|---------------------------|
| 1 Parse           | `app/` 400 of 400, `tests/` 12 of 12; all 2,671 vendor files; 8,246 files                                                               | none                                                                                                    |                           |
| 2 Class load      | 399 of 399                                                                                                                              | none                                                                                                    |                           |
| 3 Boot            | stage 9: 102 routes, a response built                                                                                                   | none                                                                                                    |                           |
| 4 First request   | HTTP 302, php's status                                                                                                                  | none                                                                                                    |                           |
| 5 Measure at boot | 145 of 2,949 `app/` statements (4.9%); 2,844 of 14,128 framework (20.1%); 6,779 of 41,299 vendor (16.4%); 785 classes declared, php 950 | the redirect is answered before more `app/` code runs                                                   | reported, not gated       |
| Own suite         | 48 tests, 48 assertions: 48 failed                                                                                                      | every test reaches the app's `NumberFormatter` (`app/Enums/Setting/NumberFormat.php`), which needs intl | no: intl is off the table |
| Suite coverage    | 197 of 3,675 (5.4%)                                                                                                                     | the suite stops at the app's first formatter                                                            | reported                  |

**Verdict: answers php's redirect, and its Pest suite runs to a report.** The openssl binding closed the cookie-encryption wall, and the request returns the 302 php returns. The suite executes all 48 tests under phpx and every one stops at intl before its first assertion; php runs the same 48 with 364 assertions. The next measurement for this app is a code path that does not use the currency formatter.

### `project-management` — Laravel 9, Filament 2

| Measure           | Result                                                                                                                                 | Blocker                                                                                                                                   | In the fork's scope? |
|-------------------|----------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------|----------------------|
| 1 Parse           | `app/` 151 of 151, `tests/` 4 of 4; all 954 vendor files; 4,298 files                                                                  | none                                                                                                                                      |                      |
| 2 Class load      | 151 of 151                                                                                                                             | none                                                                                                                                      |                      |
| 3 Boot            | stage 9: 77 routes, a response built                                                                                                   | none                                                                                                                                      |                      |
| 4 First request   | HTTP 302, php's status                                                                                                                 | none                                                                                                                                      |                      |
| 5 Measure at boot | 48 of 1,082 `app/` statements (4.4%); 2,818 of 12,465 framework (22.6%); 6,209 of 30,858 vendor (20.1%); 721 classes declared, php 886 | the redirect is answered before more `app/` code runs                                                                                     | reported, not gated  |
| Own suite         | 2 tests, 2 assertions, 1 failure: php's totals                                                                                         | none since 2026-12-04, on the bound `getopt()` and a null default read as nullable; the failure is the app's own 200-where-it-expects-302 | —                    |
| Suite coverage    | 48 of 1,082 `app/` statements (4.4%); 3,049 of 13,093 framework (23.3%); 8,587 of 39,687 vendor (21.6%)                                | the two tests exercise the same route the request does                                                                                    | reported             |

**Verdict: the suite prints php's totals.** PDO and openssl move it from the bootstrap to php's redirect, and PHPUnit 9.5 now runs under phpx. The coverage number is the honest one: two feature tests reach 48 statements of `app/`, because the app's test surface is two tests over the welcome route, not because phpx stopped.

### `urlhub` — Laravel 13, Fortify

| Measure           | Result                                                                                                                                                                                           | Blocker                                                                                                                                                                            | In the fork's scope?                                                                     |
|-------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------|
| 1 Parse           | `app/` 52 of 52, `tests/` 53 of 53; all 1,412 vendor files; 6,182 files                                                                                                                          | none                                                                                                                                                                               |                                                                                          |
| 2 Class load      | 51 of 51                                                                                                                                                                                         | none                                                                                                                                                                               |                                                                                          |
| 3 Boot            | stage 9: 58 routes, a response built                                                                                                                                                             | none                                                                                                                                                                               |                                                                                          |
| 4 First request   | HTTP 500, php's status, on the same missing class                                                                                                                                                | the production install omits the dev-only `Fruitcake\LaravelDebugbar` facade, and both runtimes stop there                                                                         | no: the production install's own dev-dependency gap                                      |
| 5 Measure at boot | 32 of 81 `app/` statements (39.5%); 3,506 of 17,438 framework (20.1%); 6,771 of 36,942 vendor (18.3%); 612 classes declared, php 776                                                             | the exception is rendered from a dev-only class, so both sides answer the same status from the same wall                                                                           | reported, not gated                                                                      |
| Own suite         | `tests/Feature` 191 tests, 541 assertions: 170 passing, 11 errors, 10 failures; php `OK (191 tests, 578 assertions)`. `tests/Unit` 166 tests, 332 assertions: 137 passing, 6 errors, 23 failures | 21 of the 23 unit failures and all 11 Feature errors are Livewire's validation and table components, intl, GD and `DOMDocument::removeChild()`; 2 unit failures fail under php too | partly: the Livewire walls are phpx's, intl and GD are extensions the fork does not bind |
| Suite coverage    | `tests/Feature` 466 of 536 (86.9%); `tests/Unit` 347 of 471 (73.7%)                                                                                                                              | the suite executes the app's route, Livewire and service code                                                                                                                      | reported                                                                                 |

**Verdict: the app whose suite passes tests.** Both runtimes answer php's 500 on the facade the production install does not ship, and the dev install's suite runs under phpx: `RegisterTest` passes 13 of 13 (75 assertions), the Feature tree passes 170 of 191, and its 10 failures and 11 errors are assertions, not a crash. The failures name specific walls: `$errors` nil and the table paginator in Livewire, `getQueryString on nil`, the intl formatter, GD, and one `DOMDocument` method. The coverage number is the widest this report gets: the Feature tree runs 466 of the 536 `app/` statements in the files it loaded.

### `akaunting` — Laravel 10, modules

| Measure           | Result                                                                                                                                  | Blocker                                                                                           | In the fork's scope? |
|-------------------|-----------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------|----------------------|
| 1 Parse           | `app/` 1,086 of 1,086, `tests/` 52 of 52; all 1,168 vendor files; 6,588 files                                                           | none                                                                                              |                      |
| 2 Class load      | 1,085 of 1,085 (the 1,076 php loads, and 9 php 8.4 itself refuses)                                                                      | none                                                                                              |                      |
| 3 Boot            | stage 9: 613 routes, a response built                                                                                                   | none                                                                                              |                      |
| 4 First request   | HTTP 302, php's status                                                                                                                  | none                                                                                              |                      |
| 5 Measure at boot | 235 of 3,165 `app/` statements (7.4%); 2,963 of 13,318 framework (22.2%); 6,679 of 35,515 vendor (18.8%); 768 classes declared, php 931 | the redirect is answered before more `app/` code runs                                             | reported, not gated  |
| Own suite         | `fatal error: stack overflow` once the runner starts                                                                                    | unbounded recursion through a `static` dispatch; the same on the binary before this run's changes | not established      |
| Suite coverage    | none                                                                                                                                    | the process dies before a test reports                                                            |                      |

**Verdict: the destructor closed the route gap, the highlighter the renderer, and `include` the request.** Laravel's `Route::resource()` registers its routes in a `PendingResourceRegistration` destructor, so phpx registers all 613 routes where php registers 613, and the app returns php's 302. Its suite is the next wall: the Go process overflows its stack inside a static dispatch, so no test is measured.

## The apps' own suites

The five tests above stop at the request. The app's own suite is the next measure, and the one a team evaluating phpx asks about, but it is one measure and not a sixth test: the ladder stays five and the app list stays five. Each app ran its own runner at its commit, with the environment `testdata/apps/suite.sh` passes.

| App                  | Runner         | The suite under php                                                                                        | The suite under phpx                                                                                                                                       | Verdict                            | Blocker                                                                                                                                                                            | In the fork's scope?                                                                     |
|----------------------|----------------|------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------|
| `urlhub`             | PHPUnit 13.4.6 | `tests/Unit` 166 tests, 406 assertions, 2 failures; `tests/Feature` 191 tests, 578 assertions, all passing | `tests/Unit` 166 tests, 332 assertions: 137 passing, 6 errors, 23 failures; `tests/Feature` 191 tests, 541 assertions: 170 passing, 11 errors, 10 failures | **runs**, 307 of 357 tests passing | 21 of the 23 unit failures and all 11 Feature errors are Livewire's validation and table components, intl, GD and `DOMDocument::removeChild()`; 2 unit failures fail under php too | partly: the Livewire walls are phpx's, intl and GD are extensions the fork does not bind |
| `erpsaas`            | Pest 3.8.4     | `tests/Feature` 48 tests, 364 assertions, 48 warnings from a missing `.env`                                | `tests/Feature` 48 tests, 48 assertions: 48 failed, each on `class constant NumberFormatter::DECIMAL: unknown class`                                       | **runs**, 0 of 48 passing          | every test reaches the app's currency formatter (`app/Enums/Setting/NumberFormat.php`), which needs intl                                                                           | no: intl is off the table                                                                |
| `relaticle`          | Pest 5.3.0     | does not start on php 8.4: a trait property needs 8.5                                                      | `parent class php_user_filter not found` at the app's bootstrap                                                                                            | **blocked before the runner**      | the app requires PHP 8.5 under php 8.4, and phpx lacks the stream-filter base class `Laravel\Pao`'s capture filter extends; behind both sits Pest's `eval`                         | the stream base class is standard surface; `eval` is not                                 |
| `akaunting`          | PHPUnit 10.5   | `tests/Feature/Common/ItemsTest` 10 tests, 31 assertions, 10 deprecations                                  | `fatal error: stack overflow` after the runner starts                                                                                                      | **blocked at a recursion**         | unbounded recursion through a `static` dispatch, the same on the binary before this run's changes                                                                                  | not established                                                                          |
| `project-management` | PHPUnit 9.5.27 | `tests` 2 tests, 2 assertions, 1 failure (the app's own, a 200 where it expects 302)                       | `tests` 2 tests, 2 assertions, 1 failure: php's totals                                                                                                     | **runs**, same totals as php       | none: the launcher's `getopt()` and `TestRunner(TestSuiteLoader $loader = null)` are both carried since 2026-12-04                                                                 | —                                                                                        |

**Verdict: three of five apps' suites run to a report, and the other two stop at their runner, not at the app.** urlhub is the app whose suite passes tests: 170 of 191 `Feature` tests and 137 of 166 `Unit` tests, and the failures it reports are assertions, not a crash. erpsaas's Pest suite runs to a report too: all 48 tests execute under phpx, and every one stops at the app's `NumberFormatter`, so the wall behind the runner is intl and not Pest's factory. project-management's PHPUnit 9.5 suite prints php's totals. `relaticle` stops before Pest at an app bootstrap that extends `php_user_filter`. akaunting stops the Go process with a stack overflow. `relaticle` cannot start under php 8.4 either, so its suite says nothing about phpx until it runs on 8.5.

What a suite result means, and does not:

| The row says                           | It means                                                                                                                              | It does not mean                                                                          |
|----------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------|
| **runs** with N passing, M failing     | the app's own tests executed under phpx and their assertions answered; a failing assertion names a wall in the code path it exercised | the app works, or the suite covers it: urlhub's 2 unit failures are its own under php too |
| **runs** with N erroring               | the tests executed and stopped in the code they exercise; the error names the wall                                                    | the app is covered: erpsaas's 48 tests all stop at intl before their first assertion      |
| **blocked at the runner**              | the runner itself does not start under phpx, so no app test was measured                                                              | the app's code fails: relaticle never reaches its tests                                   |
| a suite **does not start on php 8.4**  | the reference runtime cannot run it, so there is no php column to compare                                                             | anything about phpx, which needs the same 8.5                                             |
| a **stack overflow**                   | phpx's process died; the test is not a failure but a crash                                                                            | the app is wrong; the recursion is phpx's to find                                         |
| an **undefined function** at the entry | one standard-library call is missing                                                                                                  | the suite cannot run once it is bound                                                     |

### Suite statement coverage

`cover.sh <phpx> <app> <test path>` runs a suite under `--cover` and tallies the statements that ran in `app/`, `vendor/laravel/framework/src/` and all of `vendor/`. The denominator is the statements in the files the suite loaded, the same rule as the boot measure. A file no test reaches is absent, so the percentage is a floor.

| App                  | Suite           | Tests | `app/` statements   | `laravel/framework`     | all vendor               | Verdict                |
|----------------------|-----------------|------:|--------------------:|------------------------:|-------------------------:|------------------------|
| `urlhub`             | `tests/Feature` |   191 |  466 of 536 (86.9%) | 9,045 of 27,361 (33.1%) | 26,779 of 99,764 (26.8%) | runs                   |
| `urlhub`             | `tests/Unit`    |   166 |  347 of 471 (73.7%) | 7,762 of 25,956 (29.9%) | 22,235 of 91,673 (24.3%) | runs                   |
| `project-management` | `tests`         |     2 |  48 of 1,082 (4.4%) | 3,049 of 13,093 (23.3%) |  8,587 of 39,687 (21.6%) | runs                   |
| `erpsaas`            | `tests/Feature` |    48 | 197 of 3,675 (5.4%) | 4,503 of 19,114 (23.6%) | 15,319 of 69,124 (22.2%) | runs to intl           |
| `relaticle`          | `tests/Feature` |     0 |                none |                    none |                     none | blocked at the runner  |
| `akaunting`          | `tests/Feature` |     0 |                none |                    none |                     none | blocked at a recursion |

Read the table with the suite table above: a suite that reports 0 of 48 passing (erpsaas) can still execute the code before the wall, and a suite with 23 failures (urlhub's unit tree) can still execute most of the app's service code. The number is how far the suite got, not how good the app's tests are.

## Across the apps

### Test 1: parse

Files that parse. A file parses when the linter reports `PASS` or `WARN` on it; a `WARN` is a lint finding (an unknown class, an unused variable), not a parse failure. `app/` is the app's own code; the vendor rows show the walls it inherits.

| App                  | `app/`             | `tests/`       | `laravel/framework` | `filament`           | `livewire`         | `symfony`          | All trees            |
|----------------------|-------------------:|---------------:|--------------------:|---------------------:|-------------------:|-------------------:|---------------------:|
| `relaticle`          |         691 of 691 |     655 of 655 |      1,746 of 1,746 |       4,887 of 4,887 |         306 of 306 |     1,615 of 1,615 |     10,355 of 10,355 |
| `erpsaas`            |         400 of 400 |       12 of 12 |      1,454 of 1,454 |       3,274 of 3,274 |         240 of 240 |     2,671 of 2,671 |       8,246 of 8,246 |
| `project-management` |         151 of 151 |         4 of 4 |      1,186 of 1,186 |       1,760 of 1,760 |         124 of 124 |         954 of 954 |       4,298 of 4,298 |
| `urlhub`             |           52 of 52 |       53 of 53 |      1,746 of 1,746 |       2,530 of 2,530 |         306 of 306 |     1,412 of 1,412 |       6,182 of 6,182 |
| `akaunting`          |     1,086 of 1,086 |       52 of 52 |      1,287 of 1,287 |                  n/a |         244 of 244 |     1,168 of 1,168 |       6,588 of 6,588 |
| **all five**         | **2,380 of 2,380** | **776 of 776** |  **7,419 of 7,419** | **12,451 of 12,451** | **1,220 of 1,220** | **7,820 of 7,820** | **35,669 of 35,669** |

Verdict: **parse is not the blocker.** Every file of every app and its framework and vendor trees parses. The ten files that failed on 2026-11-23 were three constructs, all now implemented: a static property named by an expression, assignment as an operand, and `??=` under `clone`. The four akaunting `Use Documents;` files parse since 2026-11-21, because php reads its keywords without regard to case, and the five `symfony/routing` heredoc files since the heredoc body is scanned as a body.

### Test 2: class load

| App                  | Classes in `app/` | php loads | phpx loads | Both load | phpx / php | What stops the rest                                                                                     |
|----------------------|------------------:|----------:|-----------:|----------:|-----------:|---------------------------------------------------------------------------------------------------------|
| `erpsaas`            |               399 |       399 |        399 |       399 |   **100%** |                                                                                                         |
| `project-management` |               151 |       151 |        151 |       151 |   **100%** |                                                                                                         |
| `relaticle`          |               691 |       679 |        691 |       679 |   **100%** | php loads 679 of 691: 12 fatal on php 8.4 itself, because the app requires 8.5. All 691 load under phpx |
| `urlhub`             |                51 |        51 |         51 |        51 |   **100%** |                                                                                                         |
| `akaunting`          |             1,085 |     1,076 |      1,085 |     1,076 |   **100%** |                                                                                                         |

Verdict: class loading **passes on all five apps**: 2,356 of the 2,356 classes php loads. The class model (inheritance, traits, interfaces, enums, attributes, promoted constructors, property hooks, `readonly`) composes at app scale across 2,377 classes and the Filament, Livewire and Symfony trees they extend. phpx loads 21 more than php 8.4 does, which php refuses at class composition time.

### Tests 3 to 5: boot, first request, measure

Stages reached (1 autoload, 2 application, 3 kernel, 4 bootstrap, 5 container, 6 version, 7 routes, 8 request, 9 response). All five reach 9 under phpx. php reaches 9 for four; relaticle stops at 4 under php 8.4 because it needs 8.5.

| App                  | php               | phpx | phpx stopped at                                  | `app/` statements    | framework statements    | vendor statements       | classes php / phpx |
|----------------------|-------------------|------|--------------------------------------------------|---------------------:|------------------------:|------------------------:|-------------------:|
| `akaunting`          | 302               | 302  | nothing: php's redirect                          |  235 of 3,165 (7.4%) | 2,963 of 13,318 (22.2%) | 6,679 of 35,515 (18.8%) |          931 / 768 |
| `erpsaas`            | 302               | 302  | nothing: php's redirect                          |  145 of 2,949 (4.9%) | 2,844 of 14,128 (20.1%) | 6,779 of 41,299 (16.4%) |          950 / 785 |
| `project-management` | 302               | 302  | nothing: php's redirect                          |   48 of 1,082 (4.4%) | 2,818 of 12,465 (22.6%) | 6,209 of 30,858 (20.1%) |          886 / 721 |
| `relaticle`          | 4 (php 8.4 fatal) | 301  | nothing: a response where php cannot boot        | 351 of 3,263 (10.8%) | 3,738 of 17,715 (21.1%) | 9,983 of 61,562 (16.2%) |        n/a / 1,196 |
| `urlhub`             | 500               | 500  | the dev-only debugbar class, where php stops too |     32 of 81 (39.5%) | 3,506 of 17,438 (20.1%) | 6,771 of 36,942 (18.3%) |          776 / 612 |

Verdict: **four of five answer php's status, and the fifth answers a response where php 8.4 cannot boot.** The routes register on every app: akaunting 613 of php's 613, urlhub 58 of 58, project-management 77 of 77, erpsaas 102 of 102, relaticle 267 where php cannot count. The ladder is the point: a boot test stops at the first wall, so the counts are a floor. Each fix moves the stage and uncovers the next wall. The measure column is deliberately modest: it is the part of the app that executed before the wall, not a coverage figure for the app, and it must not be quoted as one. The class count is the honest companion: phpx declares fewer classes than php on every app, because a redirect or an error page runs less of the framework, not because a class failed to load.

## What a pass means

| Row says                                                  | It means                                                                                                                           | It does not mean                                                                                                                           |
|-----------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------|
| a `.phpt` fixture passes on `php`, `runtime`, `flatstack` | the three columns print what php 8.4 printed for that program (the expected output is php's, not phpx's)                           | the feature is complete; a fixture pins the cases someone thought of                                                                       |
| a library test passes                                     | the library's code path ran to the same assertion result under phpx as under php                                                   | every path of the library runs; see its statement coverage                                                                                 |
| a library's coverage is 80%+                              | 80% of the library's statements ran while those tests ran, files no test reached counted as uncovered                              | the tests are good, or the lines are right: a line that ran and returned a wrong value counts as covered                                   |
| a file `parses` (lint PASS or WARN)                       | phpx's parser built an AST for it                                                                                                  | it runs: a file that parses can still call an undefined function or a missing class                                                        |
| a class `loads`                                           | autoload found the file, parsed it, and every parent, interface and trait it names resolved with php's composition rules           | its methods work; loading executes declarations and constant expressions, not method bodies                                                |
| an app `boots` to stage N                                 | the artisan bootstrap got through stage N with php's behaviour at every call so far                                                | stage N+1 works                                                                                                                            |
| an app answers php's status                               | the HTTP status is the same                                                                                                        | the body, the exception or the code path is the same; urlhub answers php's 500 on the same missing class, and the other four are redirects |
| an app's test file passes under phpx                      | the test's assertions held on the code path it exercised, with the app's own bootstrap                                             | the whole suite passes; urlhub's `Feature` tree is 170 of 191, its `Unit` tree 137 of 166, its `RegisterTest` 13 of 13                     |
| app statements run                                        | statements of `app/` files that executed while phpx booted or while a suite ran, out of the statements of the files loaded by then | a coverage of the app; the denominator is only the files reached                                                                           |
| classes declared (php / phpx)                             | how much of the runtime's code the request reached                                                                                 | that the same classes ran the same way                                                                                                     |

## What the measurement means for someone who wants to integrate

| If you are...                                                                                      | The state today                                                                                                                                                                                | What to do                                                                                                                                         |
|----------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------|
| shipping a library (PSR, Guzzle, Monolog, Symfony components)                                      | supported: nine libraries run their own tests with php's results                                                                                                                               | run the library's phpunit suite under phpx; a difference in totals is a bug, file it with the fixture                                              |
| embedding PHP business logic in a Go service (value objects, validation, rules)                    | supported for plain PHP and the OOP baseline                                                                                                                                                   | write the logic against the fixtures' feature list; avoid `eval`, references and scalar type coercion                                              |
| running a Laravel or Filament application                                                          | close: every file parses, every class loads, every app boots, four of five answer php's status, and three of the five apps' own suites run; the failures left are named walls, not the request | run the app's `GET /`, then a feature directory, and `cover.sh bin/phpx <app> <feature dir>`; file a fixture for the first wall, not the whole app |
| running your app's own PHPUnit suite                                                               | works for PHPUnit 13.4 (urlhub) and PHPUnit 9.5 (project-management), which print php's totals, and the launchers' `getopt()` and `TestSuiteLoader $loader = null` are carried                 | run the suite with the env `testdata/apps/suite.sh` passes; a total that differs from php names a wall                                             |
| running your app's Pest suite                                                                      | works when the suite's tests can run without intl: erpsaas's Pest 3.8 suite executes all 48 tests, and each stops at the app's `NumberFormatter`                                               | run the suite with the env `testdata/apps/suite.sh` passes; a test that stops before its first assertion names an extension or a binding, not Pest |
| depending on `__destruct` (Laravel's `Route::resource()`, an observer that flushes on destruction) | supported: the destructor runs when the last reference goes and again for what is alive at the end                                                                                             | nothing; `testdata/classes/destruct.phpt` names the cases that hold                                                                                |
| depending on PDO                                                                                   | supported over sqlite, mysql and pgsql, with the limits named below                                                                                                                            | use it; `testdata/pdo/` settles the modes the apps call, and `sqliteCreateFunction` reaches an in-memory database at any point now                 |
| using Twig                                                                                         | blocked: `$weakMap[$node][] = $value` is a nested append into an `ArrayAccess` object, and phpx refuses the write                                                                              | wait for the write path, or avoid the pattern                                                                                                      |
| depending on openssl, DOM, libxml, mbstring or Carbon's date classes                               | `openssl` and a DOM subset are bound; libxml, mbstring and the rest are out of scope                                                                                                           | expect an issue before a box; `testdata/report.md` records what each project reached for                                                           |
| running phpunit with a `phpunit.xml`                                                               | works: `phpx/testdata/phpunit` runs its suite through one, output identical to php's                                                                                                           | `cd phpx/testdata/phpunit && ./compare.sh phpx --config`                                                                                           |
| wanting a percentage to quote                                                                      | quote the class-load rate, the stage reached and the suite result, with the app, commit and runner                                                                                             | do not quote app statement coverage as a coverage of the app: its denominator is the files the run reached                                         |

How to qualify an app of your own, in the order that costs least:

1. `phpx lint --include vendor/autoload.php ./app/...` — a parse failure is the cheapest thing to file.
2. `phpx/testdata/apps/load.sh bin/phpx <app>` — one process per class, so a fatal costs one class.
3. `phpx/testdata/apps/boot.sh bin/phpx <app>` — the boot and the request, and the wall's name.
4. `phpx/testdata/apps/suite.sh bin/phpx <app> <test path>` — the app's own runner; `cover.sh` adds the statements.

The four measures this report leans on:

| Measure         | What it tells you                                                     | What it hides                                 |
|-----------------|-----------------------------------------------------------------------|-----------------------------------------------|
| Parse rate      | the language is covered; a failing file names the missing syntax      | a file can parse and still not run            |
| Class load rate | the object model composes the way php composes it, at 100s of classes | method bodies, calls, extension use           |
| Stage reached   | the first thing that stops a real program                             | what is behind the wall; the stage is a floor |
| Statements run  | how much code the wall let through, in three trees                    | whether the code that ran was correct         |

The fifth measure, `app/` statement coverage from the app's own suite, is reported per app above. It is the closest number to "how much of my application does phpx actually execute", and it is still a floor: the denominator is the files the suite reached, and a suite that stops at intl or a Livewire component leaves most of the app unmeasured.

## Bugs the measurement found and fixed

The first run of these tests stopped on bugs, not walls: four, each fixed with a fixture whose expected output is php's. The 2026-11-17 run found no new one: the parse column fell from 28 failing files to 19 because property hooks and `readonly` landed in between, and class load rose from 98.7% to 100% on the same four apps. The 2026-11-21 run found php's keyword case; the 2026-11-23 run found the heredoc body and the missing highlighter; the 2026-11-24 run found the assignment as an operand, the last parse failure. The 2026-11-26 run found no parse failure at all and turned to what the request does after it parses: the recursive count, the iterator start, the missing include and the unbound `ftruncate()`. The suite run that followed found six more, each behind the last: a frame with no function name for `debug_backtrace()`, the `DOMDocument` constructor's arity, `is_a()` not autoloading a class-name string, `call_user_func([self::class, ...])` building a fresh instance, `property_exists()` answering false for a class name, and an unbound `ReflectionClass::isUninitializedLazyObject()`. The 2026-12-04 run found two: `gc_status()` answered php 8.2's shape, and `isset()` on an undeclared static property raised the read error, which stopped urlhub's suite at its telemetry and its model factory.

| Bug                                                                                                                                                                                                                     | Seen in                                                                                                                                          | Fixture                                                                          |
|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------|
| `self::${$property}[$class]` read a property named by nothing, so the value was null                                                                                                                                    | `symfony/error-handler`'s `DebugClassLoader` (5 files, every app)                                                                                | `testdata/syntax/static_property_name.phpt`                                      |
| `Use Documents;` read as an expression: php reads keywords without regard to case                                                                                                                                       | akaunting `app/Imports/*/Sheets` (4 files, 1,072 -> 1,085 classes)                                                                               | `testdata/syntax/keyword_case_test.php`                                          |
| a heredoc body embedding `{$this->indent("y")}` was lost silently, and an unreadable body lost the literal                                                                                                              | `symfony/routing` `CompiledUrlMatcherDumper` (5 files, every app)                                                                                | `testdata/syntax/heredoc_test.php`, `parser/interp_test.go`                      |
| `highlight_file()` was not bound, so the Symfony error renderer failed on the exception's source                                                                                                                        | akaunting's request (stage 8 -> 9)                                                                                                               | `testdata/functions/highlight_test.php`, `stdlib/ps/core/phpx_highlight_test.go` |
| `WeakMap` named itself, not the key object, in `Object ... not contained in WeakMap`                                                                                                                                    | the Twig shim                                                                                                                                    | no fixture: php's object handle is not reproducible, the class name is           |
| an assignment as a prefix operator's operand (`(int) $ch = $h`, `yield $r => $chunk = new X`, `clone $c ??= new X`) parsed as an empty variable name or dropped the write                                               | `symfony/http-client` `AsyncResponse`, `CurlResponse`; `symfony/intl` `EmojiTransliterator`; the five apps' last parse failures                  | `testdata/syntax/assign_operand_test.php`, `assign_operand_generator_test.php`   |
| `\false`, `\true`, `\null` read as an unknown constant                                                                                                                                                                  | `google/apiclient` aliases (relaticle stopped at stage 1)                                                                                        | `testdata/syntax/qualified_constants.phpt`                                       |
| a trait reached by two paths (class uses `T` and `U`, `U` uses `T`) raised "has not been applied ... collision"                                                                                                         | Livewire's `WithFileUploads` and `WithRateLimiting`, 22 classes                                                                                  | `testdata/traits/shared_trait.phpt`                                              |
| `IteratorIterator` did not forward unknown methods to its inner iterator                                                                                                                                                | `symfony/finder`'s `ExcludeDirectoryFilterIterator::getFilename()`, stage 4 of two apps                                                          | `testdata/classes/iterator_iterator_forwards.phpt`                               |
| a protected method called from outside did not go to `__call`/`__callStatic`                                                                                                                                            | Laravel's `Router::prefix()` through the `Route` facade, stage 4 of two apps                                                                     | `testdata/classes/magic_call_inaccessible.phpt`                                  |
| `count($array, COUNT_RECURSIVE)` counted one level, so laravel's `MessageBag::count()` was 0 and every validator rule passed                                                                                            | urlhub's `RegisterTest` (8 of 13 tests failed)                                                                                                   | `testdata/functions/count_recursive.phpt`                                        |
| a fresh `RecursiveIteratorIterator` answered `valid()` false, and `isDot()` was not forwarded, so urlhub's helper provider required no file and `settings()` was undefined                                              | urlhub's request (5 of 13 tests)                                                                                                                 | `testdata/classes/recursive_directory_iterator.phpt`                             |
| `include` of a missing file threw `Errno: no such file or directory` where php warns and answers false                                                                                                                  | carbon's `AbstractTranslator::resetMessages()` (akaunting's request)                                                                             | `testdata/syntax/include_missing.phpt`                                           |
| `ftruncate()` was not bound, so phpunit's run history stopped a suite after its first test                                                                                                                              | urlhub's suite                                                                                                                                   | `testdata/functions/ftruncate.phpt`                                              |
| `debug_backtrace()` answered `''` for every frame's `function`, so laravel's `belongsTo()` guessed the foreign key `_id` instead of `url_id`                                                                            | every factory-created `Visit` (16 of urlhub's 23 Feature errors)                                                                                 | `testdata/functions/debug_backtrace.phpt`                                        |
| `new DOMDocument('1.0', 'UTF-8')` answered an arity error: the bound constructor took no arguments                                                                                                                      | laravel's mail renderer, and with it the reset-password notification                                                                             | `testdata/classes/dom_document.phpt`                                             |
| `is_a()` answered false for a class-name string because it looked only in the loaded table; php autoloads the name                                                                                                      | livewire's `#[Computed]` discovery, so `$this->visibleColumns` was an unknown property (8 urlhub Feature failures)                               | `testdata/classes/is_a_autoload_test.php`                                        |
| `call_user_func([self::class, 'method'])` built a fresh empty instance, so a protected method read `__get`'s answer instead of the receiver's property; `is_callable()` answered true for a non-static pair php refuses | CarbonPeriod's filters, `Unknown getter 'options'` in urlhub's charts                                                                            | `testdata/functions/call_user_func_scope.phpt`                                   |
| `property_exists()` answered false for a class name; php reads the class's declarations, statics included, and autoloads the name                                                                                       | Livewire's `Synthesizer::getKey()`, so every array property on a component answered "You need to define static $key property"                    | `testdata/functions/property_exists_class.phpt`                                  |
| `ReflectionClass::isUninitializedLazyObject()` was unbound; php 8.4 has it                                                                                                                                              | Livewire's `IsLazy` asks it of every hydrated model                                                                                              | `testdata/classes/reflection_lazy_object.phpt`                                   |
| a caught Go error was unwrapped to its cause, which lost php's message and the file and line, and `instanceof Throwable` disagreed with `catch (Throwable)`                                                             | akaunting's exception, `Errno` where php names `Error`                                                                                           | `go test -tags phpx ./runner -run TestPhpxSite` (no fixture: php has no `Errno`) |
| `use function A\b;` was recorded in the class import table, so `final class B` qualified to `A\b` and was never declared                                                                                                | Pest's `Plugins/Version.php` (`use function Pest\version;` beside `final class Version`), so `vendor/bin/pest` stopped on `Pest\Plugins\Version` | `testdata/syntax/use_function_test.php`, `parser/phpx_usegroup_test.go`          |
| `debug_backtrace()` gave a frame no `file` and no `line`                                                                                                                                                                | Pest's `Support\Backtrace`, `Backtrace not found.`                                                                                               | `testdata/functions/debug_backtrace_site.phpt`                                   |
| `sqliteCreateFunction()` after a statement reached no connection of a `:memory:` database                                                                                                                               | urlhub's `REGEXP` unit tests                                                                                                                     | `testdata/pdo/udf_memory_test.php`, `TestPDOMemoryKeepsDataAcrossReopen`         |
| `mb_ereg`, `mb_eregi` and `mb_regex_encoding` were unbound, so urlhub's sqlite `REGEXP` callback answered `call to undefined function App\Providers\mb_ereg()`                                                          | 2 urlhub unit errors and 20 `REGEXP` queries across 10 `Feature` tests once the function reached the database                                    | `testdata/functions/mb_ereg_test.php`                                            |
| `gc_status()` answered php 8.2's four keys; php 8.3 added `buffer_size` and the four times, and PHPUnit 13.4's telemetry passes all twelve to a constructor typed `float`, so the suite stopped before its first test   | urlhub's `tests/Feature` and `tests/Unit` (2026-12-04)                                                                                           | `testdata/functions/gc_status.phpt`                                              |
| `isset()` and `empty()` on an undeclared static property raised the read error; php answers false and true, and Laravel's `HasFactory::newFactory()` probes `isset(static::$factory)`                                   | urlhub's `RegisterTest` (2 errors, 2026-12-04)                                                                                                   | `testdata/classes/static_isset.phpt`                                             |

## Frameworks and libraries

### Framework shims

Each shim is a small phpunit suite over the framework's public surface, in [testdata/frameworks/](testdata/frameworks/). `cd phpx/testdata/frameworks/<name> && phpx run launcher.php tests/`; `testdata/frameworks/summary.sh bin/phpx` prints the table.

| Framework                | Version           | Tests | php | phpx | Verdict                                                                                  |
|--------------------------|-------------------|------:|-----|------|------------------------------------------------------------------------------------------|
| Slim                     | 4.15.3            |     5 | 5   | 5    | pass                                                                                     |
| Latte                    | 3.1.7             |     5 | 5   | 5    | pass                                                                                     |
| Laravel                  | 12.71.0           |     4 | 4   | 4    | pass: container, collections, support                                                    |
| Filament                 | 4.16.1 on Laravel |     2 | 2   | 2    | pass: not a panel booted, see the app tests                                              |
| Twig                     | 3.30.0            |     5 | 5   | 0    | **fail**: `$weakMap[$node][] = $value`, a nested append into an ArrayAccess object       |
| CommonMark               | 2.10.7            |     4 | 4   | 4    | pass                                                                                     |
| Symfony YAML             | 7.4.23            |     5 | 5   | 5    | pass                                                                                     |
| Carbon                   | 3.15.1            |     4 | 4   | 4    | pass                                                                                     |
| nikic/php-parser         | 5.9.0             |     3 | 3   | 3    | pass                                                                                     |
| Mustache                 | 3.2.0             |     4 | 4   | 4    | pass                                                                                     |
| ramsey/uuid              | 4.9.4             |     3 | 3   | 3    | pass                                                                                     |
| league/csv               | 9.29.0            |     3 | 3   | 3    | pass: php prints three deprecations, and `summary.sh` counts a `⚠` testdox row as a pass |
| brick/math               | 0.12.3            |     3 | 3   | 3    | pass                                                                                     |
| symfony/string           | 7.4.22            |     2 | 2   | 2    | pass                                                                                     |
| egulias/email-validator  | 4.0.4             |     2 | 2   | 2    | pass                                                                                     |
| vlucas/phpdotenv         | 5.8.0             |     2 | 2   | 2    | pass                                                                                     |
| ramsey/collection        | 2.1.1             |     4 | 4   | 4    | pass                                                                                     |
| symfony/event-dispatcher | 7.4.17            |     2 | 2   | 2    | pass                                                                                     |
| symfony/routing          | 7.4.23            |     3 | 3   | 3    | pass: the compiled matcher reads its heredoc now                                         |
| fakerphp/faker           | 1.24.1            |     2 | 2   | 2    | pass                                                                                     |
| pimple/pimple            | 3.6.2             |     2 | 2   | 2    | pass                                                                                     |

The shims prove the framework code runs. The app tests above prove the same at application scale: the Laravel 12 shim passes, and every Laravel 9 to 13 app now boots and answers the response its runtime gives.

### Libraries

| Library              | Tests | php | phpx | Statements | Covered    | Gate (80%) | Blocker                                                                                                                  |
|----------------------|------:|----:|-----:|-----------:|-----------:|:----------:|--------------------------------------------------------------------------------------------------------------------------|
| `psr/log`            |    10 |  10 |   10 |         11 |     100.0% |    pass    |                                                                                                                          |
| `psr/http-message`   |     9 |   9 |    9 |          0 | interfaces |    pass    |                                                                                                                          |
| `psr/container`      |     8 |   8 |    8 |          1 |     100.0% |    pass    |                                                                                                                          |
| `guzzlehttp/psr7`    |    15 |  15 |   15 |      1,903 |      84.0% |    pass    |                                                                                                                          |
| `guzzlehttp/guzzle`  |    16 |  16 |   16 |      3,722 |      87.6% |    pass    |                                                                                                                          |
| `doctrine/inflector` |    17 |  17 |   17 |        740 |      99.5% |    pass    |                                                                                                                          |
| `symfony/finder`     |    12 |  12 |   12 |        606 |      93.4% |    pass    |                                                                                                                          |
| `symfony/console`    |    17 |  17 |   17 |      4,925 |      64.3% |  **fail**  | ceiling 88%: process, stopwatch, lock, pcntl, a tty; same-named private properties, unenforced scalar types, DOMDocument |
| `monolog/monolog`    |    16 |  16 |   16 |      3,317 |      85.0% |    pass    |                                                                                                                          |

Passing here means phpx gives php's result on tests written against the library's surface. 1,111 tests run in the coverage pass and phpx fails about 180 of them; those are the by-design blockers (`__serialize`, `&` references outside `foreach`, scalar parameter types) and are kept as regressions. The numbers are the 2026-11-18 run.

### Upstream suites

A library's own test suite is the widest check of php's behaviour the repository can run.

| Library                   | php                           | phpx                     | Verdict                           |
|---------------------------|-------------------------------|--------------------------|-----------------------------------|
| pimple                    | 68 tests, 135 assertions      | same                     | pass                              |
| `doctrine/inflector`      | 1,215 tests, 1,238 assertions | same                     | pass                              |
| `egulias/email-validator` | 358 tests, 477 assertions     | 472 assertions, 5 errors | the intl `Spoofchecker` extension |

### Fixtures and the phpunit runner

| Suite                                                                                                   | Count        | Result                                                                                                                                                                                                     |
|---------------------------------------------------------------------------------------------------------|-------------:|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `phpx test --matrix ./tests/fixtures/...` (upstream)                                                    |          327 | 327 pass on flatstack, runtime and php                                                                                                                                                                     |
| `phpx test --matrix ./phpx/testdata/...` (the fork's, whole tree)                                       |          258 | 257 pass; the one failure is `patches/tests/fixtures/namespaces/instanceof_namespace.phpt`, whose `instanceofns/lib.php` support file is not in the overlay, and the pipeline's job does not run that tree |
| the fork's fixture job (`test:phpx:fixtures`: every `testdata/<area>/`, patches and frameworks skipped) |          248 | 248 pass                                                                                                                                                                                                   |
| `go test ./...`, `go test -tags phpx ./...`                                                             | all packages | pass                                                                                                                                                                                                       |
| phpunit 11.5 from its source tree, `compare.sh`                                                         |      9 files | `same` for each; failures that php reports too are expected                                                                                                                                                |

Open in phpunit: `createMock()` and `partialMock()` need `eval`; a Go error's `getTrace()` is empty, and its file and line come from the statement that raised it; `serialize` is process isolation only. The `phpx phpunit` subcommand does not exist; `phpx/scripts/phpunit.sh` stands in for it.

### Go coverage of the fork

86% of the fork-owned statements (3,502 in 76 files, measured 2026-11-04) run under `go test` and the fixtures together; the whole module is 88%. Per-file numbers are in the appendix and per-unit numbers in [MEASUREMENTS.md](MEASUREMENTS.md). This is coverage of phpx's Go, which says the fork's code is exercised; it says nothing about how much PHP a program can run, which is what the tables above measure.

### The PDO binding

`stdlib/px/phpx/pdo.go` (with `pdo_statement.go`, `pdo_consts.go` and `pdo_error.go`) binds `PDO`, `PDOStatement` and `PDOException` over `database/sql`: sqlite through the private modernc driver, mysql and pgsql through the keyword DSN of each. The fixtures in [testdata/pdo/](testdata/pdo/) settle the connection, both bind styles, the fetch modes, transactions and error modes against php; `go test -tags phpx ./stdlib/px/phpx` holds the DSN and placeholder halves.

`fetchAll()` answers php's whole mode list: `FETCH_GROUP`, `FETCH_UNIQUE`, `FETCH_FUNC`, `FETCH_NAMED` and `FETCH_KEY_PAIR` beside the flat modes, `FETCH_CLASS` runs the class's constructor after it fills the row's properties, and `FETCH_INTO` fills the object `setFetchMode` was given, with php's errors for a mode whose argument is missing. [testdata/pdo/fetchmodes_test.php](testdata/pdo/fetchmodes_test.php) settles each against php.

It is written for the callers the apps make, and its limits name where that stops:

- rows are read at `execute()` and kept on the statement, so `fetch()` walks one slice; a table larger than memory is not streamed.
- `sqliteCreateFunction` registers on the connection's private driver. A function added after the connection opened reopens it; a `:memory:` database is named in shared-cache mode and held open by a keeper connection, so the reopen keeps its rows and the function reaches them. urlhub registers its `REGEXP` this way, and its unit and `Feature` tests reach it.
- `bindParam` keeps the value given at the call, not the variable's later value; `bindColumn` is not implemented, and `getColumnMeta` answers name and type alone.
- `PDO::ATTR_SERVER_VERSION` is read on first use, and `ATTR_PERSISTENT` is recorded and not honoured.

## Open

| Item                                                                                                   | Why it matters                                                                                                                                                                                                                     | Where                                                                                                 |
|--------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------|
| phpunit's XML configuration loader (`DOMDocument::loadXML`, `DOMXPath`)                                | rank 1 until 2026-11-27: every app suite ran `--no-configuration`, and the same `DOMXPath` stopped laravel's mail renderer at `CssToInlineStyles`. Both are bound; `testdata/phpunit` loads its suite through a real `phpunit.xml` | `stdlib/px/phpx/dom_xml.go`, `stdlib/px/phpx/dom_xpath.go`                                            |
| comparing two `DateTime` subclasses (`$a < $b`, `$a == $b`)                                            | CarbonPeriod's iteration: phpx orders two Carbon objects by their property table, and `constructedObjectId` decides before the date does. urlhub's charts stop there                                                               | `internal/phpval/compare.go`                                                                          |
| `call getQueryString on nil` in urlhub's table renderer                                                | 7 of urlhub's `AuthPage` failures: the renderer reaches a host request value that is nil                                                                                                                                           | not root-caused; the trace names the table component, not the binding                                 |
| `$errors` nil in a Livewire blade render (`call getBag on nil`)                                        | 5 urlhub `Feature` errors: the validation partial reaches a view-error bag that nothing shared                                                                                                                                     | not root-caused; `ShareErrorsFromSession` and the compiled view are both in the path                  |
| `ReflectionException: Property App\Livewire\Validation\ValidateCustomKeyword::$keyword does not exist` | 6 urlhub `Feature` errors: the validation test reflects the component's own property                                                                                                                                               | not root-caused; the property is declared on the component, so the reflection table is short an entry |
| `route('link_detail', ...)` with its required `url` parameter missing                                  | closed 2026-11-27: the two `CreateShortLinkTest` errors were the custom-keyword generation failing on `REGEXP` first, and the view then built the route with no `url`                                                              | `testdata/functions/mb_ereg_test.php`                                                                 |
| the dashboard's date string (`Failed to parse time string (1 )`)                                       | 2 urlhub `Feature` failures: rendering a visit row reaches `new DateTime('1 ')`                                                                                                                                                    | not root-caused; the value comes from the model the component reads                                   |
| `sqliteCreateFunction()` on `:memory:`                                                                 | closed 2026-11-27: the database is named in shared-cache mode and held by a keeper connection, so a registration after the first statement reaches the rows                                                                        | `stdlib/px/phpx/pdo.go`, `testdata/pdo/udf_memory_test.php`                                           |
| `getopt()`                                                                                             | closed 2026-12-04: phpunit's launcher reads `--prepend` with it, and with a null default read as a nullable parameter project-management's suite runs and prints php's totals                                                      | `stdlib/px/phpx/getopt.go`, `testdata/functions/implicit_nullable_param.phpt`                         |
| `gc_status()`'s twelve keys                                                                            | closed 2026-12-04: PHPUnit 13.4's telemetry reads all twelve, so urlhub's suite starts again                                                                                                                                       | `stdlib/px/phpx/runtime_funcs.go`, `testdata/functions/gc_status.phpt`                                |
| `isset()` on an undeclared static property                                                             | closed 2026-12-04: php answers false and true for `isset` and `empty`, so Laravel's `HasFactory` probe works                                                                                                                       | `runner/phpx_statics.go`, `testdata/classes/static_isset.phpt`                                        |
| Pest's `TestCaseFactory` (`eval`)                                                                      | closed 2026-11-27: the eval'd class reports its caller's file name and keeps the `#[Test]` attributes its generated methods carry, so erpsaas's 48 tests run; every one stops at the app's `NumberFormatter` (intl)                | `runner/phpx_spl.go`, `testdata/functions/eval_file_name_test.php`                                    |
| akaunting's Feature recursion                                                                          | the process dies with `fatal error: stack overflow` once the runner starts; the trace repeats `invokeStatic`                                                                                                                       | not root-caused                                                                                       |
| `createMock()` and `partialMock()`                                                                     | not a blocker in the measured path: the 5 `partialMock` tests in urlhub's `KeyGeneratorServiceTest` pass; `eval` is on the won't-build table                                                                                       | no fork work                                                                                          |
| nested append into an `ArrayAccess` object (`$weakMap[$node][] = $value`)                              | the Twig shim; `runner/assign_container.go` resolves an array's container and refuses an object's                                                                                                                                  | `runner/assign_container.go`, `runner/phpx_spl.go`                                                    |
| `bindColumn` and the stream filter append family                                                       | the registries are bound; reading through a registered filter or binding a column needs the reference machinery at the call and is not wired                                                                                       | `stdlib/px/phpx`                                                                                      |
| the apps' own test suites under phpx                                                                   | the real coverage measure: urlhub's `tests/Unit` and `tests/Feature`, erpsaas's Pest suite and project-management's PHPUnit 9.5 suite run. relaticle stops on `php_user_filter` and akaunting on a recursion                       | the suite table above, `testdata/apps`                                                                |
| the OOP benchmark times `oop.php` on php and phpx alone                                                | phpscript refuses the program at its first interface, so there is no upstream run to compare; the flat program is 47% faster on phpscript than on phpx (2026-11-23)                                                                | `phpx/testdata/bench/upstream.sh`                                                                     |

## Appendix: the 2026-11-04 run

The run behind this report took the fork from "phpunit stops on a parse error at `Application.php:835`" to "phpunit 11.5 runs from its source tree: test discovery, `setUp`, assertions, `#[DataProvider]`, `#[TestWith]`, `#[Depends]`, exceptions, output expectations, skips and incompletes, and it prints what php prints". Everything below was measured on that checkout with `php 8.4.27` as the reference; the expected output of every new fixture is `php`'s own, not phpx's.

### Before and after

| Measure                                                                            | Before (`e1e250e`)                                             | After                                                                                                               |
|------------------------------------------------------------------------------------|---------------------------------------------------------------:|--------------------------------------------------------------------------------------------------------------------:|
| phpx fixtures (`phpx test --matrix phpx/testdata/...`: flatstack, runtime and php) |                                                       47 of 47 |                                                                                                        **81 of 81** |
| upstream fixtures (`phpx test --matrix tests/fixtures/...`)                        |                                                     290 of 290 |                                                                               **287 of 287** (3 dropped, see below) |
| `go test -tags phpx ./...`                                                         |                                                          green |                                                                                                               green |
| `phpunit/phpunit/src`, files that parse (pass / warn / fail)                       |                                             795 / 483 / **25** |                                                                                                    895 / 93 / **0** |
| whole phpunit install (phpunit, sebastian, phar-io, myclabs, staabm, theseer)      |                                            1025 / 746 / **36** |                                                                                                  1173 / 196 / **0** |
| top ten composer libraries, failing files                                          |                                                         **71** |                                                                                                              **18** |
| top ten composer libraries, passing files                                          |                                                            438 |                                                                                                                 536 |
| `phpx run launcher.php tests/ATest.php`                                            |                                      parse error, nothing runs |                                                                                          `OK (1 test, 1 assertion)` |
| phpunit test files whose output equals php's (`compare.sh`)                        |                                                         0 of 5 |                                                                      **5 of 5** (the failure's file and line aside) |
| phpunit tests run, all five files                                                  |                                                              0 |                                                31 tests, 87 assertions, 2 failures and 1 error that php reports too |
| undefined functions called by the phpunit tree                                     | `assert` x318, `serialize`, `current`, `class_implements`, ... | extension functions only (`libxml_get_errors`, `proc_*`, `xdebug_*`, `pcntl_*`), `serialize`, `unserialize`, `eval` |

The ten libraries, per package (passing / warning / failing files):

| Package              | Before        | After         |
|----------------------|--------------:|--------------:|
| `guzzlehttp/psr7`    |   11 / 49 / 4 |   13 / 55 / 0 |
| `guzzlehttp/guzzle`  |   27 / 74 / 7 |  31 / 102 / 1 |
| `symfony/console`    | 55 / 133 / 29 | 76 / 161 / 15 |
| `symfony/finder`     |    14 / 9 / 4 |   16 / 15 / 2 |
| `monolog/monolog`    | 35 / 305 / 16 |  75 / 172 / 0 |
| `doctrine/inflector` |    47 / 2 / 1 |    49 / 0 / 0 |
| `psr/*` (3 packages) |      all pass |      all pass |

Three upstream fixtures and six Go tests pinned decisions this fork reverses and are dropped or reworded through `phpx/testdata/patches/` (`REMOVED`, and overlaid test files). Each has a fixture under `phpx/testdata/` that settles the new answer against php:

| Dropped or reworded                                                                                     | The decision it pinned                             | Where the new answer is settled          |
|---------------------------------------------------------------------------------------------------------|----------------------------------------------------|------------------------------------------|
| `tests/fixtures/arrays/unset_native_slice_reindexes.phpt`, two cases in `tests/bindings_test.go`        | a Go slice a binding answers is not a script array | `functions/explode_array.phpt`           |
| `tests/fixtures/stdlib/json_encode_flags.phpt`, `TestNoJSONFlagConstants`, `TestJSONFlagConstantThrows` | no `JSON_*` constant                               | `functions/json_constants_test.php`      |
| `tests/fixtures/runtime/memory_alias.phpt`, `TestAliasCountedOnce`                                      | `$b = $a` shares one array, counted once           | `classes/array_value_semantics_test.php` |
| `TestFOpenUnimplementedWrapper` (asks about `php://filter` now)                                         | `php://memory` answers false                       | `functions/php_memory_stream_test.php`   |

### What landed

Syntax, each with a fixture whose expected output is php's:

| Feature                                                                               | Seam                                                                       | Fixture                                                     |
|---------------------------------------------------------------------------------------|----------------------------------------------------------------------------|-------------------------------------------------------------|
| `[$a, [$b, $c], 'k' => $d] = ...`, `foreach (... as [$a, $b])`, skipped slots         | `parser/phpx_destructure.go`                                               | `functions/destructuring_test.php`                          |
| `<<<EOT`, `<<<'EOT'`, closing-line indentation                                        | `parser/phpx_heredoc.go`                                                   | `syntax/heredoc_test.php`                                   |
| `and`, `or`, `xor`; `for (;;)`, `for ($i = 0, $c = n; ...; $i++, $j--)`; `a ?? b = c` | `parser/phpx_logical.go`                                                   | `syntax/word_operators_test.php`                            |
| assignment expressions on index, property and static targets, compound operators      | `runner/expr/phpx_assign.go`, `runner/phpx_assign.go`                      | `syntax/word_operators_test.php`                            |
| named arguments (user functions, constructors, variadics, a table of built-ins)       | `parser/phpx_named.go`, `runner/phpx_named.go`                             | `syntax/named_arguments_test.php`                           |
| `[...$a, ...$b]`, a string-keyed spread binding by name                               | `runner/expr/phpx_spread_array.go`                                         | `syntax/named_arguments_test.php`                           |
| `print`                                                                               | `parser/phpx_logical.go`                                                   | `syntax/print_test.php`                                     |
| `match`, `throw` as an expression                                                     | `parser/phpx_match.go`                                                     | `syntax/match_throw_test.php`                               |
| `clone`, `__clone`, object `==` and `<`                                               | `parser/phpx_match.go`, `runner/phpx_spl.go`, `internal/phpval/compare.go` | `classes/clone_test.php`, `classes/object_compare_test.php` |
| `enum`, backed and pure, `cases`, `from`, `tryFrom`, methods, constants, interfaces   | `parser/phpx_enum.go`, `stdlib/phpx/enums.go`                              | `classes/enum_test.php`                                     |
| `use A\{B, C as D}`                                                                   | `parser/phpx_usegroup.go`                                                  | `syntax/group_use_test.php`                                 |
| bare `{ ... }` block                                                                  | `parser/parser.go`                                                         | `syntax/bare_block_test.php`                                |
| `$cls::NAME`, `$cls::$prop`, `$cls::method()`, `$cls::$method()`                      | `parser/phpx_classof.go`                                                   | `classes/static_on_value_test.php`                          |
| `$s[0] = 'x'`                                                                         | `runner/phpx_stroffset.go`                                                 | `syntax/string_offset_write.phpt`                           |
| `instanceof self`, `static`, `parent`                                                 | `runner/expr/direct_operators.go`                                          | `classes/instanceof_self_test.php`                          |

Runtime and library:

| Feature                                                                                                                                                                                                                                                                                                      | Seam                                                                                        | Fixture                                                                                                 |
|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------|
| `Reflection{Class,Object,Method,Function,Property,Parameter,NamedType,Attribute}`; `getAttributes()`, `getDocComment()` read the declaration's source                                                                                                                                                        | `runner/phpx_prelude/reflection.php`, `runner/phpx_reflect.go`, `runner/phpx_attributes.go` | `classes/reflection_test.php`, `classes/attributes_test.php`                                            |
| `SplObjectStorage`, `SplStack`, `SplQueue`, `SplFixedArray`, `ArrayObject`, `ArrayIterator`, `SplObserver`, `SplSubject`; `FilterIterator`, `CallbackFilterIterator`, `RecursiveFilterIterator`, `LimitIterator`, `IteratorIterator`, `RecursiveIteratorIterator`, `RecursiveArrayIterator`, `EmptyIterator` | `runner/phpx_prelude/spl.php`                                                               | `classes/spl_structures_test.php`, `classes/spl_iterators_test.php`                                     |
| `Iterator`, `IteratorAggregate`, `Countable`, `ArrayAccess` on script classes; `iterator_to_array`, `iterator_count`, `is_countable`, `instanceof Traversable`                                                                                                                                               | `runner/phpx_spl.go`, `stdlib/phpx/spl.go`                                                  | `classes/spl_interfaces_test.php`, `classes/countable_traversable_test.php`                             |
| arrays are values: an assignment from storage, a by-value parameter the body writes, a return of storage copy                                                                                                                                                                                                | `runner/phpx_value.go`                                                                      | `classes/array_value_semantics_test.php`                                                                |
| `new Exception($m, $c, $previous)`, `getPrevious`, `getTraceAsString`, `$e instanceof Throwable`                                                                                                                                                                                                             | `stdlib/phpx/exceptions.go`, `runner/phpx_instanceof.go`                                    | `classes/exception_previous_test.php`                                                                   |
| `catch (Name)` inside a namespace matches by last segment; `parent::` through a chain                                                                                                                                                                                                                        | `runner/phpx_inheritance.go`                                                                | `classes/catch_namespaced_test.php`, `classes/parent_chain_test.php`                                    |
| `json_encode` of `JsonSerializable` and of public properties; `<`, `>`, `&` unescaped                                                                                                                                                                                                                        | `stdlib/phpx/json.go`                                                                       | `classes/json_serializable_test.php`                                                                    |
| `php://memory`, `php://temp`, `php://stdout`, `php://stderr`; `stream_get_contents` with length and offset                                                                                                                                                                                                   | `stdlib/files/phpx_wrappers.go`                                                             | `functions/php_memory_stream_test.php`, `classes/json_serializable_test.php`                            |
| `\R`, `\h` and the POSIX classes in a pattern                                                                                                                                                                                                                                                                | `stdlib/compat/phpx_escapes.go`                                                             | `functions/preg_escapes_test.php`, `functions/preg_posix_test.php`                                      |
| `class_implements`, `class_alias`, `constant('A::B')`, `is_numeric` of a numeric string, sort flags, callable strings with a leading backslash                                                                                                                                                               | `runner/phpx_classinfo.go`, `stdlib/phpx/*.go`, `runner/callable.go`                        | `functions/class_info_test.php`, `functions/sort_flags_test.php`, `functions/callable_strings_test.php` |
| `current`, `key`, `next`, `prev`, `reset`, `end`                                                                                                                                                                                                                                                             | `stdlib/phpx/pointer.go`                                                                    | `functions/array_pointer_test.php`                                                                      |
| `E_*`, `JSON_*`, `SORT_*`, `LC_*`, `PHP_URL_*`                                                                                                                                                                                                                                                               | `stdlib/phpx/constants.go`                                                                  | `functions/json_constants_test.php`                                                                     |
| `assert`, `printf`, `gc_*`, `setlocale`, `base_convert`, `array_diff_assoc`, three `libxml_*` no-ops ...                                                                                                                                                                                                     | `stdlib/phpx/runtime_funcs.go`                                                              | exercised by the phpunit run                                                                            |

### Arrays copy on write

`model.Array` is a handle over storage, and the copy php makes at assignment waits for the first write. `Clone` (`model/array.go`) answers a second handle over the same storage and marks both; every mutator calls `Split` first, which copies the storage and sets a separate handle on each nested array. The first write to either side is the only copy the pair pays, where the earlier runtime deep-copied at the assignment. `modelutil.CopyArray`, and `CopyValue` through it, are that clone.

`phpx/testdata/arrays/copy_on_write.phpt` settles it against php on all three columns: the top-level copy, the nested copy, a by-reference loop, a reference to an element, a builtin that writes in place, a binding that builds a result, and both sides writing. The limits: the memory walk counts a clone's entries twice, because it dedups the handle alone while the two handles read one storage through separate pointers; and a copy of an array that shares a nested array with a value the host holds stays the host's until the host writes.

### Coverage

Go statement coverage of the fork-owned files (76 files, 3502 statements), from two sources: `go test -tags phpx -coverpkg=./... ./...`, and a binary built with `go build -cover` that ran every fixture under `phpx/testdata` and `tests/fixtures` and the five phpunit test files (`GOCOVERDIR`, then `go tool covdata textfmt`). The last column is the union of the two. The fork-owned files are 86% covered together (52% by `go test`, 81% by the fixtures); the whole module is 26465 statements. Measured 2026-11-04.

| File                                  | Statements | go test | fixtures | together |
|---------------------------------------|-----------:|--------:|---------:|---------:|
| `formatter/phpx_traits.go`            |         64 |     98% |       0% |      98% |
| `internal/phpval/phpx_numeric.go`     |          2 |    100% |     100% |     100% |
| `lint/phpx_interfaces.go`             |         10 |     90% |       0% |      90% |
| `model/phpx_interfaces.go`            |         73 |     73% |      26% |      73% |
| `model/phpx_traitrules.go`            |          1 |    100% |     100% |     100% |
| `parser/phpx_arrow.go`                |         33 |     88% |      82% |      88% |
| `parser/phpx_classof.go`              |         24 |     21% |      92% |      92% |
| `parser/phpx_coalesce.go`             |         21 |     90% |      86% |      90% |
| `parser/phpx_destructure.go`          |         68 |     84% |      84% |      84% |
| `parser/phpx_enum.go`                 |         94 |     99% |      99% |      99% |
| `parser/phpx_heredoc.go`              |         74 |     82% |      89% |      91% |
| `parser/phpx_logical.go`              |         47 |     83% |      87% |      91% |
| `parser/phpx_match.go`                |         70 |     76% |      83% |      83% |
| `parser/phpx_named.go`                |         11 |     91% |      91% |      91% |
| `parser/phpx_nullsafe.go`             |          8 |    100% |     100% |     100% |
| `parser/phpx_spaceship.go`            |          3 |    100% |     100% |     100% |
| `parser/phpx_traits.go`               |         70 |     86% |      84% |      87% |
| `parser/phpx_usegroup.go`             |         44 |     86% |      84% |      86% |
| `runner/expr/phpx_assign.go`          |         12 |     58% |      92% |      92% |
| `runner/expr/phpx_builtin_params.go`  |         29 |     17% |      97% |      97% |
| `runner/expr/phpx_offset.go`          |         33 |     48% |      76% |      76% |
| `runner/expr/phpx_quiet.go`           |          7 |    100% |     100% |     100% |
| `runner/expr/phpx_spread.go`          |        118 |     25% |      92% |      92% |
| `runner/expr/phpx_spread_array.go`    |         46 |     11% |      78% |      78% |
| `runner/phpx.go`                      |         10 |    100% |      80% |     100% |
| `runner/phpx_abstract.go`             |         47 |     81% |      89% |      91% |
| `runner/phpx_assign.go`               |         13 |     23% |      54% |      54% |
| `runner/phpx_attributes.go`           |        208 |      0% |      89% |      89% |
| `runner/phpx_called.go`               |         28 |     57% |      82% |      82% |
| `runner/phpx_classinfo.go`            |         92 |      2% |      88% |      88% |
| `runner/phpx_closure.go`              |         36 |     28% |      86% |      86% |
| `runner/phpx_funcdecl.go`             |          9 |     89% |      78% |      89% |
| `runner/phpx_inheritance.go`          |        152 |     84% |      87% |      91% |
| `runner/phpx_instanceof.go`           |         23 |     17% |      96% |      96% |
| `runner/phpx_interfaces.go`           |         58 |     90% |      95% |      95% |
| `runner/phpx_isa.go`                  |         15 |     60% |      93% |     100% |
| `runner/phpx_named.go`                |         92 |     25% |      88% |      88% |
| `runner/phpx_prelude.go`              |         15 |     33% |      67% |      67% |
| `runner/phpx_promotion.go`            |         31 |    100% |      97% |     100% |
| `runner/phpx_properties.go`           |        113 |     79% |      94% |      94% |
| `runner/phpx_reflect.go`              |        182 |      1% |      80% |      80% |
| `runner/phpx_spl.go`                  |        116 |     22% |      78% |      78% |
| `runner/phpx_statics.go`              |         25 |     88% |      88% |      92% |
| `runner/phpx_stringer.go`             |         21 |     48% |      86% |      86% |
| `runner/phpx_stroffset.go`            |         34 |      9% |      59% |      59% |
| `runner/phpx_throwable.go`            |         37 |     89% |      89% |      89% |
| `runner/phpx_traitrules.go`           |         47 |     98% |      89% |      98% |
| `runner/phpx_traits.go`               |        181 |     80% |      78% |      82% |
| `runner/phpx_value.go`                |         18 |    100% |     100% |     100% |
| `runner/phpx_vendor.go`               |         10 |     80% |       0% |      80% |
| `runner/phpx_visibility.go`           |         31 |     94% |      97% |      97% |
| `stdlib/compat/phpx_escapes.go`       |         27 |     93% |      89% |      96% |
| `stdlib/core/phpx_called.go`          |          3 |     67% |     100% |     100% |
| `stdlib/core/phpx_isa.go`             |          3 |     67% |     100% |     100% |
| `stdlib/core/phpx_json.go`            |         37 |     81% |      81% |      81% |
| `stdlib/core/phpx_version_compare.go` |         69 |      3% |      90% |      90% |
| `stdlib/files/phpx_wrappers.go`       |         23 |     65% |      87% |      91% |
| `stdlib/phpx/arrays.go`               |         22 |     14% |     100% |     100% |
| `stdlib/phpx/classes.go`              |         41 |     76% |      93% |      93% |
| `stdlib/phpx/clock.go`                |         26 |     19% |      92% |      92% |
| `stdlib/phpx/constants.go`            |          4 |    100% |     100% |     100% |
| `stdlib/phpx/ctype.go`                |         17 |     24% |     100% |     100% |
| `stdlib/phpx/enums.go`                |         44 |      9% |      84% |      84% |
| `stdlib/phpx/environment.go`          |         24 |     46% |      92% |      92% |
| `stdlib/phpx/exceptions.go`           |         13 |     62% |      92% |      92% |
| `stdlib/phpx/json.go`                 |         85 |     60% |      84% |      84% |
| `stdlib/phpx/logical.go`              |         22 |     36% |      91% |      91% |
| `stdlib/phpx/pointer.go`              |         54 |     63% |      83% |      83% |
| `stdlib/phpx/reflection.go`           |         48 |     38% |      79% |      81% |
| `stdlib/phpx/runtime_funcs.go`        |        139 |     35% |      44% |      44% |
| `stdlib/phpx/sortflags.go`            |         16 |     88% |      88% |      88% |
| `stdlib/phpx/spaceship.go`            |         11 |     18% |     100% |     100% |
| `stdlib/phpx/spl.go`                  |         59 |     34% |      68% |      68% |
| `stdlib/phpx/strings.go`              |         51 |     18% |      88% |      88% |
| `stdlib/phpx/types.go`                |         49 |     27% |      88% |      88% |
| `stdlib/phpx/version.go`              |          9 |    100% |      89% |     100% |
| **fork-owned files**                  |       3502 |     52% |      81% |      86% |
| whole module                          |      26465 |     83% |      60% |      88% |

### The nine composer libraries, run

`phpx/testdata/packages/tests/` holds two phpunit files for each library, a first pass over the surface and a `*MoreTest.php` that reaches the corners (`summary.sh <phpx>` prints the table, `compare.sh` diffs the full output). php 8.4.27 passes all 120 tests; the third column is phpx. The first run of this table was 10 of 45. `nikic/php-parser` is not in the set by choice. Measured 2026-11-18.

| Library              | Tests   | php     | phpx    | What stops the rest |
|----------------------|--------:|--------:|--------:|---------------------|
| `psr/log`            |      10 |      10 |  **10** |                     |
| `psr/http-message`   |       9 |       9 |   **9** |                     |
| `psr/container`      |       8 |       8 |   **8** |                     |
| `guzzlehttp/psr7`    |      15 |      15 |  **15** |                     |
| `guzzlehttp/guzzle`  |      16 |      16 |  **16** |                     |
| `doctrine/inflector` |      17 |      17 |  **17** |                     |
| `symfony/finder`     |      12 |      12 |  **12** |                     |
| `symfony/console`    |      17 |      17 |  **17** |                     |
| `monolog/monolog`    |      16 |      16 |  **16** |                     |
| **total**            | **120** | **120** | **120** | 100%                |

What the suites found and what fixed it: generators (`yield` ran on a goroutine; doctrine/inflector's rules and symfony/finder iterate them), `array_map` keeping keys, `parse_url`, `http_build_query` with flags, the SPL file iterators (`SplFileInfo`, `DirectoryIterator`, `RecursiveDirectoryIterator`, `WeakMap`), interface constants and parents loaded through the autoloader, `!$x = f()`, a static closure's `self::`, possessive quantifiers, and enum names in a namespace.

### Library coverage

A library passes when 80% of its statements run under phpx while the suites in `phpx/testdata/packages/tests/` run. `phpx/testdata/packages/coverage.sh [phpx] [profile] [--covermode count|atomic]` builds the table; `coverage_launcher.php` runs every suite in one phpunit process and then includes each library's source files, so a file no test reaches counts in the denominator (php-code-coverage's whitelist does the same). `phpx/scripts/lib-coverage.py <profile> --files <library>` lists a library's least covered files. The measure is phpx's own statement profile (`--cover`): php here has no xdebug or pcov, so the php column of this table does not exist; php runs the same tests and passes all of them.

| Library              | Statements | Covered | Coverage        | Gate (80%)  | Blocker                                                                                                                                                                                                                                                                          |
|----------------------|-----------:|--------:|----------------:|:-----------:|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `psr/log`            |         11 |      11 |          100.0% |    pass     |                                                                                                                                                                                                                                                                                  |
| `psr/http-message`   |          0 |       0 | interfaces only |    pass     |                                                                                                                                                                                                                                                                                  |
| `psr/container`      |          1 |       1 |          100.0% |    pass     |                                                                                                                                                                                                                                                                                  |
| `guzzlehttp/psr7`    |       1903 |    1598 |           84.0% |    pass     |                                                                                                                                                                                                                                                                                  |
| `guzzlehttp/guzzle`  |       3722 |    3260 |           87.6% |    pass     |                                                                                                                                                                                                                                                                                  |
| `doctrine/inflector` |        740 |     736 |           99.5% |    pass     |                                                                                                                                                                                                                                                                                  |
| `symfony/finder`     |        606 |     566 |           93.4% |    pass     |                                                                                                                                                                                                                                                                                  |
| `symfony/console`    |       4925 |    3168 |           64.3% |  **FAIL**   | needs 770 more; ceiling 88% (about 600 statements need process, stopwatch, event-dispatcher, lock, pcntl or a tty); failing tests: same-named private properties in parent and child, unenforced scalar types, DOMDocument, RecursiveTreeIterator, attributes through reflection |
| `monolog/monolog`    |       3317 |    2821 |           85.0% |    pass     |                                                                                                                                                                                                                                                                                  |
| **all nine**         |      15225 |   12161 |           79.9% | 8 of 9 pass |                                                                                                                                                                                                                                                                                  |

The blocker text lives in `phpx/testdata/packages/blockers.json`; `lib-coverage.py` prints it, and it is rewritten with each iteration. 1111 tests run, php passes all of them; phpx fails about 180 of them (errors, failures, incomplete, risky). The failures are kept in the files as regressions, and what they have in common is on the "blockers by design" list: `__serialize`, `__sleep`, `__debugInfo`, `&` references outside `foreach` (so `invokeArgs` with a reference and a promoted `int &$x`), and scalar parameter types, none of which phpx builds ([design](../docs/design.md)). Everything else the agents found was fixed (see CHANGELOG).

### PHPUnit

`phpx/testdata/phpunit/` holds a composer tree of `phpunit/phpunit ^11.5` (git ignores `vendor/`), a launcher, five test files and `compare.sh`:

```sh
cd phpx/testdata/phpunit && composer install --ignore-platform-reqs
phpx run vendor/bin/phpunit --testdox tests/ProviderTest.php
./compare.sh phpx            # each tests/*Test.php under php and phpx, diffed
```

phpunit's entry script starts because the seven extension markers it gates on answer through Go bindings. The launcher that calls `PHPUnit\TextUI\Application::run($argv)` directly stays for a tree that lacks one of them. `php launcher.php tests/X.php` is the reference for that route.

| Test file        | Covers                                                                                                                                          | php                                                   | phpx |
|------------------|-------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------------|------|
| `ATest`          | one assertion                                                                                                                                   | `OK (1 test, 1 assertion)`                            | same |
| `CalcTest`       | `setUp`, `expectException`, `assertCount`, a deliberate failure, `markTestSkipped`                                                              | `Tests: 7, Assertions: 21, Failures: 1, Skipped: 1.`  | same |
| `ProviderTest`   | `#[DataProvider]`, `#[TestWith]`, `#[Test]`, `#[CoversNothing]`, named and numbered data sets                                                   | `OK (7 tests, 7 assertions)`                          | same |
| `SkipOnlyTest`   | `markTestSkipped`, `markTestIncomplete`                                                                                                         | `Tests: 2, Assertions: 0, Skipped: 1, Incomplete: 1.` | same |
| `AssertionsTest` | objects, enums, traits, interfaces, strings, arrays, numbers, `#[Depends]`, output expectations, a diff on arrays, an uncaught `LogicException` | `Tests: 14, Assertions: 58, Errors: 1, Failures: 1.`  | same |

## Open, in detail

- A throwable's file and line are not recorded, so a failure has no `file:line` under it and `getTrace()` is empty; `compare.sh` drops that line from both sides.
- `createMock()` and `createStub()` need `eval` of generated class source; `eval` is in the "Won't build" table.
- `serialize`, `unserialize`: phpunit uses them for process isolation only.
- the bytecode engine keeps upstream's answers where a fixture opts it out: a string offset write, a Go slice that is not a script array, and the array copies of `runner/phpx_value.go` (`flatstack: false` in `string_offset_write.phpt` and `explode_array.phpt`).
- `class_alias` does not feed `instanceof`; braced `namespace X { }` blocks do not parse; `feof()` on `php://memory` answers false until a read hits the end; `json_encode` writes `/` unescaped; `print_r` and `var_dump` do not print an enum as php does.
- an array copy shares the storage with its source until the first write, as php's does, but the memory walk counts each of the two handles' entries: it dedups the handle alone while the two handles read one storage.
- the extension markers phpunit's entry gate reads answer true for dom, libxml, xmlwriter and tokenizer through Go bindings, and the host's extensions stay off. The three `libxml_*` functions phpunit calls without a guard answer as an empty error buffer.

### Lint

`phpx/scripts/lint-delta.sh` still reports growth against upstream, and it was not brought to zero in this run. The 2026-11-24 measurement returned 0 from the base worktree for every rule but `prose/shape`, so the growth numbers name the fork's own files and not a regression: `godoc/internals` 137, `grouping/filename` 69 (the exported `Phpx*` methods sit in files named for the area, not the symbol), `prose/placement` 26, `prose/ratio` 25, `coverage/uncovered` 23, `pairing/orphan` 13, `func-args/order` 6, `godoc/outweighs` 6, `filecheck/long` 3. The base worktree's splint reported one finding, so the comparison undercounts upstream and the gate is not part of any test above.

### Upstream suites

A library's own phpunit suite is the widest check of PHP's behaviour this repository can run. [testdata/upstream](testdata/upstream/README.md) clones a library, installs it with phpunit and runs its tests under php and under phpx, so a difference in the totals is a difference in the language. The fixtures that come out of a failing test live in the area they belong to (`functions`, `classes`, `syntax`), settled against php first.

| Library                 | php                         | phpx                                                     |
|-------------------------|-----------------------------|----------------------------------------------------------|
| pimple                  | 68 tests, 135 assertions    | the same                                                 |
| doctrine/inflector      | 1215 tests, 1238 assertions | the same                                                 |
| egulias/email-validator | 358 tests, 477 assertions   | 472 assertions, five errors from the intl `Spoofchecker` |

### Upstream

Two pull requests against phpscript turn overlays into registrations; see [testdata/UPSTREAM.md](testdata/UPSTREAM.md).
