# phpx testing report

phpx runs PHP on Go. This report measures what a team that wants to put a Laravel or Filament application on phpx can rely on today, and what each number does and does not mean. It runs five open-source consumer apps, at the commits below, through five consumer tests and each app's own test suite. The reference is `php 8.4.28`, and every expected output comes from php.

This run re-measured simple-cms, erpsaas and akaunting's `Auth` directory at the compound-assignment, DateTimeZone-subclass and nested-alternative-if fixes, measured akaunting's `Banking` directory for the first time and re-ran `Common` in one `--cover` process. simple-cms's Pest 5.3 suite passes 254 of 254 at 623 assertions in 11:29 plain and 12:21 under `--cover`, up from 242 of 254, and its union covers 352 of 390 `app/` statements (90.3%). erpsaas's Pest 3.8 suite passes 49 of 49 at php's 365 assertions in 4:22 plain and 4:45 under `--cover`, and its union covers 1,506 of 7,213 `app/` statements (20.9%), up from 1,475 (20.4%). akaunting's `Auth` passes 15 of 15 at 42 assertions and covers 2,154 of 21,245 (10.1%), up from 14 of 15 and 2,089 (9.8%); `Common` passes 53 of 53 at php's 285 assertions and covers 4,308 of 21,245 (20.3%), up from 51 of 53 and 4,124 (19.4%); and `Banking` passes 68 of 76 at 205 assertions in 1:09:19 at 3.33 GB, where php passes 76 of 76 at 235 assertions in 2:11 with 10 deprecations, and covers 4,287 of 21,245 (20.2%) across 358 of 1,086 files. The other rows stand from their last runs at the same commits: urlhub and dewakoding-project-management, and akaunting's `Document`, `Settings`, `Purchases`, `Sales`, `Wizard`, `Commands`, `Email` and `Performance`.

| What moved | Before | After |
|---|---|---|
| simple-cms's suite and union, after compound assignment reads and writes a magic property | 242 of 254, 12 fail at 618 assertions; union 350 of 390 (89.7%) | **254 of 254 at 623 assertions** in 11:29 plain, 12:21 under `--cover`; union **352 of 390 (90.3%)**, 62 of 71 files |
| erpsaas's suite and union, after a DateTimeZone subclass sets a date's zone | 49 of 49 plain, 48 of 49 at 360 assertions under `--cover`; 1,475 of 7,213 (20.4%) | **49 of 49 at 365 assertions** in 4:22 plain, 4:45 under `--cover`; union **1,506 of 7,213 (20.9%)**, 139 of 400 files |
| akaunting's `tests/Feature/Auth`, after a nested alternative-syntax `if` keeps its enclosing `else` | 14 of 15, 42 assertions; 2,089 of 21,245 (9.8%) across 215 files | **15 of 15 at 42 assertions** in 16:24 at 1.78 GB; **2,154 of 21,245 (10.1%)**, 216 of 1,086 files |
| akaunting's `tests/Feature/Common` | 51 of 53, 4,124 of 21,245 (19.4%), the 2026-12-18 run | **53 of 53 at 285 assertions** in 54:06 at 2.97 GB; **4,308 of 21,245 (20.3%)**, 319 of 1,086 files |
| akaunting's `tests/Feature/Banking` | not measured | **68 of 76 at 205 assertions** in 1:09:19 at 3.33 GB (php 76 of 76 at 235 assertions in 2:11); **4,287 of 21,245 (20.2%)**, 358 of 1,086 files; 7 errors (six payment-method validation, one GD) and 1 failure (the account-card reconcile link) |

The candidate `travel-agency-crm` stands from its sprint-67 measurement: 710 tests pass under php in 1:51, every file parses and every class loads, and its suite starts under phpx. The consumer list stays capped at five: a sixth means dropping one, and a replacement qualifies by the same table below.

Upstream has not moved past `ef2da152`. The fork's fixture tree passes 343 of 343 on all three runtimes, the upstream `tests/` matrix 322 of 322, and `go test ./...` and `go test -tags phpx ./...` pass; the loop answers 562.9 ms (min 551.6). A suite row divides by two denominators: the statements in the files the run loaded, and every executable statement in `app/`, which `allstmts.sh` counts by requiring every file under `--cover`. The union profile runs the app's whole `tests` tree in one `--cover` process, so a statement two directories both ran is counted once.

## What this report answers

