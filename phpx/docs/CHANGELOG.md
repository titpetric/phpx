# phpx changelog

User requests and the work in flight, newest first. The upstream follows and the
migration steps are in the root [CHANGELOG.md](../../CHANGELOG.md); the measure
each entry cites is in [TESTING.md](TESTING.md), and the areas and sprints are in
[AREAS.md](AREAS.md).

## 2026-12-11 - sprint 44

- **A host value is freed with its object.** `phpxHosts` was a package-level
  `sync.Map` from `*model.Object` to the Go value behind a script object that
  extends a host class, and nothing removed an entry. Every `DateTime`, Carbon
  date and PDO handle a program created kept its object, and the property
  graph the object reached, until the process ended: akaunting's
  `CompaniesTest` left 138,124 entries after one case. `model.Object` carries
  the value in `PhpxHost` now, so it is freed with the object and the lookup
  is a field read. One case holds 280 MB live after `runtime.GC()` where it
  held 472 MB, and the growth per extra case falls from 211 MB to about
  30 MB. The overlay of `model/object.go` carries the field.
- **`preg_match` reports a `(*MARK)` verb.** PCRE's `(*MARK:name)` and
  `(*:name)` record a name a successful match reports under
  `$matches['MARK']`; the backtracking engine has no verb, so every pattern
  that named one answered false. FastRoute builds every variable-route regex
  with a MARK per route and failed 30 tests. `phpxGroupMap` rewrites the verb
  to an empty group and reads the branch that matched back as MARK, and the
  branch reset numbering php exposes is unchanged. FastRoute's 359 tests and
  1,681 assertions now match php's totals, and
  [preg_mark_test.php](../testdata/functions/preg_mark_test.php) settles the
  verb against php.
- **A label may be named `self` or `parent`.** php accepts both as goto
  labels; phpx's label reader excluded them with `default`, `else`, `case`
  and `static`, so theleague/csv's `CallbackStreamFilterTest` did not parse.
  `static:` stays refused, as php refuses it.
  [label_keyword_test.php](../testdata/syntax/label_keyword_test.php) settles
  the two against php. `libraries.txt` points csv at `src`, where the library
  keeps its tests now; the old `tests` path made the suite report nothing.
- **`gettimeofday` answers php's clock array.** ramsey/uuid's
  `SystemTimeProvider` reads the time through it, and phpscript did not bind
  the function, so every uuid1 test errored. The fork area registers it beside
  `date_parse`: `sec`, `usec`, `minuteswest` and `dsttime` with php's sign,
  and the seconds as a float for the `$as_float` form.
  [gettimeofday_test.php](../testdata/functions/gettimeofday_test.php) settles
  both forms against php, and the uuid suite's failures fall from 44 to 4.
- **`ArrayObject` carries php's flag constants.** Twig's `constant()` fixture
  reads `ArrayObject::ARRAY_AS_PROPS` through `ReflectionClass`, and the
  prelude class declared neither flag. It now declares `STD_PROP_LIST` and
  `ARRAY_AS_PROPS`, takes php's constructor arguments and maps property access
  onto the storage under `ARRAY_AS_PROPS`.
  [spl_structures_test.php](../testdata/classes/spl_structures_test.php)
  settles the constants and the mapping against php.
- **`SplFileObject::eof` answers the stream position.** `eof()` reported
  only a line a `fgets` read, so a loop over `fread()` never ended once the
  stream was drained. league/csv's `download()` reads the document 8192 bytes
  at a time and spun on the empty chunk, which is why its suite reported
  nothing. `eof()` reads `feof()` too, and still answers false while a
  `READ_AHEAD` line is buffered, as php does.
  [spl_file_object.phpt](../testdata/classes/spl_file_object.phpt) settles the
  loop and the buffered-line case against php.