| Question | Short answer | Section |
|----------|--------------|---------|
| Can I put my Laravel or Filament app on phpx today? | the five apps parse, load, boot and answer php's status. All five suites run, with named walls | [Verdicts at a glance](#verdicts-at-a-glance) |
| What does each app's result mean? | one table per app: the five tests, its own suite, its coverage, its blockers, its verdict | [Per-project verdicts](#per-project-verdicts) |
| What does a pass mean? | what each row proves, and what it does not | [What a pass means](#what-a-pass-means) |
| What does the measurement mean for my integration? | a row per integration shape, with what to run and what to file | [What the measurement means for someone who wants to integrate](#what-the-measurement-means-for-someone-who-wants-to-integrate) |
| What is still open? | the wall each item names, and whether the fork's scope covers it | [Open](#open) |

## Verdict

phpx is **not yet a drop-in runtime for a Laravel or Filament application**, but the consumer request path, the app test runners, the admin panels and the spreadsheet export are closer than the phrase suggests.

- **Parse and class load pass on all five.** 36,441 of 36,441 files parse and 1,692 of 1,692 classes php loads load; the counts stand from the 2026-12-16/18 re-runs at the same app commits. phpx loads 9 more than php 8.4, which php refuses at class composition.
- **Boot passes on all five, and the request matches on all five.** All five reach stage 9. erpsaas and akaunting answer php's 302, dewakoding-project-management php's 200, urlhub and simple-cms php's 500 on the same wall php reaches.
- **All five suites start and report a result, and three pass every test.** dewakoding-project-management's Pest 3.8 tree passes 13 of 13 at php's 14 assertions; simple-cms's Pest 5.3 tree passes 254 of 254 at 623 assertions in 11:29 plain and 12:21 under `--cover`; erpsaas's Pest 3.8 tree passes 49 of 49 at php's 365 assertions in 4:22 plain and 4:45 under `--cover`; urlhub's PHPUnit 13.4 tree passes 355 of 357 at 985 assertions; akaunting's PHPUnit 10.5 tree passes `ReportsTest` 9 of 9, `ItemsTest` 10 of 10, `Document` 24 of 24, `Settings` 20 of 20, `Wizard` 7 of 8, `Auth` 15 of 15, `Purchases` 27 of 28, `Sales` 33 of 34, `Common` 53 of 53, `Commands` 10 of 10, `Email` 2 of 2, `Performance` 7 of 8, and `Banking` 68 of 76 at 205 assertions with six payment-method validation errors, one GD logo crop and one missing account-card reconcile link.
- **The union statement coverage rose where the walls came down.** simple-cms's whole tree runs 352 of its 390 `app/` statements (90.3%) across 62 of 71 files; urlhub's union is the widest at 526 of 538 (97.8%) across 50 of 52 files; erpsaas runs 1,506 of 7,213 (20.9%) across 139 of 400; dewakoding-project-management's 13 tests run 90 of 1,779 (5.1%) across 20 of 95. akaunting's `Common` runs 4,308 of 21,245 (20.3%) across 319 of 1,086 files, `Auth` 2,154 (10.1%) across 216, `Purchases` 4,481 (21.1%) across 310, `Sales` 5,039 (23.7%) across 361, `Commands` 1,394 (6.6%) across 137, `Email` 789 (3.7%) across 100, `Performance` 2,843 (13.4%) across 235, and `Banking` 4,287 (20.2%) across 358.
- **A compound assignment reads and writes a magic property through `__get` and `__set`.** `$m->slug .= '-next'` and `$m->count += 2` read the current value through `__get` and store the result through `__set`, as php resolves an overloaded property; a declared property keeps its own slot. `HasUniqueSlug::save()` retries a slug collision with `$this->slug .= '-' . Str::lower(Str::random(5))`, so reading the raw slot inserted the bare suffix; simple-cms's two slug-collision tests pass now.
- **A DateTimeZone subclass sets the zone of a DateTime it constructs.** A script class extending `DateTimeZone`, as Carbon's `CarbonTimeZone` does, was passed as a script object and ignored by `new DateTimeImmutable()`, `new DateTime()` and `createFromFormat()`, so the date kept UTC and shifted the wall clock. With the host zone read, `Carbon::now($tz)` under `setTestNow()` keeps the instant; erpsaas's month-length recurrence passes in the full `--cover` profile and in the plain suite.
- **A nested alternative-syntax `if` keeps its enclosing `else`.** Blade compiles `@if` branches with `if (...): ... endif;`; an inner `@if` in the outer then branch consumed the outer `else` as its own, so the template rendered neither branch. Blade's table actions view rendered empty and akaunting's pending-users page carried no invite-link action; the parser now ends the inner `if` at its `endif` and `Auth` passes 15 of 15.
- **akaunting's dashboards and `Common` pass at php's totals.** The `Common` directory passes 53 of 53 at php's 285 assertions in 54:06 at 2.97 GB; the two intl dashboards pass, and the directory no longer fails its own file order.
- **A closure is equal only to itself, so Livewire's listener bookkeeping holds.** php compares two `Closure` objects by identity; the fork compared them through their string form, where both are `""`. With identity, akaunting's `TabPinTest` passes 1 test and 7 assertions.
- **The heap a suite keeps fits the box.** One akaunting case holds 280 MB live after `runtime.GC()` and each extra case adds about 30 MB; `Common` peaks at 2.97 GB and `Banking` at 3.33 GB on this 15 GB box.
- **Pest 5.1 starts under phpx.** `symfony/process` waits on subprocess pipes through `stream_select()`; Pest 5.1 calls it before its first test, so the whole tree stopped at the undefined function. The fork binds the wait now, and the candidate's `tests/Unit` passes 8 of 8 at 26 assertions.
- **A DNF type parses in a property declaration.** php 8.2's `(A&B)|null` in a property, parameter or return type reached the class body through symfony/config's `NodeBuilder` and the member was refused. It parses now, and the candidate's 9,494 files all parse.

## The five apps

Five open-source apps, cloned at the commit shown and installed with composer. The list is capped at five by the workflow that owns it. A sixth means dropping one. They are chosen for stack coverage, not popularity: the newest Filament shape, Filament 4 on Laravel 12, Filament 3 on Laravel 12, a small plain Laravel app, and a large modular Laravel app.

| App | Stack | Commit | Framework | Why it is here |
|-----|-------|--------|-----------|----------------|
| [`ozdemirburak/simple-cms`](https://github.com/ozdemirburak/simple-cms) | Laravel 13, Filament 5, Livewire | `041188a` | `laravel/framework` v13.38 | the Filament 5 app whose Pest suite runs under php 8.4: a CMS, 71 classes |
| [`andrewdwallo/erpsaas`](https://github.com/andrewdwallo/erpsaas) | Laravel 12, Filament 3 | `565501e` | v12.25 | accounting platform on Filament panels, 399 classes |
| [`SeptiawanAjiP/dewakoding-project-management`](https://github.com/SeptiawanAjiP/dewakoding-project-management) | Laravel 12, Filament 4, Livewire | `a2522f5` | v12.35 | a Filament 4 panel app whose 13-test Pest suite passes at php's totals, 95 classes |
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

## Verdicts at a glance

One row per app: the five consumer tests in short, the app's own suite, its union coverage, and the verdict. A pass is the row's measure holding for that app; the section under the app names what it does not mean.

| App | Parse | Class load | Boot | First request | Own suite under phpx | Union coverage | Verdict |
|---|---|---|---|---|---|---|---|
| `simple-cms` | 8,249 of 8,249 | 71 of 71 | stage 9, 45 routes | php's 500 | 254 of 254 (Pest 5.3), 623 assertions in 11:29 plain, 12:21 under `--cover` | **352 of 390 (90.3%)**, 62 of 71 files | the suite passes every test at php's totals and the Filament admin panel renders; none |
| `erpsaas` | 8,246 of 8,246 | 399 of 399 | stage 9, 102 routes | php's 302 | 49 of 49 (Pest 3.8), 365 assertions in 4:22 plain, 4:45 under `--cover` | **1,506 of 7,213 (20.9%)**, 139 of 400 files | answers php's request and passes every test at php's totals plain and under `--cover`; none |
| `dewakoding-project-management` | 7,176 of 7,176 | 95 of 95 | stage 9, 51 routes | php's 200 | 13 of 13 (Pest 3.8), 14 assertions, 23.66 s | **90 of 1,779 (5.1%)**, 20 of 95 files | the suite passes at php's totals; its coverage is small because the suite is |
| `urlhub` | 6,182 of 6,182 | 51 of 51 | stage 9, 58 routes | php's 500, same wall | 355 of 357 (PHPUnit 13.4), 985 assertions in 12:59 | **526 of 538 (97.8%)**, 50 of 52 files | the app whose suite passes tests; the two left are a GD-rendered page and the key generator php fails too |
| `akaunting` | 6,588 of 6,588 | 1,085 of 1,085 | stage 9, 613 routes | php's 302 | `ReportsTest` 9 of 9, `ItemsTest` 10 of 10, `Document` 24 of 24, `Settings` 20 of 20, `Wizard` 7 of 8, `Auth` 15 of 15, `Purchases` 27 of 28, `Sales` 33 of 34, `Common` 53 of 53, `Commands` 10 of 10, `Email` 2 of 2, `Performance` 7 of 8, `Banking` 68 of 76 at 205 assertions (six payment-method validation errors, one GD, one reconcile link) | **Common 4,308 (20.3%)**, **Auth 2,154 (10.1%)**, **Purchases 4,481 (21.1%)**, **Sales 5,039 (23.7%)**, **Commands 1,394 (6.6%)**, **Email 789 (3.7%)**, **Performance 2,843 (13.4%)**, **Banking** 4,287 (20.2%) | list, create, update, delete, the XLSX and PDF exports, the purchases and sales pages, the mail throttle, the pending-users invite and the eager-loading paths run end to end; the GD logo crop stays out of scope; Banking passes 68 of 76, with six payment-method validation errors, one GD logo crop and one missing account-card reconcile link |

## Per-project verdicts

One table per app: the five tests, the app's own suite, the statements its suite executed, the blocker each row met, and the verdict.

### `simple-cms` — Laravel 13, Filament 5

| Measure | Result | What the pass means | Blocker |
|---|---|---|---|
| 1 Parse | `app/` 71 of 71, `tests/` 16 of 16, all 1,743 framework and 8,249 files | no file meets syntax the parser refuses | none |
| 2 Class load | 71 of 71 | the object model composes the app's classes | none |
| 3 Boot | stage 9: 45 routes, console kernel, providers booted | the bootstrap reaches a response | none |
| 4 First request | HTTP 500, php's status | phpx answers the status php answers, on the same missing table | no: the checkout is not installed |
| 5 Measure at boot | 42 of 212 loaded `app/` statements, 42 of 390 (10.8%); 4,102 of 17,349 framework; 8,060 of 41,327 vendor | the request runs the app's route code | reported, not gated |
| Own suite | 254 tests, 623 assertions: 254 pass in 11:29 plain, 12:21 under `--cover` | the model, frontend, security and Filament admin paths run; the slug retry executes | none |
| Suite coverage | **352 of 390 `app/` statements (90.3%)**, 62 of 71 files; 8,665 of 26,615 framework (32.6%); 35,408 of 104,506 vendor (33.9%) | the suite executes the model, slug, frontend, security and admin-panel code; 38 statements are left | reported |
| **Verdict** | **the Filament 5 row whose suite passes every test** | a Filament 5 admin app is measurable and works under phpx | none |

### `erpsaas` — Laravel 12, Filament 3

| Measure | Result | What the pass means | Blocker |
|---|---|---|---|
| 1 Parse | `app/` 400 of 400, `tests/` 12 of 12, 8,246 files | no file fails to parse | none |
| 2 Class load | 399 of 399 | every class php loads loads | none |
| 3 Boot | stage 9: 102 routes | the bootstrap reaches a response | none |
| 4 First request | HTTP 302, php's status | the cookie-encryption path works | none |
| 5 Measure at boot | 145 of 2,949 loaded `app/` statements, 145 of 7,213 (2.0%); 2,863 of 14,128 framework | the redirect runs the app's middleware and providers | reported, not gated |
| Own suite | 49 tests: 49 pass at php's 365 assertions in 4:22 plain, 4:45 under `--cover` | intl, the Blade component, the Eloquent boot, the closure rule, the reference cell collapse and the timezone conversion are settled | none |
| Suite coverage | **1,506 of 7,213 (20.9%)**, 139 of 400 files; 7,647 of 23,217 framework (32.9%); 25,891 of 80,093 vendor (32.3%) | the suite executes the localization, accounting, transaction and report code | reported |
| **Verdict** | **answers php's redirect, and its Pest suite passes every test at php's totals plain and under `--cover`** | a Filament 3 accounting platform boots, redirects and passes all 49 tests | none |

### `dewakoding-project-management` — Laravel 12, Filament 4, Pest 3.8

| Measure | Result | What the pass means | Blocker |
|---|---|---|---|
| 1 Parse | `app/` 95 of 95, `tests/` 7 of 7, 7,176 files | no file fails to parse | none |
| 2 Class load | 95 of 95 | every class php loads loads | none |
| 3 Boot | stage 9: Laravel 12.35.0 | the bootstrap reaches a response | none |
| 4 First request | HTTP 200, php's status | the panel's landing page renders | none |
| 5 Measure at boot | 21 of 1,213 loaded `app/` statements, 21 of 1,779 (1.2%); 2,876 of 13,722 framework | the request answers before more app code runs | reported, not gated |
| Own suite | 13 tests, 14 assertions: 13 pass in 23.66 s under `--cover`, 20.07 s plain | php answers the same in 0.61 s; every test passes at php's totals | none |
| Suite coverage | **90 of 1,779 (5.1%)**, 20 of 95 files; 90 of 1,361 loaded (6.6%); 6,437 of 22,412 framework (28.7%); 18,581 of 72,024 vendor (25.8%) | the suite exercises the panel's policies, board membership and access rules | reported; the CRUD pages are unmeasured |
| **Verdict** | **the app whose suite passes every test at php's totals** | a Filament 4 panel's access rules run end to end under phpx | none on these 13 tests |

### `urlhub` — Laravel 13, Fortify

| Measure | Result | What the pass means | Blocker |
|---|---|---|---|
| 1 Parse | `app/` 52 of 52, `tests/` 53 of 53, 6,182 files | no file fails to parse | none |
| 2 Class load | 51 of 51 | every class php loads loads | none |
| 3 Boot | stage 9: 58 routes | the bootstrap reaches a response | none |
| 4 First request | HTTP 500, php's status | both runtimes stop on the same dev-only facade | no: the production install's dev-dependency gap |
| 5 Measure at boot | 32 of 81 loaded `app/` statements, 32 of 538 (5.9%); 3,518 of 17,438 framework | the exception is rendered from the same wall on both sides | reported, not gated |
| Own suite | 357 tests, 985 assertions: 355 pass, 2 fail, 1 warning in 12:59 at 4.79 GB | the Feature and Unit trees run; intl and the Livewire walls are gone | the two left are `DetailPageTest::showDetail`, a GD-rendered image, and `disallowedKeywordSpaceUsed()`, where the estimate is 4 and the test expects 8 under php too |
| Suite coverage | **526 of 538 (97.8%)**, 50 of 52 files; 9,501 of 27,618 framework (34.4%); 28,479 of 102,115 vendor (27.9%) | the suite executes the app's route, Livewire and service code | reported; `Controller.php` and `AuthServiceProvider.php` carry no executed statement |
| **Verdict** | **the app whose suite passes tests, and the widest coverage** | a plain Laravel 13 app runs 355 of its 357 tests under phpx at 97.8% of its statements | GD stays out of scope; the key generator is php's own failure |

### `akaunting` — Laravel 10, modules

| Measure | Result | What the pass means | Blocker |
|---|---|---|---|
| 1 Parse | `app/` 1,086 of 1,086, `tests/` 52 of 52, 6,588 files | no file fails to parse | none |
| 2 Class load | 1,085 of 1,085 (php loads 1,076 and refuses 9) | the object model composes a modular app at scale | none |
| 3 Boot | stage 9: 613 routes | the bootstrap reaches a response | none |
| 4 First request | HTTP 302, php's status | the redirect is php's | none |
| 5 Measure at boot | 235 of 3,165 loaded `app/` statements, 235 of 21,245 (1.1%); 2,960 of 13,275 framework | the redirect runs the app's middleware | reported, not gated |
| Own suite | `ReportsTest` 9 of 9, `ItemsTest` 10 of 10, `Document` 24 of 24 at php's 74 assertions, `Settings` 20 of 20 at php's 53, `Wizard` 7 of 8, `Auth` 15 of 15 at 42 assertions (16:24), `Purchases` 27 of 28 at 83 assertions, `Sales` 33 of 34 at 103, `Common` 53 of 53 at 285 assertions (54:06), `Commands` 10 of 10, `Email` 2 of 2, `Performance` 7 of 8, `Banking` 68 of 76 at 205 assertions (1:09:19 at 3.33 GB), where php passes 76 of 76 at 235 assertions in 2:11 | the XLSX export, the report download, the PDF render, the purchases, sales, auth, banking, mail and eager-loading paths run end to end | the GD logo crop stays; the Banking transaction and transfer forms reject a valid payment method in six cases, one transaction show page crops a logo through GD, and the account card omits its reconcile link |
| intl dashboards | `CompaniesTest::testItShouldSeeCompanyInDashboard` and `DashboardsTest::testItShouldSeeDashboard` pass 2 of 2 at php's 5 assertions in 2:04 at 1.37 GB | the 2026-12-15 intl errors are gone since intl is bound | none |
| `Auth` | 15 tests, 42 assertions: 15 pass in 16:24 at 1.78 GB; php passes 15 of 15 in 24.8 s | the pending-users page renders the resend-invitation action and its invite URL | none |
| `Common` | 53 tests, 285 assertions: 53 pass in 54:06 at 2.97 GB; php passes 53 of 53 in 1:31 | the dashboard, company, item and source paths pass php's totals; the directory no longer fails its own file order | none |
| `Purchases` and `Sales` | `Purchases` 27 of 28 at 83 assertions in 27:46 at 2.13 GB; `Sales` 33 of 34 at 103 in 42:18 at 2.34 GB; php passes 28 of 28 at 85 and 34 of 34 at 105 | the five and eight intl errors the 2026-12-17 runs met are gone; every list, form and export case in both directories passes | the one error in each is the GD logo crop on the bill and invoice show pages, out of scope |
| `Commands` | 10 tests, 14 assertions: 10 pass in 17:05 at 1.58 GB; php passes 10 of 10 in 0:20 | the recurring-invoice, bill-reminder and invoice-reminder commands execute; the eight cases that stopped on `DateTime::setDate()` with a numeric string run now, and the date-mode recurrence creates php's 8 transaction rows since a falling `case` reaches `default` | none |
| `Email` | 2 tests, 6 assertions: 2 pass in 1:33 at 1.30 GB; php passes 2 of 2 in 3.1 s at 10 deprecations | the mail-throttle middleware counts a blocked address's messages and releases it after the window | none |
| `Performance` | 8 tests, 75 assertions: 7 pass, 1 error in 6:08 at 1.67 GB; php passes 8 of 8 at 78 assertions in 12.8 s | the vendor list, the document history and the dashboard eager-load their relations and the N+1 counter sees php's query shape | the one error crops the invoice-show logo through GD |
| Suite coverage | **`Common` 4,308 of 21,245 (20.3%)** across 319 files; `Auth` 2,154 (10.1%) across 216; `Purchases` 4,481 (21.1%) across 310; `Sales` 5,039 (23.7%) across 361; `Settings` 2,376 (11.2%); `Document` 1,328 (6.3%); `Wizard` 1,198 (5.6%); `Commands` 1,394 (6.6%) across 137; `Email` 789 (3.7%) across 100; `Performance` 2,843 (13.4%) across 235; `Banking` 4,287 (20.2%) across 358 | the passing directories execute list, create, update, delete, the export, the PDF, the purchase, sale, auth and common flows, the commands, the mail throttle and the eager-loading paths | reported |
| **Verdict** | **the report, purchases and sales paths pass php's totals bar GD** | a large modular Laravel 10 app runs its report, document, settings, purchase, sale, auth, common and banking paths | GD, the Banking payment-method validation and the account-card reconcile link remain; every other wall named is closed |

### akaunting's feature directories, measured one at a time

A directory is one `--cover` process, so its union counts a statement its cases both ran once. The php column is the same command under `php 8.4.28`. The whole-app share divides by the app's 21,245 executable statements.

| Directory | php | phpx | `app/` statements | Files hit / all | Verdict |
|---|---|---|---|---|---|
| `tests/Feature/Common` | 53 tests, 285 assertions, OK in 1:31 | 53 of 53 at 285 assertions in 54:06 at 2.97 GB | 4,308 (20.3%) | 319 / 1,086 | passes at php's totals |
| `tests/Feature/Document` | 24 tests, 74 assertions, OK in 45 s | 24 of 24 in 21:31 at 2.49 GB | 1,328 (6.3%) | 129 / 1,086 | passes at php's totals |
| `tests/Feature/Settings` | 20 tests, 53 assertions, OK in 38 s | 20 of 20 in 16:17 at 1.88 GB | 2,376 (11.2%) | 227 / 1,086 | passes at php's totals |
| `tests/Feature/Purchases` | 28 tests, 85 assertions, OK in 48 s | 27 of 28, 83 assertions, 1 GD error in 27:46 at 2.13 GB | 4,481 (21.1%) | 310 / 1,086 | passes php's totals bar the GD logo crop on the bill show page |
| `tests/Feature/Sales` | 34 tests, 105 assertions, OK in 58 s | 33 of 34, 103 assertions, 1 GD error in 42:18 at 2.34 GB | 5,039 (23.7%) | 361 / 1,086 | passes php's totals bar the GD logo crop on the invoice show page |
| `tests/Feature/Wizard` | 8 tests, 23 assertions, OK in 13.8 s | 7 of 8, 16 assertions, 1 error in 5:57 | 1,198 (5.6%) | 131 / 1,086 | the error crops the company logo through GD |
| `tests/Feature/Auth` | 15 tests, 42 assertions, OK in 24.8 s | 15 of 15, 42 assertions in 16:24 at 1.78 GB | 2,154 (10.1%) | 216 / 1,086 | passes at php's totals |
| `tests/Feature/Banking` | 76 tests, 235 assertions, OK in 2:11 at 10 deprecations | 68 of 76, 205 assertions, 7 errors and 1 failure in 1:09:19 at 3.33 GB | 4,287 (20.2%) | 358 / 1,086 | 68 pass; six payment-method validation errors, one GD logo crop on the transaction show page, and one account-card reconcile link missing |
| `tests/Feature/Commands` | 10 tests, 14 assertions, OK in 0:20 | 10 of 10, 14 assertions in 17:05 at 1.58 GB | 1,394 (6.6%) | 137 / 1,086 | the eight cases that stopped at `setDate()` run, and the date-mode recurrence creates php's 8 rows since a falling case reaches `default` |
| `tests/Feature/Email` | 2 tests, 6 assertions, OK in 3.1 s | 2 of 2, 6 assertions in 1:33 at 1.30 GB | 789 (3.7%) | 100 / 1,086 | passes at php's totals; php reports 10 deprecations the fork does not |
| `tests/Feature/Performance` | 8 tests, 78 assertions, OK in 12.8 s | 7 of 8, 75 assertions in 6:08 at 1.67 GB | 2,843 (13.4%) | 235 / 1,086 | one GD error rendering the invoice-show logo, out of scope; the other seven N+1 query cases pass |

## What a pass means

| Row says | It means | It does not mean |
|---|---|---|
| a `.phpt` fixture passes on `php`, `runtime`, `flatstack` | the three columns print what php 8.4 printed for that program | the feature is complete; a fixture pins the cases someone thought of |
| a file `parses` | the parser built an AST for it | it runs: a file that parses can still call an undefined function |
| a class `loads` | autoload found the file and every parent, interface and trait resolved with php's rules | its methods work |
| an app `boots` to stage 9 | the bootstrap reached a response | the body or the code path is right |
| an app answers php's status | the HTTP status is the same | the body, the exception or the code path is the same |
| an app's own test passes | the test's assertions held on the code path it exercised | the app works, or the suite covers it |
| a suite prints php's totals | every test executed and reported, and the numbers match php's | the passing tests are correct tests |
| app statements run / loaded | statements of `app/` files that executed, out of the statements of the files the run loaded | a coverage of the app: the denominator shrinks with the first wall |
| app statements run / all | statements of `app/` files that executed, out of every executable statement in `app/` | that the executed code was right; it is breadth, and a floor |
| the union share | every statement the whole `tests` tree ran in one process, each counted once, out of every statement in `app/` | that the code that ran was right; it is one suite's shape |
| app files run | `app/` files with at least one executed statement, out of every `app/` file on disk | that a reached file does anything useful |

Quote the union, the file count and the suite result together, with the app, commit and runner. A loaded-file percentage alone reads high under a wall.

## What the measurement means for someone who wants to integrate

Today phpx is a supported runtime for libraries and plain PHP logic, and a close one for a Laravel or Filament application: the language, the object model, the boot and the request path hold across five apps, and a suite passes wherever its code avoids GD and the sockets extension. intl is bound since sprint 61; GD and sockets are out of scope.

| If you are... | The state today | What to do |
|---|---|---|
| shipping a library (PSR, Guzzle, Monolog, Symfony components) | supported: nine libraries run their own tests with php's results | run the library's phpunit suite under phpx; a difference in totals is a bug, file it with a fixture |
| embedding PHP business logic in a Go service | supported for plain PHP and the OOP baseline | write against the fixtures' feature list; avoid `eval`, references and scalar type coercion |
| running a Laravel or Filament application | close: every file parses, every class loads, every app boots, all five answer php's status, and all five suites start. dewakoding-project-management passes 13 of 13 at php's totals; simple-cms passes 254 of 254 at 623 assertions and covers 352 of 390 statements (90.3%); erpsaas passes 49 of 49 at 365 assertions plain and under `--cover` and covers 1,506 of 7,213 (20.9%); urlhub passes 355 of 357 and covers 526 of 538 (97.8%); akaunting's report, document, settings, auth, common, purchases, sales, mail-throttle and eager-loading paths pass at php's totals bar GD | run the app's `GET /`, then a feature directory, and `cover.sh bin/phpx <app> <feature dir>`; file a fixture for the first wall, not the whole app |
| running your app's own PHPUnit suite | works for PHPUnit 13.4 (urlhub), 10.5 (akaunting) and 9.5 (a retired row), which print php's totals | run the suite with the env `testdata/apps/suite.sh` passes; a total that differs from php names a wall |
| running your app's Pest suite | works: simple-cms's Pest 5.3, erpsaas's Pest 3.8 and dewakoding-project-management's Pest 3.8 suites all run and pass; Pest 5.1 starts now that `stream_select()` is bound | run the suite; a test that stops before its first assertion names an extension or a binding, not Pest |
| using `symfony/process` or another subprocess driver | supported for `proc_open()` pipes: `stream_select()` waits on readiness, and the candidate app's subprocess path starts | a driver that reaches an unbound stream or socket call names the next surface |
| depending on `__destruct` | supported: the destructor runs when the last reference goes and again for what is alive at the end | nothing; `testdata/classes/destruct.phpt` names the cases that hold |
| relying on `set_error_handler` for warnings | supported for an undefined array key, a string offset outside the string and a failed include, with php's message and site | every warning shape: a non-numeric string offset still answers null |
| depending on PDO | supported over sqlite, mysql and pgsql, with the limits `Test 5` names | `testdata/pdo/` settles the modes the apps call |
| passing a numeric string where php declares an int | supported since sprint 63: `DateTime::setDate("2027", 1, 1)` and `str_repeat("x", "3")` answer php's values | a string that is not numeric still raises php's TypeError, without the parameter name |
| declaring php 8.2's DNF types | supported since sprint 63, in a property, a parameter and a return type | the runtime keeps dynamic types; the spelling reaches reflection as php writes it |
| reading or writing a magic property with a compound assignment | supported: `$m->slug .= '-x'` reads through `__get` and writes through `__set` | a declared property keeps its own slot |
| constructing a DateTime with a DateTimeZone subclass | supported: `new DateTimeImmutable($s, $zone)` reads the host zone behind a script subclass such as `CarbonTimeZone` | the zone is the one the subclass instantiated |
| compiling Blade templates with nested `@if` and `@else` | supported: colon-syntax `if` keeps its own `endif` before an enclosing `else` | run the app's views; a template that renders empty is a parser bug to file |
| wanting a percentage to quote | quote the union: urlhub 526 of 538 (97.8%) across 50 of 52 files, simple-cms 352 of 390 (90.3%) across 62 of 71, akaunting's `Common` 4,308 of 21,245 (20.3%) across 319 of 1,086, `Auth` 2,154 (10.1%) across 216, `Purchases` 4,481 (21.1%) across 310, `Sales` 5,039 (23.7%) across 361, `Email` 789 (3.7%) across 100 and `Performance` 2,843 (13.4%) across 235, and `Banking` 4,287 (20.2%) across 358 | do not quote a loaded-file percentage alone |

## Coverage measured

`cover.sh <phpx> <app> <test path>` runs a suite under `--cover` and tallies the statements that ran and the files they ran in. A path that names the app's whole `tests` tree profiles every test in one process: that is the union row. `allstmts.sh <phpx> <app>` requires every `app/` file under `--cover`, so its total is every executable statement on disk. Every row below re-ran at the sprint-69 tree on 2026-12-21 for simple-cms, erpsaas, akaunting's `Auth`, `Common` and `Banking`; the urlhub, dewakoding-project-management and akaunting's `Document`, `Settings`, `Purchases`, `Sales`, `Wizard`, `Commands`, `Email` and `Performance` rows stand from the sprint-65/67 runs at the same commits. simple-cms, erpsaas, `Auth`, `Common` and `Banking` shared the box, so their durations are longer than an isolated run's.

| App | Suite | Tests | Result | `app/` statements | of loaded | of all `app/` | Files hit / all | `laravel/framework` | all vendor |
|---|---|---|---|---|---|---|---|---|---|
| `urlhub` | `tests` (union) | 357 | 355 pass, 2 fail, 985 assertions in 22:07 beside another profiled suite (12:59 plain) | **526 of 538** | **97.8%** | **97.8%** | 50 / 52 | 9,501 of 27,618 (34.4%) | 28,479 of 102,115 (27.9%) |
| `simple-cms` | `tests` (union) | 254 | 254 pass, 623 assertions in 12:21 (11:29 plain beside two profiled suites) | **352 of 390** | **90.3%** | **90.3%** | 62 / 71 | 8,665 of 26,615 (32.6%) | 35,408 of 104,506 (33.9%) |
| `erpsaas` | `tests` (union) | 49 | 49 pass, 365 assertions in 4:45; plain 49 of 49 at 365 assertions in 4:22 | **1,506 of 7,213** | 26.5% | **20.9%** | 139 / 400 | 7,647 of 23,217 (32.9%) | 25,891 of 80,093 (32.3%) |
| `dewakoding-project-management` | `tests` (union) | 13 | 13 pass, 14 assertions in 23.66 s | **90 of 1,779** | 6.6% | **5.1%** | 20 / 95 | 6,437 of 22,412 (28.7%) | 18,581 of 72,024 (25.8%) |
| `akaunting` | `tests/Feature/Common` | 53 | 53 pass, 285 assertions in 54:06 at 2.97 GB | **4,308 of 21,245** | 44.9% | **20.3%** | 319 / 1,086 | 8,080 of 21,767 (37.1%) | 31,189 of 103,288 (30.2%) |
| `akaunting` | `tests/Feature/Auth` | 15 | 15 pass, 42 assertions in 16:24 at 1.78 GB | **2,154 of 21,245** | 31.3% | **10.1%** | 216 / 1,086 | 7,567 of 21,295 (35.5%) | 23,185 of 78,701 (29.5%) |
| `akaunting` | `tests/Feature/Banking` | 76 | 68 pass, 7 errors, 1 failure, 205 assertions in 1:09:19 at 3.33 GB; php 76 pass at 235 assertions in 2:11 | **4,287 of 21,245** | 38.7% | **20.2%** | 358 / 1,086 | 8,418 of 21,862 (38.5%) | 25,864 of 81,669 (31.7%) |
| `akaunting` | `tests/Feature/Purchases` | 28 | 27 pass, 1 GD error, 83 assertions in 27:46 | **4,481 of 21,245** | 42.6% | **21.1%** | 310 / 1,086 | 8,148 of 21,877 (37.2%) | 25,117 of 83,533 (30.1%) |
| `akaunting` | `tests/Feature/Sales` | 34 | 33 pass, 1 GD error, 103 assertions in 42:18 | **5,039 of 21,245** | 45.0% | **23.7%** | 361 / 1,086 | 8,421 of 22,077 (38.1%) | 25,866 of 83,785 (30.9%) |
| `akaunting` | `tests/Feature/Commands` | 10 | 10 pass, 14 assertions in 17:05 | **1,394 of 21,245** | 25.6% | **6.6%** | 137 / 1,086 | 6,081 of 19,729 (30.8%) | 19,270 of 72,151 (26.7%) |
| `akaunting` | `tests/Feature/Email` | 2 | 2 pass, 6 assertions in 1:33 | **789 of 21,245** | 16.7% | **3.7%** | 100 / 1,086 | 5,726 of 18,911 (30.3%) | 18,057 of 70,200 (25.7%) |
| `akaunting` | `tests/Feature/Performance` | 8 | 7 pass, 1 GD error, 75 assertions in 6:08 | **2,843 of 21,245** | 33.7% | **13.4%** | 235 / 1,086 | 7,297 of 19,941 (36.6%) | 23,091 of 77,249 (29.9%) |

The whole-app denominator, from `allstmts.sh`:

| App | `app/` statements | files with statements | files on disk | files with no executable statement |
|---|---|---|---|---|
| `urlhub` | 538 | 50 | 52 | 2 |
| `erpsaas` | 7,213 | 367 | 400 | 33 |
| `dewakoding-project-management` | 1,779 | 87 | 95 | 8 |
| `simple-cms` | 390 | 66 | 71 | 5 |
| `akaunting` | 21,245 | 1,053 | 1,086 | 33 |

## Candidates reviewed

A candidate is measured with the same five tests before it can replace a row, and the app list stays at five. Sprint 67 re-parsed `travel-agency-crm` at this tree (9,494 of 9,494, 433 in `app/`) and kept the five: it is the strongest Filament 5.7 candidate measured so far, and it does not replace a row because the rows it would replace pass every test. Sprint 69 added no candidate and the list stays five.

| Candidate | Stack | Commit | Parse | Class load | Boot | First request | Own suite | Qualifies |
|---|---|---|---|---|---|---|---|---|
| `travel-agency-crm` | Laravel 13, Filament 5.7, Livewire 4, Pest 5.1 | `1d43c3e` | 9,494 of 9,494 after the DNF fix; 433 `app/`, 96 `tests/`, 1,761 framework, 5,112 Filament, 1,687 Symfony | 433 of 433 on both runtimes | stage 9, 200 | 200, php's status; 115 of 1,532 loaded `app/` statements at boot | php: 710 tests, 3,207 assertions, all pass in 1:51; phpx: 28 pass and 630 fail of the 658 tests it reported before the run died with `Premature end of PHP process` in `TenantIsolationTest` | **no**: a candidate only, the list stays five |
| `filamentphp/demo` | Laravel 12, Filament 4 | `7e8f789` | 7,699 of 7,699 | 110 of 110 | stage 9, 49 routes | 302, php's status | the Laravel scaffold: one `GET /login` | no: measures the framework |
| `snipe-it` | Laravel 12 | `21ce8f9` | 12,727 of 12,727 | 923 of 923 | stage 9 | 503, php's status | `tests/Unit/Codebase` 3 of 3; `tests/Feature/Uploads` starts, 1 passes and 2 error | no: a plain Laravel 12 shape the five already carry |
| `cachethq/cachet` | Laravel | `9de56b6` | reviewed without installing | — | — | — | one `SmokeTest` | no: measures the framework |

`travel-agency-crm` is a real application: tenants, bookings, invoices, a staff Filament panel and a customer portal. Its 710 tests pass under php 8.4 once `.env` is copied from `.env.example`, which is the app's own install step. Under phpx the suite starts, and this run's `stream_select()` and DNF fixes are the two surfaces it needed to reach the runner: of the 658 tests it reported, 28 pass and 630 fail, concentrated in the Filament admin panel, the money display and the portal, and the run ends with `Premature end of PHP process` in `TenantIsolationTest`. The five apps stay as they are: the cap is the workflow's, and a candidate replaces a row only when it carries more evidence than the row it would displace.

## Open

| Item | Why it matters | Where |
|---|---|---|
| `akaunting`'s `Wizard` and `Banking` logo crops | the app crops the uploaded logo through Intervention Image, which needs GD; the Banking transaction show page crops its logo the same way | GD, out of scope |
| `akaunting`'s `Banking` payment method validation | six transaction and transfer create/update cases answer `The payment method is invalid.` where php accepts the payment method | the `payment_method` validation rule, open |
| `akaunting`'s `Banking` account-card reconcile link | `AccountListTest::testItShouldOpenEveryPageTheCardLeadsTo` finds no `index-account-reconcile-<id>` key in the card menu where php renders it | the account card view, open |
| `travel-agency-crm`'s suite | 28 of the 658 reported tests pass; the failures sit in the Filament admin panel and the money display, and the run ends with `Premature end of PHP process` in `TenantIsolationTest` | candidate, open |
| php 8.4's lazy objects | `newLazyProxy()`/`newLazyGhost()` answer an eager instance because the fork holds no uninitialised object | `runner/phpx_prelude/reflection.php`, recorded divergence |
| a warning's site on the bytecode engine | the engine carries no statement spans, so a warning reaches a handler with line 0 | `runner/flatstack.go`, open |
| a by-reference binding through an `ArrayAccess` element (`$r = &$object[$k]`) | binding the element to a variable still gives the variable a value | `runner/phpx_refs.go`, open |
| a non-numeric string offset | php throws `TypeError`; phpx answers null or the cast byte with no warning | `helperIndexOK` in `runner/phpx_index.go`, open |
| SimpleXML's remainder | `SimpleXMLIterator`, `simplexml_import_dom()` and the xpath forms the reader does not write | `stdlib/px/phpx/simplexml.go`, open |
| the API's response-body warnings | php writes a warning into a served response body under display_errors; phpx leaves the body alone | `stdlib/px/phpx/errors.go`, open |

## Fixtures, frameworks and libraries

The fork's fixture tree is the language's measure: every fixture's expected output is php's. The matrix runs each fixture on the flatstack column, the interpreter and php.

| Suite | Count | Result |
|---|---|---|
| `phpx test --matrix ./phpx/testdata/...` (the fork's tree) | 343 | 343 pass on flatstack, runtime and php, re-run 2026-12-21 at this tree |
| `phpx test --matrix ./tests/...` (upstream) | 322 | 322 pass |
| `go test ./...` / `go test -tags phpx ./...` | all packages | pass |
| phpunit 11.5 from its source tree, `compare.sh` | 9 files | `same` for each |

Framework shims, each a small phpunit suite over the framework's public surface:

| Framework | Version | Tests | php | phpx | Verdict |
|---|---|---|---|---|---|
| Slim | 4.15.3 | 5 | 5 | 5 | pass |
| Latte | 3.1.7 | 5 | 5 | 5 | pass |
| Laravel | 12.71.0 | 4 | 4 | 4 | pass: container, collections, support |
| Filament | 4.16.1 on Laravel | 2 | 2 | 2 | pass: not a panel booted, see the apps |
| Twig | 3.30.0 | 5 | 5 | 5 | pass |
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

Libraries run their own suites with php's results:

| Library | Tests | php | phpx | Statements | Covered | Gate (80%) | Blocker |
|---|---|---|---|---|---|---|---|
| `psr/log` | 10 | 10 | 10 | 11 | 100.0% | pass | |
| `psr/http-message` | 9 | 9 | 9 | 0 | interfaces | pass | |
| `psr/container` | 8 | 8 | 8 | 1 | 100.0% | pass | |
| `guzzlehttp/psr7` | 15 | 15 | 15 | 1,903 | 84.0% | pass | |
| `guzzlehttp/guzzle` | 16 | 16 | 16 | 3,722 | 87.6% | pass | |
| `doctrine/inflector` | 17 | 17 | 17 | 740 | 99.5% | pass | |
| `symfony/finder` | 12 | 12 | 12 | 606 | 93.4% | pass | |
| `symfony/console` | 17 | 17 | 17 | 4,925 | 64.3% | fail | process, stopwatch, lock, pcntl, a tty; same-named private properties, unenforced scalar types, DOMDocument |
| `monolog/monolog` | 16 | 16 | 16 | 3,317 | 85.0% | pass | |

## Bugs the measurement found and fixed

Each fix lands with a fixture whose expected output was read from php first:

| Bug | Seen in | Fixture |
|---|---|---|
| `count()` on a lone `SimpleXMLElement` answered the element's children, so a feed measured five items where php measures one | simple-cms's RSS feed test, `count($xml->channel->item)` | [`simplexml.phpt`](../testdata/functions/simplexml.phpt) |
| a class body took no member opening with `(`, so php 8.2's DNF type was refused | symfony/config's `NodeBuilder::__construct()`, every file of the candidate's Symfony tree parsed through the same path | [`dnf_property_type.phpt`](../testdata/classes/dnf_property_type.phpt) |
| `stream_select()` was unbound, so a subprocess driver stopped before its first test | `symfony/process`'s `AbstractPipes::hasData()` and `UnixPipes::readAndWrite()`, and Pest 5.1's startup | [`stream_select_test.php`](../testdata/streams/stream_select_test.php), `phpx_select_test.go` |
| a numeric string was refused where php declares an int, so a date command stopped | `simshaun/recurr`'s `DateUtil`, behind akaunting's `RecurringCheckTest` | [`coerce_numeric_string.phpt`](../testdata/functions/coerce_numeric_string.phpt) |
| a matched `case` with an empty body did not reach `default` where the source wrote it, and a `default` before a case caught that case, so `getRecurringVirtualLimit()` answered 1 where php answers 739 and the date-mode recurrence created 2 transaction rows where php creates 8 | akaunting's `RecurringCheckTest`, the `case 'daily': default:` in `App\Traits\Recurring::getRecurringVirtualLimit()` | [`switch_default_fallthrough.phpt`](../testdata/syntax/switch_default_fallthrough.phpt) |
| `ReflectionProperty::getValue()` returned an array aliased to the property or static, so writing to the array changed the object | Livewire's `Utils::getPublicPropertiesDefinedOnSubclass()` dehydrating `mountedActionsData` in place; erpsaas's seven Filament action cases | [`reflection_property_array_copy.phpt`](../testdata/classes/reflection_property_array_copy.phpt) |
| a reference a returned function frame left in an array stayed a shared cell, so a copy of the array wrote through to the original | Laravel's `Arr::set()` walking `mountedActionsData` with `$array = &$array[$key]`; erpsaas's suite went from 42 to 49 of 49 | [`reference_orphan_collapse.phpt`](../testdata/arrays/reference_orphan_collapse.phpt) |

| a compound assignment on a magic property read the raw property slot, so `$m->slug .= '-next'` stored just `-next`; php reads through `__get` and writes through `__set` | simple-cms's two slug-collision inserts (`HasUniqueSlug::save()` retries with `$this->slug .= '-' . ...`) | [`magic_compound_assign.phpt`](../testdata/classes/magic_compound_assign.phpt) |
| a DateTime constructor ignored a DateTimeZone subclass's host zone, so `new DateTimeImmutable($s, $carbonTimeZone)` kept UTC and shifted the wall clock | erpsaas's month-length recurrence under `--cover`; Carbon's `now($tz)` under `setTestNow()` | [`datetime_zone_subclass.phpt`](../testdata/classes/datetime_zone_subclass.phpt) |
| a nested alternative-syntax `if` took the enclosing `else`, so a Blade template with an `@if` inside an `@if` and an `@else` rendered neither branch | akaunting's table actions view, whose pending-users invite-link action rendered empty | [`nested_alt_if.phpt`](../testdata/syntax/nested_alt_if.phpt) |
The two walls the earlier runs recorded stay open and named: a prelude-invoked closure reached its body with the wrong argument on a reused runtime (the prelude calls through `__phpx_call` now, the engine seam is open), and lazy objects are eager. Four stale overlays were captured into [phpx/testdata/patches/](../testdata/patches/): `cmd/phpscript/run/run.go`, `model/array.go`, `modelutil/byref.go` and `parser/parser.go`.