- **The integration tables were re-measured at the tip.** The 21 framework
  shims pass 69 of 69 under php and phpx, the nine phpunit files print what
  php prints, the upstream fixture matrix passes 319 fixtures and the fork's
  292 on all three runtimes, and the boot and first request re-ran on all five
  apps with the same stage and status as 2026-12-10. The 15 library suites
  re-ran: pimple, inflector, dotenv, mustache and FastRoute match php;
  email-validator reports 5 errors; ramsey/collection is blocked at PHPStan's
  `TypeInferenceTestCase`; php-parser stops at 133 of 1,042 tests on a heredoc
  opening `<<<` with a `b`/`B` prefix; yaml reports 48 errors and 151
  failures and string 3 errors and 320; sebastian/diff and brick/math do not
  finish in 10 minutes under phpx. The three suites new to the manifest read
  as: uuid runs all 2,299 tests, its failures down from 44 to 4 after
  `gettimeofday`, with 201 errors in PHPUnit's `@runInSeparateProcess` child;
  twig runs 3,005 of php's 3,034, 142 of its 156 errors in `SandboxTest`;
  csv runs php's 1,555 tests under php but stops at
  `AbstractCsvTest::testOutputSize`, where output escapes `ob_start()` and
  the process shuts down mid-test.
- **Dependencies moved.** `go get -u ./...` took `modernc.org/libc` to
  v1.83.1 and `github.com/ncruces/go-strftime` to v1.2.1.
- Verified: `go test -tags phpx ./...` and `go test ./...` pass, the fork's
  matrix passes 292 fixtures, and the FastRoute and akaunting measures above.

## 2026-12-10 - sprint 43

- **The suite measure gains a union profile.** `cover.sh <phpx> <app> tests`
  runs an app's whole `tests` tree in one `--cover` process, so a statement
  both `tests/Feature` and `tests/Unit` run is counted once. urlhub's union
  runs 526 of the app's 538 statements (97.8%) across 50 of 52 files in
  12:32, against 484 (90.0%) from Feature alone and 356 (66.2%) from Unit.
  The per-tree rows stay because they show where a wall is; the union is the
  number to quote. The ladder stays five tests and the app list stays five.
- **The five apps re-ran at `5e4a980d`.** Parse is 35,669 of 35,669, class
  load 2,356 of 2,356, and all five boot to stage 9; four answer php's
  status. project-management prints php's totals, erpsaas executes 48 tests
  and all stop at intl in 7:03, and relaticle's Pest still stops on
  `socket_create_listen`. The whole-app denominators are unchanged: 538,
  7,213, 1,082, 10,233 and 21,245 statements.
- **akaunting's heap has a measured shape.** One `CompaniesTest` case peaks
  at 1.51 GB RSS, holds 483 MB live after `runtime.GC()`, and leaves the
  destructor tracking 2 instances and 2 witnesses. Eight cases peak at
  4.68 GB, hold 1.96 GB live, and leave 35 and 35: 211 MB more live heap per
  case, far too much for the bookkeeping. Clearing `$user`, `$company` and
  `$faker` in `tearDown` does not release it (three cases at 889 MB against
  905 MB predicted), so the graph is the test framework's per-case state,
  not the app's fixtures. php runs the same eight in 17 s at 79 MB.
- **`CompaniesTest` ends 6 of 8 at this tip.** The create case passes alone
  (27 s, 6 assertions) and after the dashboard error (85 s), but the full
  file fails it on a duplicate `role_permissions` insert. `SourcesTest`
  prints php's totals in 1:15 at 1.39 GB. The export pair still stops on
  fileinfo. The wider `Common` still does not finish in one process: a
  bounded run reached 9 of its 53 cases at 5.2 GB, and the 500 MB a case
  takes at peak puts the whole directory past this box's 15 GB.
- **The destructor stats print the witness count.** `PHPX_DTOR_STATS=1` now
  reports `witness=` beside `order=` and `live=`, which is how this sprint
  showed the bookkeeping is not the heap's retainer.
- **The report was rebuilt around the union and the heap.** [TESTING.md](TESTING.md)
  carries one table per app with the blocker and the fork's scope, the
  four coverage numbers and what each hides, and the integrator table names
  the union as the percentage to quote. The root [README.md](../../README.md)
  carries the same suite and union counts.

## 2026-12-10 - sprint 42

Standing request: pick up maintenance and implementation work for the fork.
Keep a list of project integrations and the internal and external surface the
tree tests, refreshed from the repository and never stale. Answer "Is my
application compatible?" in the root README with a table of frameworks and
example apps whose sources are linked. Log requests and work in this file.
Keep every area and one sprint row with previous and next. Work on `main`,
commit and push, group commits by area, update dependencies with
`go get -u ./...`, and benchmark the interpreter and the bytecode engine.

- **The interpreter's hot paths stop borrowing an environment.** `Eval`
  compiled every expression and borrowed an arena to add two numbers. The
  fork's `evalSimple` answers a literal, a lone variable and the operators
  over them directly. `phpxArithFast` answers `+ - * / %` for two ints or two
  floats before the general path, and `phpval.BoxInt` shares one box for a
  small int. A class that declares no property hook skips the hook lookup, a
  canonical argument binds without the hint parse, a class of scalar defaults
  needs no scope per `new`, and a class name is boxed once per runtime. The
  deadline check reads `Err()` instead of selecting over `Done`. Settled by
  `TestEvalSimpleOperatorShapes`, `TestPhpxArithFast`, `TestBoxInt` and the
  fixture matrix below.
- **A loop measures the short paths.** 300,000 iterations of an int
  accumulation, a typed call, a modulo test and a property increment take
  583.9 ms at this sprint's tip and 766.2 ms at the commit before it, best of
  ten runs on one core, with php at 46.2 ms. Peak RSS falls from 32,556 KiB to
  30,260 KiB. [phpx/bench/loop](../bench/loop) holds the app and the runner.
- **`proc_get_status` answers once the child has ended.** A status poll could
  read `running` true for a child that had exited, and a child that ended
  between polls was not reaped until `proc_close`. `proc_open` starts a reap
  goroutine that records the wait status under a mutex and closes `done`.
  Settled by [proc_status.phpt](../testdata/functions/proc_status.phpt), whose
  expected output is php 8.4's.
- **Four php surfaces the libraries reach.** `array_keys()` takes a value and
  a strict flag and answers the keys whose value matches. The two
  `createFromTimestamp` statics answer a Unix timestamp in UTC, and
  `DateTimeZone` carries its group constants through `ALL_WITH_BC` and
  `PER_COUNTRY`. `fwrite()` and `fputs()` take the optional length and write
  at most that many bytes. Each has a fixture whose expected output is php
  8.4's.
- **The README answers with the suites of php's own libraries.** The new table
  orders symfony/validator, Carbon, CommonMark, Roundcube, doctrine/inflector
  and datatype-validator by the test count php reports: 19,891 tests where php
  runs them, 19,713 under phpx, 16,084 passing, with each run's wall and what
  stops the rest. The Roundcube section records the parse, class load, boot
  and suite measure, and the four surfaces that moved it from a parse-only
  result to a running suite.
  [phpx/testdata/upstream/README.md](../testdata/upstream/README.md) carries
  the smaller libraries and the Roundcube setup.
- **Upstream did not move.** The last follow landed `f24b263c`, and
  `upstream/main` is still that commit, so this run had nothing to absorb.
- Verified: `go test ./...` and `go test -tags phpx ./...` pass, the fork's
  matrix passes 279 fixtures and upstream's 319 on flatstack, the interpreter
  and php, and `phpx/scripts/lint-delta.sh` reports no rule over
  `phpx/splint-baseline.txt`.

## 2026-12-09 - sprint 41

Standing request: pick up maintenance and implementation work for the fork.
Keep a list of project integrations and the internal and external surface the
tree tests, refreshed from the repository and never stale. Answer "Is my
application compatible?" in the root README with a table of frameworks and
example apps whose sources are linked. Log requests and work in this file.
Keep every area and one sprint row with previous and next. Work on `main`,
commit and push, group commits by area, update dependencies with
`go get -u ./...`, and benchmark the interpreter and the bytecode engine.

- **The suite measure divides by the whole app.** `phpx/testdata/apps/allstmts.sh`
  requires every `app/` file under `--cover`, so the profile's `app/` total is
  every executable statement on disk, not only the files a suite loaded. The
  five apps hold 538 (urlhub), 7,213 (erpsaas), 1,082 (project-management),
  10,233 (relaticle) and 21,245 (akaunting) statements. urlhub's Feature tree
  runs 484 of 538 (90.0%) and its Unit tree 356 (66.2%). Akaunting's ten
  `ItemsTest` cases 2,029 of 21,245 (9.6%). Project-management's two tests 48 of
  1,082 (4.4%). Erpsaas's 48 tests 197 of 7,213 (2.7%). The loaded-file
  percentage stays beside the whole-app one in [TESTING.md](TESTING.md).
- **The destructor ordering list releases a destroyed instance.** `order`,
  `live` and a new index now drop the instance's slot in `phpxDestroy`, so the
  graph its properties reached is collectible. A 300,000-object benchmark holds
  4 MB instead of 190 MB. The list was one retainer behind akaunting's
  `CompaniesTest` heap: `Illuminate\Testing\PendingCommand` holds the test case
  and its application, and the app builds one per test. `CompaniesTest`'s eight
  tests ran in 7:00 at 2.2 GB live heap before the fix. Three tests hold 1.0 GB
  after it, from 1.34 GB. A second root keeps about 200 MB per test, not yet
  named.
- **The five-app measure re-ran at `d41e25c1`.** The boot, request and suite
  rows re-ran on all five: urlhub Feature 189 of 191 and Unit 162 of 166,
  akaunting's `ItemsTest` 8 of 10 and `SourcesTest` at php's totals,
  project-management at php's totals, erpsaas 0 of 48 (intl), relaticle blocked
  at Pest Browser. [TESTING.md](TESTING.md) is rebuilt around one table per app:
  the five tests, the suite under php and phpx, the whole-app statement share,
  the blocker and the fork's scope.
- Verified: `go test ./...` and `go test -tags phpx ./...` pass (71 packages),
  the fork's matrix passes 284 fixtures on flatstack, the interpreter and php,
  and the 99 fixtures of `phpx/testdata/classes` pass.

## 2026-12-09 - sprint 40

Standing request: pick up maintenance and implementation work for the fork.
Keep a list of project integrations and the internal and external surface the
tree tests, refreshed from the repository and never stale. Answer "Is my
application compatible?" in the root README with a table of frameworks and
example apps whose sources are linked. Log requests and work in this file.
Keep every area and one sprint row with previous and next. Work on `main`,
commit and push, group commits by area, update dependencies with
`go get -u ./...`, and benchmark the interpreter and the bytecode engine.

- **The shorthand ternary evaluates its left operand once.** php's `a ?: b`
  runs `a` once and answers its value when it is truthy. The parser stored
  the same node in `Cond` and `Then`, so the interpreter ran `a` a second
  time for the value and duplicated every side effect: Carbon's
  `subMonthNoOverflow()` subtracted two months and urlhub's month chart read
  zero where php counted the visit one month ago. `Then` is nil for the
  shorthand now: the interpreter answers the condition's value, the bytecode
  engine already left it on the stack, the formatter prints `a ?: b` back,
  and the array-copy seams read the condition as an answerable value.
  Settled by
  [elvis_operand_once.phpt](../testdata/syntax/elvis_operand_once.phpt),
  whose expected output is php 8.4's. The fixture passes on flatstack, the
  interpreter and php.
- **urlhub's Unit tree moved to 162 of 166**, from 161: the month-chart
  unique-visitor case passes now. The three errors are two intl formatters
  and a visit count, and the one failure is the key generator php fails too.
  The Feature tree holds at 189 of 191 (intl and GD), so the two trees are
  351 of 357.
- **The overlay was read back.** `phpx/testdata/patches/flatstack/engine/vm.go`
  still carried `enterUserFrame` after the frame code moved to the fork's own
  file, and `runner/flatstack_call.go` carried the longer `CoerceArg` comment.
  A follow would have installed both over the tree. The capture now matches.
- `go get -u ./...` took go-runewidth to v0.0.32.
- Verified: `go test -tags phpx ./...` passes, the fork's matrix passes 284
  fixtures on flatstack, the interpreter and php, and
  `cd phpx/testdata/phpunit && phpx test .` prints php's 60 tests and 173
  assertions.

## 2026-12-09 - sprint 39

Standing request: pick up maintenance and implementation work for the fork.
Keep a list of project integrations and the internal and external surface the
tree tests, refreshed from the repository and never stale. Answer "Is my
application compatible?" in the root README with a table of frameworks and
example apps whose sources are linked. Log requests and work in this file.
Keep every area and one sprint row with previous and next. Work on `main`,
commit and push, group commits by area, update dependencies with
`go get -u ./...`, and benchmark the interpreter and the bytecode engine.

- **Two dates of a script subclass compare by the moment they name.** php
  orders two instances of a class that extends a date class by the host value,
  not by their property tables. phpx compared the tables, so Carbon's
  `CarbonPeriod` iterated in creation order and urlhub's three chart components
  read a zero or a null where php counted the visit: 21 of the tree's failures.
  `internal/phpval/phpx_compare.go` resolves either side through a runner hook,
  `PhpxObjectHost`, the way a stream handle already answers its id;
  `runner/phpx_object_host.go` installs it. Settled by
  [date_subclass_compare.phpt](../../testdata/classes/date_subclass_compare.phpt),
  whose expected output is php 8.4's.
- **urlhub's Unit tree moved to 161 of 166.** From 140 of 166, and the 21 chart
  failures cleared with no assertion changed. The three errors left are two
  intl formatters and a visit count, and the two failures are one month-chart
  unique-visitor case and a keyword-space helper. The Feature tree moves to 189
  of 191 (intl and GD; the password-reset-token test passes now), so the two
  trees are 350 of 357.
- **The five-app measure was re-run at the tip.** The boot, first-request and
  statement columns re-ran on all five, and both urlhub suites re-ran under
  `--cover` with project-management's and akaunting's `ItemsTest`, so those
  rows are the 2026-12-09 run at `de4b2601`; erpsaas's coverage row stands at
  the 2026-12-08 run. [TESTING.md](TESTING.md) is rebuilt around one table per app: the five
  tests, the suite under php and phpx, the statements the suite ran, the first
  wall, and whether the fork owns it. The list stays capped at five.
- Verified: `go test -tags phpx ./...` passes, the fork's fixtures pass on the
  interpreter, flatstack and php (283 of 283), and the reference regenerates
  under `atkins test:introspection`.

## 2026-12-09 - sprint 38

Standing request: pick up maintenance and implementation work for the fork.
Keep a list of project integrations and the internal and external surface the
tree tests, refreshed from the repository and never stale. Answer "Is my
application compatible?" in the root README with a table of frameworks and
example apps whose sources are linked. Log requests and work in this file.
Keep every area and one sprint row with previous and next. Work on `main`,
commit and push, group commits by area, update dependencies with
`go get -u ./...`, and benchmark the interpreter and the bytecode engine.

- **Four standard-library functions urlhub's suite reached.** The app's vendor
  calls functions phpx answered differently or not at all, and each fix is
  settled by a fixture whose expected output is php 8.4's:
  - `define()` refuses a name that already holds a value and keeps the first
    value. The fork overrides the core binding. Settled by
    [define_repeat.phpt](../../testdata/constants/define_repeat.phpt).
  - `floatval()` reads a value as a float, and a collection casts to 1 or 0 as
    php's cast does. Settled by
    [floatval.phpt](../../testdata/functions/floatval.phpt).
  - `dir()` answers php's `Directory` with a path, a handle, `read()`,
    `rewind()` and `close()`, reading through the runtime's filesystem.
    Settled by [dir.phpt](../../testdata/functions/dir.phpt).
  - `get_html_translation_table()` answers the escape table, and
    `HTML_SPECIALCHARS` and `HTML_ENTITIES` join the fork's constants.
    Settled by
    [html_translation_table.phpt](../../testdata/functions/html_translation_table.phpt).
- **The DOM surface phpunit and the app's vendor reflect.** A document and every
  node answer `hasChildNodes()`, `DOMDocument::$documentURI` reads NULL until a
  caller names the file and is writable after, and `xinclude()` answers the
  substitution count of a document with no include. Settled by
  [haschildnodes.phpt](../../testdata/dom/haschildnodes.phpt); `settype()` also
  takes `"object"` now, settled by
  [settype.phpt](../../testdata/functions/settype.phpt).
- **urlhub's suite moved.** `tests/Feature` passes 188 of 191 (from 175) and
  `tests/Unit` 140 of 166 (from 139), 328 of 357 in all. The 13 Feature errors
  cleared with no assertion changed; the three failures left are intl, a
  GD-rendered page and the app's own password-reset token, and the Unit errors
  are the chart date math, an expired URL and a string helper.
- Verified: `go test -tags phpx ./...` passes, the fork's fixtures pass on the
  interpreter, flatstack and php, and the reference regenerates under
  `atkins test:introspection`.

## 2026-12-08 - sprint 37

Standing request: pick up maintenance and implementation work for the fork.
Keep a list of project integrations and the internal and external surface the
tree tests, refreshed from the repository and never stale. Answer "Is my
application compatible?" in the root README with a table of frameworks and
example apps whose sources are linked. Log requests and work in this file.
Keep every area and one sprint row with previous and next. Work on `main`,
commit and push, group commits by area, update dependencies with
`go get -u ./...`, and benchmark the interpreter and the bytecode engine.

- **The follow keeps flatstack's coverage.** The fork overlays
  `runner/flatstack.go`, `runner/runner.go` and the engine's `vm.go`, so
  upstream `8ad641d3` landed under the fork's copies and a covered run fell
  back to the interpreter. `CompileCovered` now emits a counter hook per
  statement, the VM increments it, and the runtime records the counts when the
  program ends, shutdown callbacks included. The matrix's flatstack column
  collects again.
- **A weak-mode call binds the value php converts.** `phpxCheckParam` answers
  the value a typed parameter binds: scalars convert, a union keeps a value
  whose own type is a member and otherwise prefers int, float, string and bool,
  and a value php cannot convert raises `TypeError`. The interpreter binds it
  and the bytecode engine asks the host for it before the callee frame exists.
  A variadic's named argument is checked by its value and stays keyed.
  Settled by `phpx/testdata/functions/parameter_coercion.phpt` against php 8.4.
  The upstream fixture that pinned dynamic types is removed.
- **Reflection answers a trait's members and a Stringable name.**
  `ReflectionClass` of a trait lists its properties, `getDefaultProperties`
  answers their defaults static first, a method's parameter defaults resolve
  through the trait, and reflection's member lookups declare the string
  parameter php gives them so a Stringable reaches them as its spelling.
  Settled by `phpx/testdata/classes/reflection_trait_members.phpt` and
  `reflection_stringable_names.phpt`. The three walls came from the app
  suites' first stops at the previous measure.
- **The reference regenerated under `-tags phpx`** after the follow landed
  upstream's generated tree, and `go get -u ./...` took the sqlite, mysql,
  x/crypto and x/ansi dependencies up.
- **The fork's documentation moved to `phpx/docs/`.** [AREAS.md](AREAS.md),
  [TESTING.md](TESTING.md), [MEASUREMENTS.md](MEASUREMENTS.md) and
  [FLATSTACK-WALLS.md](FLATSTACK-WALLS.md) live beside this file, and the live
  references follow them.
- Verified: `go test -tags phpx ./...` and `go test ./...` pass, the fork's
  matrix passes 586 fixtures on flatstack, the interpreter and php, the
  vendored phpunit prints php's 60 tests and 173 assertions, and the 21
  framework shims pass 69 of 69 under both runtimes.

## Next

Sprint 45 re-runs akaunting's whole `Common` tree now that a host value frees
with its object: 53 cases at about 30 MB each fit the box's memory, and the
remaining wall is the time a case takes and the file's test-order failure. The
FastRoute pass moved a core router to php's totals; the next library suites to
read are `brick/math`, whose 24,803 tests do not finish in 10 minutes, and
`symfony/yaml`, whose 48 errors and 151 failures are the next language gap.
Twig's 142 `SandboxTest` errors are one missing method: Twig's signature
builder casts a `ReflectionParameter` to string, and the prelude class has no
`__toString`. The implementation was tried this run and reverted: with it,
PHPUnit's `getSandboxedForCoreTagsTests` provider recurses until the Go stack
overflows after the file's first 63 tests, so the generator and closure state
that the cast unlocks needs its own investigation before the method ships.
urlhub's remaining six tests are intl, GD and the app's own key generator;
erpsaas, relaticle and akaunting's export tests stop on intl, sockets and
fileinfo, each out of scope.
