# Changelog

## 2026-12-22 - upstream 991f5d85

- follow `991f5d85`, 7 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 9 files dropped
  (`170` overlay files copied back, including the fork-added tests in upstream
  directories)
- upstream added `stat()`/`lstat()` with a reflect-based field reader and a
  fixture worker that reuses one runtime across folders through
  `Runtime.RebindRoot`. The fork's `stdlib/ps/stat.go` overlay was rebased onto
  it (keeping `fileperms()`, `fileinode()`, `is_link()` and the empty-path
  `is_writable()` guard), as were `internal/flags/flags.go` (+ test),
  `runner/runtime_registry.go` (+ test), `tests/fixture.go`,
  `tests/fixture_load.go`, `toolchain/testcmd/run.go` and
  `docs/allocation-performance.md`.
- upstream made `--skip-php` the default for `--matrix`. The fork's atkins
  matrix jobs pass `--skip-php=false` to keep the php column.
- the reused runtime reset now clears the fork's `set_error_handler()` stack
  and restores `E_ALL` (`stdlib/px/phpx/errors.go`), so a handler left by one
  fixture no longer leaks into the next folder.
- the drop took `tests/flatstack/coverage_parity_test.go`, a fork test that was
  missing from the overlay. It is captured back into
  `phpx/testdata/patches/tests/flatstack/coverage_parity_test.go`. The follow
  also dropped the phpunit result-cache ignore in `.gitignore`, which is
  restored and kept through `phpx/testdata/patches/.gitignore`.
- dependencies re-upgraded with `go get -u ./...` and `go mod tidy` after the
  follow landed upstream's older module set.

## 2026-12-18 - upstream ef2da152

- follow `ef2da152`, 186 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 21 files dropped
- the compiler moved constructors and `try`/`finally` into
  `flatstack/engine/construct.go`, so the fork's three engine overlays were
  rebased onto it: the quiet index and property reads, the ordered
  `compact()`, the array split on a write, and the typed-argument frame
  binding all land in the new shape. `construct.go` joins the overlays, and
  `phpEmptyContainer` keeps the fork's rule that false vivifies like null.
- upstream moved the tagged tests to `tests/integration/` and dropped the
  vale scripts; `atkins.phpx.yml` lint now runs `go vet`, `ruleslint` and the
  markdown gate.
- a shared array counts its storage once in `memory_get_usage()`, so
  `$b = $a` does not double the walk; `model.Array.StorageID` names the
  storage both handles read.
- a Go binding's error names php's `Error`, and the upstream fixture that
  expected `Exception` is an overlay.

## 2026-12-13 - upstream 1593fce9

- follow `1593fce9`, 172 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 8 files dropped

## 2026-12-14 - sprint 49

- **followed `1593fce9`, rebased four overlays and restored five the last sprint
  never captured.** The request pool's `Context.start`/`release` and the memory
  walk's request-footprint fold are upstream's now, and the fork's `SAPI` field
  and its reused visited set sit on top. The resource-identity hook, the
  static-property reference and the lazy host ancestor had been committed to
  the tree but not to `phpx/testdata/patches`, so the overlay install reverted
  them. All five files are captured again and their fixtures pass.
- **php's incremental zlib API is bound.** `deflate_init`, `deflate_add`,
  `inflate_init` and `inflate_add` over Go's compress packages, with the
  `ZLIB_*` constants and the `DeflateContext` and `InflateContext` classes.
  ZipStream, behind PhpSpreadsheet's XLSX writer, streams its archive this way.
- **ZipArchive is bound, read-only, over archive/zip**, with php's error codes,
  stat arrays and `numFiles` and `name` properties.
- **akaunting's XLSX export writes its archive end to end** and now stops at
  `simplexml_load_string()` in PhpSpreadsheet's template reader.
  `ReportsTest` passes 4 of 9 where php passes 6.
- Dependencies upgraded, the loop holds at 562 ms, and the fork's fixture tree
  is 306 of 306.

## 2026-12-14 - upstream 1593fce9

- follow `1593fce9`, 172 commits after `e427524f`
- `migrations/run.sh` wrote the generated tree again, 8 files dropped
- **A Context is reset and released, so the fork's `runner/context.go` overlay
  was rebuilt on upstream's.** `eaf49e50` split `Context` into `start` and
  `release` for the reusable request pool. The fork's only edit there is the
  `SAPI` field, kept on top of the new shape.
- **The first memory walk folds the request footprint.** `5650bbcd` added
  `Runtime.foldFootprint` and set it from `Context.Register`. The fork's
  `runner/runtime_memory.go` keeps its reused visited set and folds there, and
  `runner/runtime.go` and `runner/context_superglobals.go` carry the field.
  `deepSize` and `visitedSet` are pointer-shaped again; `runner/phpx_memory.go`
  follows, and `clearWalkVisited` answers a runtime that never walked.
- **Frames moved into `runtime.go`.** Upstream deleted `runner/frames.go`; the
  fork keeps it as an overlay for its destructor hook, and the overlay deletes
  the two trivial upstream copies from its `runtime.go` so only one remains.
- **Five overlays were stale before this follow and it reverted them.** Sprint
  48's resource-identity check, the static-property reference and the lazy host
  ancestor had been committed to the tree but never captured, so the overlay
  install put the older files back. `internal/phpval/identical.go` lost the
  resource hook (two empty streams compared identical), `runner/static.go`,
  `runner/runner_assign.go`, `runner/flatstack_call.go` and `runner/helpers.go`
  lost their sprint-48 lines. All are captured again and the fixtures pass:
  `resource_identity.phpt`, `static_ref.phpt` and `host_parent_lazy.phpt`.

## 2026-12-11 - upstream e427524f

- follow `e427524f`, 165 commits after `f24b263c`
- `migrations/run.sh` wrote the generated tree again, 232 files dropped
- **Upstream collapsed the ps areas into one package.** `a2af1f5d` moved
  `stdlib/ps/<area>/` into `stdlib/ps/` and deleted the directories. The
  overlay's whole-file copies were rebased onto the new names, and
  `migrations/006-ps-package.sh` moves the fork's own `phpx_*.go` files into
  the one package, keeping `phpx_xxh3` a subpackage and rewriting the package
  clauses and the `px` area's imports.
- **Two fork edits had been made inside upstream files and were lost.** Sprint
  45 wrote `newFileStream` into `stdlib/ps/files/handle.go` and made the output
  stream a pointer in `wrapper.go` without an overlay, so the follow dropped
  both. They are overlays now, `files_handle.go` and `wrapper.go`, and the
  tmpfile fixtures pass again.
- **`deepSize` is unexported.** `02eb44e2` moved the walker into
  `runner/memory.go` under the package-private name. The overlays of
  `runner/context.go` and `runner/runtime_memory.go`, and the fork's
  `runner/phpx_memory.go`, call it by the new name.
- **`root` is `pExecRoot`.** The pexec area's bound type was renamed; the
  fork's `phpx_proc.go` and its stub follow the name.
- **Upstream's `pool_test` declares `function next()`**, which php refuses as a
  redeclare of the array builtin. phpx answers php's fatal, so the overlay uses
  a userland name and the test measures session freshness alone.

## 2026-12-08 - upstream f24b263c

- follow `f24b263c`, two commits after `704ddb75`
- `migrations/run.sh` wrote the generated tree again, 9 files dropped

## 2026-12-08 - upstream 704ddb75

- follow `704ddb75`, two commits after `24f314a1`
- `migrations/run.sh` wrote the generated tree again, 9 files dropped
- **A client with no base URL or headers takes a context swap.** Upstream
  `ee5a9ce0` gives `stdlib/ps/http`'s `prepare` the request's `WithContext`
  instead of a `Clone` when it has neither a base URL nor default headers to
  write, so the common path skips the copy.
- **The bench sweep runs with 1 GB free.** Upstream `704ddb75` lowers the
  floor `scripts/bench-http.sh` enforces from 4 GB to 1 GB, now that the
  served-request context fix removed the leak the higher floor covered.
- **Dependencies moved.** `go get -u ./...` takes the sqlite driver to
  `modernc.org/sqlite` v1.64.0, `libc` v1.83.0 and `memory` v1.13.1, the
  mysql driver to v1.11.0, `x/crypto` to v0.60.0 and `x/ansi` to v0.12.0.
- **The suite re-ran at the followed tip.** `go test -tags phpx ./...`
  passes 4,419 of 4,439 cases with 20 skip and covers 68.7% of statements. The
  untagged suite passes 4,247 of 4,264 with 17 skip. The upstream matrix passes
  320 fixtures and the fork's 274 on all three runtimes, and `phpx test .` in
  `phpx/testdata/phpunit` prints php's 60 tests and 173 assertions.

## 2026-12-08 - upstream 24f314a1

- follow `24f314a1`, two commits after `305488f1`
- `migrations/run.sh` wrote the generated tree again, 9 files dropped
- **A served request releases its context when it ends.** Upstream `72b92a71`
  adds `runner/context_state.go` and the save and restore pair around a
  served program, and `stdlib/ps/http/tracker.go` drops its context. Neither
  file is overlaid, so the follow takes both verbatim.
- **The bench sweep refuses a box without free memory.** Upstream `24f314a1`
  adds the guard to `scripts/bench-http.sh`, another file the fork does not
  overlay.
- **The reference was regenerated under `-tags phpx`.** The follow lands
  upstream's generated `docs/reference/` and `godoc.json`, which carry no
  fork registration; `atkins test:introspection` restores the 776 functions,
  `version_compare()` among them.
- **`phpx test` runs a vendored phpunit.** Commit `41b8246b`: a directory
  argument that holds `vendor/bin/phpunit`, or `vendor/bin/pest` when phpunit
  is absent, runs the entry through the same interpreter from the tree's own
  directory. `cd phpx/testdata/phpunit && phpx test .` reports the same 60
  tests and 173 assertions `phpx run vendor/bin/phpunit` does.

## 2026-12-08 - upstream 305488f1

- follow `305488f1`, 146 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 9 files dropped
- **Upstream's map index answers without reflection.** Upstream `15de160e`
  adds a `map[string]any` and `[]any` fast path to `runner/helpers.go`, which
  is an overlaid file: the migration copies the fork's copy over upstream's,
  so the follow would have dropped it. The overlay carries the two cases
  ahead of its reflect branch, where the behavior is the same and the
  dispatch is not. `go test -tags phpx ./runner/` covers it.
- **The output buffers' reuse was already the fork's.** Upstream `c24382f3`
  moves `ob_*` levels from `strings.Builder` to `bytes.Buffer` with a free
  list. The fork's overlay has that shape and a cap on the retained levels
  and bytes, so the follow dropped nothing but the upstream test. The fork's
  `TestBuffersReuseAfterDiscard` now checks the string a closed level
  answered is unchanged when the next level reuses its buffer.
- **The generated reference was rewritten.** `scripts/list-apis --index`, the
  implemented-apis table, the reference README and `bin/phpx info` regenerate
  against upstream's `internal/apidoc` and the fork's bindings.
- **README answers "Is my application compatible?" first.** The five consumer
  apps, the twenty library snippets and the tested surface sit in tables
  above the fork's goals, with the source of each and the report that settles
  it. The test-suite table carries this run's counts.
- **Areas and sprints have a page.** [phpx/docs/AREAS.md](phpx/docs/AREAS.md) lists every
  area of the tree with the command that measures it, and one row per sprint
  with the row before and the row after.
- previous: sprint 32 (`3bf7d665`). next: sprint 34, the five-app measure at
  this tip and `phpx test` over a vendored phpunit. `go test -tags phpx ./...`
  passes. `toolchain/testcmd.TestRunFixtureTime` is timing-based and fails
  when the machine carries another suite at the same time.

## 2026-12-08 - upstream c3383f8f

- follow `c3383f8f`, 142 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 20 files dropped

## 2026-12-08 - upstream 9538b36f

- follow `9538b36f`, 139 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 10 files dropped
- **The fixture cache skips flat precompilation.** Upstream `1ea0c66c` drops
  the `Exprs` cache from `worker.includeFor` and the `Precompiler`, so the
  interpreter cache no longer builds flat expressions on first use. This is
  upstream's test harness, and the follow takes it verbatim.
- **The GD resample fixture leaves the tree.** Upstream `9538b36f` moves
  `tests/fixtures/gd/resample.phpt` to `docs/examples/README.md`: GD stays out
  of scope, and a fixture that only passes with the extension enabled settles
  nothing about the fork.
- **The generated reference was rewritten.** `scripts/list-apis --index`, the
  implemented-apis table, the reference README and `bin/phpx info` regenerate
  against upstream's `internal/apidoc`, which shrank `godoc.json` by about a
  thousand lines.
- **Dependencies reset to upstream's go.mod.** The follow lands upstream's
  versions. `go get -u ./...` and `go mod tidy` re-apply the upgrade in the
  chore commit that follows.
- **The overlay tree runs clean.** `instanceof_namespace.phpt` requires
  `instanceofns/lib.php`, and the overlay mirror did not carry that support
  file, so `./phpx/testdata/...` reported one failure. The support file joins
  `phpx/testdata/patches/tests/fixtures/namespaces/instanceofns/`, and the
  whole fork tree is now 271 of 271 on all three columns. The pipeline skips
  `patches/` and was already clean. This makes the manual whole-tree run agree.
- **A stream filter runs on the stream it is appended to.** `stream_filter_append`
  was undefined, so relaticle's bootstrap stopped at Pao's capture filter. The
  binding now keeps a chain of filters beside the stream handle and the
  `fwrite`, `fread`, `fgets`, `stream_get_contents` and `feof` bindings consult
  it, so a write through a filtered handle runs the filter before the bytes
  reach the stream and a read runs it after they leave. The built-ins are
  `string.toupper`, `string.tolower`, `string.rot13`, `string.strip_tags` and
  `convert.base64-encode`/`convert.base64-decode` with `line-length` and
  `line-break-chars`. A registered class is built without its constructor,
  given `filtername`, `params` and `stream`, and called through `onCreate`,
  `filter` and `onClose`, with `stream_bucket_make_writeable`,
  `stream_bucket_append`, `stream_bucket_prepend` and `stream_bucket_new`
  carrying its buckets. `stream_filter_prepend` and `stream_filter_remove` are
  bound too, and the remove flushes the tail. Settled by
  `phpx/testdata/streams/stream_filters_test.php` and
  `phpx/testdata/streams/user_filter_test.php`, whose expected output is php
  8.4's. relaticle's suite now starts Pest and stops on Pest Browser's
  `socket_create_listen()`, an extension out of scope. Behind it sits Pest's
  `eval`. Limit: `fgetcsv` and `fscanf` do not read through a filter, and the
  zlib, iconv, quoted-printable and dechunk families are not built.
- **A stream filter class extends `php_user_filter`.** The class an app's
  stream filter extends was not declared, so `class F extends php_user_filter`
  raised `parent class php_user_filter not found` at hoist. A prelude,
  `runner/phpx_prelude/streams.php`, now declares php's base with its three
  properties and a `filter()` a subclass may narrow with a return type, and
  `runner/phpx_prelude.go` registers it, so the class loads on the autoload
  `extends` starts. Settled by `phpx/testdata/streams/php_user_filter_test.php`,
  whose expected output is php 8.4's. This clears relaticle's bootstrap. The
  next wall is Pao's `stream_filter_append()`, and behind it Pest's `eval`,
  which stays out of scope. Limit: appending a filter is not bound, so no
  stream runs through the base.

## 2026-12-08 - upstream aa7068ad, sealed coverage, and ??= on ArrayAccess

- follow `aa7068ad`, 137 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 0 files dropped
- **The coverage overlay carries upstream's `Seal`.** Upstream `aa7068ad`
  added `sealed []Block` and `Collector.Seal()` to
  `runner/coverage/coverage.go`, which folds the marks into blocks and
  releases the statement table so a fixture can drop its program after the
  last run. The fork's overlay of that file is its own optimized fold, so the
  follow's verbatim copy dropped the new method and `tests/fixture_run.go`
  stopped compiling. The overlay now has the sealed field, `Blocks()` reads it
  first, and the fork's sort-fold body sits in `blocks()` behind `Seal()`. The
  fork's pointer cache and one-allocation registration stay.
- **The generated reference was rewritten.** `scripts/list-apis --index`,
  `implemented-apis.md` and `docs/reference/README.md` regenerate against
  upstream's new `stdlib/go/bindings/net-http-serve.go` and the server
  handler split. `scripts/list-apis.TestIndex` was the one test the follow's
  first pass failed.
- **Upstream's work.** The go runtime's HTTP server is a separate binding
  (`net-http-serve.go`, `testdata/goserver/handlers.go`), the test tree reads
  every package through its exported surface, and `tests/goruntime_bench_test.go`
  joins the suite.
- **`??=` on an `ArrayAccess` element stores through `offsetSet`.** php reads
  `$object[$k] ??= $v` through `offsetExists`, calls `offsetGet` only when the
  key is there, and stores the right operand through `offsetSet` when the key
  is missing or reads null. The interpreter's coalesce path read the base as
  array storage and raised `assign: target is not an array`. The fork-owned
  `runner/phpx_spl.go` carries the read and php's call order, and
  `runner/runner_coalesce.go` calls it ahead of its array path. Settled by
  `phpx/testdata/classes/arrayaccess_coalesce_assign.phpt`, whose expected
  output is php 8.4's and which pins the order with a logging `ArrayAccess`.
- **Measured.** 270 of 271 fixtures pass on all three columns. The one failure
  stays the missing support file under
  `phpx/testdata/patches/tests/fixtures/namespaces`. `go test -tags phpx ./...`
  passes. The limit that remains is `$r = &$object[$k]`, which binds a value
  and not the element's slot.

## 2026-12-07 - a magic call's named arguments, and app coverage by files

- **A magic call receives named arguments as keys of `$arguments`.** php's
  `__call` and `__callStatic` keep the name of a named argument as the key of
  the `$arguments` array, and an unpacked string-keyed array arrives keyed. phpx
  handed the script its internal `NamedArg` value instead, so
  `array_values($arguments)` could not strip the name and the next spread built
  a named argument the target did not declare. Livewire's trait lifecycle hook
  spreads `['view' => ..., 'data' => ...]` into
  `wrap($component)->$method(...)`, which reaches the component through
  `__call`. urlhub's user-overview dashboard raised `Unknown named parameter
  $view` on two `DashboardPageTest` cases. `runner/phpx_magiccall.go` now builds
  the argument array with each name as its key. Settled by
  `phpx/testdata/classes/magic_call_named_args.phpt` against php 8.4.
- **The app measurement reports file breadth beside statement depth.**
  `phpx/testdata/apps/stmts.py` counts the `app/` files a run hit and loaded
  against every `app/` file on disk, so `boot.sh` and `cover.sh` print a second
  denominator. The statement percentage divides by the files a run loaded, which
  flatters a suite that stops early. The file count divides by the app.
- **Measurements.** urlhub's `tests/Feature` tree passes 175 of 191 with 3
  failures and 13 errors, where it passed 173 with 5 failures and 13 errors.
  Its `tests/Unit` tree passes 139 of 166 with 4 errors, from 137 with 6: the
  two `Unknown named parameter $view` cases and two chart errors were the same
  bug. Boot holds on all five: four answer php's status and relaticle boots
  where php 8.4 cannot. The file breadth each run reaches is in
  [phpx/docs/TESTING.md](phpx/docs/TESTING.md): urlhub's Feature tree reaches 49 of 52
  files, akaunting's `ItemsTest` 209 of 1,086, project-management's suite 21 of
  151.
- **Gates.** `go test -tags phpx ./...` passes. 269 of 270 fixtures pass on all
  three runtimes, the one failure the known missing support file under
  `testdata/patches/tests/fixtures/namespaces`.

## 2026-12-07 - upstream 01259402, the test tree and the go runtime

- **The follow.** `follow.sh` took upstream's tree at `01259402`, 133 commits past the last one,
  and `migrations/` rewrote the fork's half over it. Upstream's work is a test-tree restructure
  (every package's tests now reach it through its exported surface) and a go-runtime redesign where
  an `import` statement is the only selector, and the fork follows both.
- **The overlays were rebased.** `stdlib/imports.go` collapses the go areas to one
  `stdlib/go/bindings` import and the fork adds its own `stdlib/px/phpx` line. `parser/parser.go`
  drops the `useGo` call upstream deleted, and `parser/expr.go` gains the two import-only errors
  (`a go slice type needs an import statement`, `a go map type needs an import statement`) plus go's
  multi-argument `print`. `runner/invoke.go` regains the net/http handler conversion and the
  `flatstack` compiler its `netHTTP` decline, so a PHP callable still fills an `http.Handler`.
  `runner/expr/direct.go` is the fallback the follow found broken: the last run wrote the
  `??`/offsetExists seam into the tree but not into `phpx/testdata/patches`, so upstream's version
  landed over it and twig's `$this->data[$node] ?? []` called `offsetGet` directly again.
  `phpx/scripts/overlay.sh capture` now runs after these edits.
- **Upstream's test packages are external.** Five overlays kept `package runner` /
  `package parser` files upstream had moved to `runner_test`/`parser_test`, which lost the helpers a
  sibling external test needed. `runner/runtime_registry_test.go` and `runner/runtime_test.go` were
  rebased onto upstream's external versions with the fork's declaration-order and atomic-coverage
  expectations re-applied; `runner/runtime_memory_test.go`, `runner/static_test.go` and
  `runner/runner_control_test.go` stay internal and get internal `mustNew`/`mustFlatNew` from
  `runner/phpx_testutil_internal_test.go`, and `parser/phpx_testutil_test.go` gives the external
  parser tests `mustParse`. The untagged build filters `phpx: true` fixtures in `FindFixtures` and
  `FindFixturesFS` (`tests/phpx_fixtures.go`), which the embedded loader already did.
- **splint's package fixer names a main package's external test after the checkout directory.**
  In a checkout below `tree/` that is `tree_test`, and `config_test.go` stopped compiling after the
  follow. `phpx/scripts/splint-fix.sh` puts the clause back to `main_test` for any directory whose
  code declares `package main`.
- **A constructor frame and a static method frame flushed without their value.** An instance named
  only by a constructor argument, or returned by a static method, had no root at the frame's flush
  and ran its `__destruct` before the caller stored it. league/csv's `Reader::createFromString`
  closes its stream that way, so `count($csv)` raised `Unable to rewind the document` and the csv
  shim went from 3 of 3 to 0. `runner/runner_frame.go` passes the instance `__construct` built and
  `runner/static.go` passes the method's return value to `popFrameHolding`; both are pinned by
  `12:` and `13:` in `phpx/testdata/classes/destruct.phpt`, settled against php.
- **The lint gate is a ratchet.** Upstream's tip runs clean under the splint on this machine, and
  the fork's prose does not, so a delta against upstream charged the fork for writing at all.
  `phpx/splint-baseline.txt` now holds one rule and a count per line and `lint-delta.sh` fails only
  when a rule counts more, printing upstream's count beside each as the backlog measure, the same
  shape `scripts/vale-gate.sh` uses.
- **Dependencies.** `go get -u ./...` moved `modernc.org/sqlite` to v1.64.0, `libc` to v1.83.0,
  `golang.org/x/crypto` to v0.60.0, `go-sql-driver/mysql` to v1.11.0 and four smaller modules.
  Both suites pass after the upgrade.
- **Measurements.** `phpx/testdata/frameworks/summary.sh` passes all 21 shims. The OOP comparison
  (`phpx/bench/oop`) reads 204.0 ms for the OOP app against php's 37.0 ms, and 51.5 ms for the flat
  control against upstream's 40.6 ms, 1.27x; the ratios are in its README.
- **Suites.** `go test -tags phpx ./...`: 4,452 pass, 19 skip; `go test ./...`: 4,279 pass, 17 skip.
  328 upstream fixtures and 165 fork fixtures pass on all three runtimes; phpunit's nine files
  print what php prints; the lifecycle script passes.

## 2026-12-06 - an ArrayAccess element writes back, and ?? asks offsetExists

- **A nested write through an `ArrayAccess` element is stored back.** `$object[$k][] = $v` and
  `$object[$k]['x'] = $v` read the element through `offsetGet`, write into it and store it back
  through `offsetSet` when the method returns by reference, which is what php's `ArrayObject`,
  `ArrayIterator` and `WeakMap` do. Before, the write landed on the copy `offsetGet` answered and
  the object never saw it: Livewire's `ComponentHookRegistry::initializeHook()` lost every hook
  (`static::$components[$target][] = $hook`) and Twig's `$weakMap[$node][] = $value` dropped every
  write. `runner/phpx_spl.go` carries the read, the write and the store-back, `runner/runner_assign.go`
  the seam, and the prelude marks `offsetGet` on `ArrayObject`, `ArrayIterator` and `WeakMap` by
  reference. `SplObjectStorage`, `SplDoublyLinkedList` and `SplFixedArray` stay by value because php
  drops the write there too. Settled by `phpx/testdata/classes/arrayaccess_write.phpt` against php
  8.4, a copy taken before the write keeping its old values.
- **`??` on an `ArrayAccess` object asks `offsetExists` before `offsetGet`.** `$wm[$missing] ?? $r`
  called `offsetGet` directly, so WeakMap's missing-key `Error` escaped where php runs the right
  operand; the same read sits in Twig's `SafeAnalysisNodeVisitor` (`$this->data[$node] ?? []`).
  `runner/expr/phpx_offset.go` compiles the quiet read for the coalesce's left operand.
  Settled by `phpx/testdata/classes/arrayaccess_coalesce.phpt` against php 8.4.
- **The Twig shim passes.** The two fixes move `phpx/testdata/frameworks/twig` from 0 of 5 to 5 of 5
  (`OK (5 tests, 11 assertions)`, as php prints), and the wall [TESTING.md](phpx/docs/TESTING.md) recorded
  leaves the Open table.
- **A trait method keeps the attributes it was declared with.** `ReflectionMethod::getAttributes()`
  through the composing class asked the class's source for `P::realPrimaryKey`, where the attribute is
  written on `T::realPrimaryKey`, which is the shape Livewire's `#[Computed]` lookup reads. Found
  while root-causing Filament's powergrid `realPrimaryKey` and `canLoadMore`. With the two
  ArrayAccess fixes, urlhub's `AuthPage` went from 10 failures to 3; this fix then moves the
  Overview page's failure from `Unknown named parameter $view` to the intl formatter, and the two
  UserOverview pages still answer the named-parameter error. `runner/phpx_methodsite.go` records
  the declaration site against the shared `FuncDecl`,
  `runner/phpx_reflect.go` carries `attrClass`, and the prelude asks the trait's key while
  `getDeclaringClass()` still answers the composing class.
  Settled by `phpx/testdata/classes/trait_method_attributes.phpt` against php 8.4.
- **A wider akaunting slice is measured.** `tests/Feature/Common/SourcesTest` (2 tests) prints php's
  totals; the whole `Common` directory (53 tests under php) grows the heap past 3.8 GB and does not
  finish, so the measured slices stay `ItemsTest` and `SourcesTest`. Both numbers, and the memory
  wall, are in [TESTING.md](phpx/docs/TESTING.md).

## 2026-12-06 - tmpfile names its path, and quiet stops at a call

- **`tmpfile()` names the file it opened.** `stream_get_meta_data($h)['uri']` answered an empty
  string and the file was unlinked at creation, where php answers the temp path and leaves the file
  on disk until the handle closes or the script ends. Symfony's `UploadedFile` checks
  `is_file()` on that uri, so akaunting's `testItShouldImportItems` stopped on
  `The file "" does not exist` before the controller ran. `stdlib/px/phpx/tmpfile.go` calls
  `files.RememberTempFile`, which records the handle's metadata, keeps the path on disk and removes
  it on `fclose()` or at the end of the run through the shutdown list. Settled by
  `phpx/testdata/streams/tmpfile_test.php` against php 8.4.
- **The second `stream_get_meta_data` registration is gone.** `stdlib/px/phpx/vendor_funcs.go`
  carried a stub that answered an empty uri for every handle; whichever area registered last won,
  and the fork's stub shadowed the binding over the handle's recorded facts. The stub was dead
  once `stdlib/ps/files` grew the real one, and its removal is what lets the tmpfile fix show.
- **The quiet mode of `isset()` and `empty()` stops at a call.** The flag covered an argument's
  whole evaluation, so code the argument reached read properties through `__isset`: akaunting's
  export request ran a Bugsnag `QueryExecuted` listener under a quiet argument, the listener read
  `$this->app->bugsnag` as null, the controller caught the error and answered 302 where php
  answers 200. php's silence is lexical to the argument, so `runner/runner_frame.go` suspends the
  flag on `invokeFunc`, `invokeMethodFrom` and `invokeClosure`, restoring it when the body returns.
  Settled by `phpx/testdata/classes/quiet_callee_test.php` against php 8.4: a property hook's
  getter reads through `__get`, and a build without the suspend reads through `__isset`. This
  closes the last named wall on akaunting's `ItemsTest` other than fileinfo, and the import test
  passes.
- **akaunting's suite passes eight of ten.** Both export tests now reach the fake download's
  `BinaryFileResponse`, whose MIME guess needs fileinfo (out of scope); the list, create, update,
  delete and import paths pass. `phpx/docs/TESTING.md` and `ACCEPTANCE.md` carry the new numbers, and
  the two root-caused entries leave the Open table.

## 2026-12-06 - the apps' suites: quiet magic, private dispatch, removeChild

- **An `isset()` or `empty()` argument stops governing code a magic accessor runs.** `rt.phpxQuiet` stayed
  set while `__get`, `__set`, `__unset` and `__call` executed their bodies, so a property read inside a
  callback they invoked answered through `__isset` instead of `__get`. akaunting's Eloquent `__get` lazy-loads a
  relation, dispatches a `QueryExecuted` event, and Bugsnag's listener reads `$this->app->bugsnag`: phpx
  answered null where php answers the client, and all ten of the app's `ItemsTest` cases stopped on
  `call leaveBreadcrumb on nil`. `phpxQuietSuspend` clears the flag for the invocation and restores it, in
  `runner/phpx_magicprop.go` and `runner/phpx_magiccall.go`. Settled by
  `phpx/testdata/classes/quiet_nested_get_test.php` against php 8.4.
- **`$this->f()` binds to the private method the running class declares.** The fork dispatched on the
  instance's class alone, so a child's public method of the same name answered the parent's private call:
  phpunit calls `$this->runTest()` from `PHPUnit\Framework\TestCase`, where the method is private, and Laravel's
  protected override answered, whose `parent::runTest()` php never reaches but phpx then refused. The receiver
  must be an instance of the running class, which is php's own rule. `runner/phpx_private_dispatch.go` carries
  the lookup and `runner/helpers.go` calls it. Settled by
  `phpx/testdata/classes/private_dispatch_test.php` against php 8.4.
- **`DOMDocument::removeChild()` is bound**, and a nil host pointer field reads as php's null rather than an
  empty string. php's `DOMDocument` extends `DOMNode`; `tijsverkoyen/css-to-inline-styles` drops the document
  element to serialise the doctype alone, which Laravel's mail renderer calls. Settled by
  `phpx/testdata/dom/remove_child.phpt` against php 8.4.
- **flatstack declines a program that declares `__get`, `__set`, `__isset`, `__unset`, `__call` or
  `__callStatic`.** The engine runs no magic accessor, so a missing property answered null where php calls the
  method; the atomic fallback now runs the whole program on the interpreter. `flatstack/engine/program_compiler.go`
  is overlaid. The new quiet fixture was the case that caught it.
- **The five consumer apps were measured again**, and akaunting's suite runs to a report for the first time:
  `tests/Feature/Common/ItemsTest` executes all ten tests under phpx, where the process used to overflow its
  stack before the first one, and seven pass; the three that do not name fileinfo (out of scope), an empty
  upload path and a 302 on the export route. [phpx/docs/TESTING.md](phpx/docs/TESTING.md) carries the per-project tables
  and the new coverage.

## 2026-12-06 - a trait's parent:: chain, and loadHTML's document shape

- **`parent::` in a trait composed by a class and by its parent runs one level per composition.** The fork
  resolved the parent's copy of the method with the instance's class as the frame's scope, so the call folded
  back onto itself and overflowed the stack. `runner/runner_frame.go` gains `invokeMethodFrom`, which carries
  the class the declaration was resolved on, and `runner/static.go` passes the class the static call named;
  the body still runs on the instance, while `self::` and `parent::` resolve from that class. Both files are
  overlaid, because the follow lands upstream's version verbatim. Settled by
  `phpx/testdata/traits/parent_chain.phpt` against php 8.4.
- **`DOMDocument::loadHTML` builds php's document shape.** The fork parsed the fragment flat, so a caller that
  walked the body found none; Laravel's console renderer walks exactly that. The parse now gives the fragment
  a doctype unless `LIBXML_HTML_NODEFDTD` is passed, keeps a leading comment or processing instruction above
  the `html` element, files the head elements under `head` and the rest under `body`, and opens a paragraph
  for text that leads the body. `saveHTML` serialises it and closes a void element at its start tag. Settled
  by `phpx/testdata/dom/loadhtml_document.phpt` against php 8.4.
- **An element serialises its attributes in document order.** `domNode` already recorded the order `setAttr` wrote
  and the parse read, but `saveXML` and `saveHTML` sorted the names, so a tag came out in a different order from
  php's and a signature over it would differ. `attrNames` folds the recorded order and the sorted remainder into
  one list, and both serialisers and `attributes` read it. `setAttr` is the only writer and nothing removes an
  attribute, so the two lengths agree and the recorded slice is returned as it stands, with no allocation per
  element; the map-and-sort path stays for a node a binding built straight into `Attrs`. Settled by
  `phpx/testdata/dom/attribute_order.phpt` against php 8.4; the engine's column skips, because a `foreach` over
  `attributes` runs zero times there and the discovery is in [ACCEPTANCE.md](ACCEPTANCE.md).
- **The follow landed `f7d55f3a`** (the coverage table's pointer-width hash, `go 1.27.4`,
  `scripts/build.sh`, and `govulncheck@latest` in upstream's `atkins.yml`).
- **Dependencies:** `go mod tidy` lists `golang.org/x/text` in the direct require block, where
  `stdlib/px/phpx/mbstring.go` and `mbstring_extra.go` import it. `go get ./...` moved nothing.
- **The index and the reference were regenerated** with `-tags phpx` (56 classes), and `mdox:fmt` reflowed
  `phpx/docs/TESTING.md` and `phpx/bench/oop/README.md`; the 2026-12-04 run had committed both wrapped, so the
  pipeline's last leg ended on a diff.
- gates: `go build` and `go vet` under both tags, `go test ./...` and `go test -tags phpx ./...`, the fork
  fixture matrices, `scripts/list-apis`' `TestIndex`, and `scripts/vale-gate.sh`.

## 2026-12-05 - upstream f7d55f3a

- follow `f7d55f3a`, 106 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 6 files dropped

## 2026-12-04 - the apps' suites measured, gc_status and isset on a static

- **`gc_status()` answers php 8.3's twelve keys** (`stdlib/px/phpx/runtime_funcs.go`). PHPUnit 13.4's
  `SystemGarbageCollectorStatusProvider` passes every key to `GarbageCollectorStatus::__construct()`, whose
  parameters are typed `int`, `float` and `bool`; phpx answered php 8.2's four keys, so `application_time` was null
  and urlhub's suite stopped before its first test. The binding answers `running`, `protected` and `full` false,
  `runs`, `collected` and `roots` 0, `threshold` 10001, `buffer_size` 16384, and the four times 0.0. Settled by
  `phpx/testdata/functions/gc_status.phpt`.
- **`isset()` and `empty()` answer false and true for an undeclared static property.** php raises only on a read,
  and Laravel's `HasFactory::newFactory()` probes `isset(static::$factory)`, so two of urlhub's `RegisterTest`
  cases errored. The refusal is a quiet error now, which the isset/empty wrapper already swallows; a read still
  raises php's `Access to undeclared static property`. Settled by `phpx/testdata/classes/static_isset.phpt`.
- **The app measurement gains a suite statement profile.** `phpx/testdata/apps/cover.sh` runs an app's own suite
  under `--cover` and `stmts.py` tallies `app/`, `laravel/framework` and vendor; `boot.sh` shares the tally, so the
  boot and the suite report one denominator. urlhub's `tests/Feature` runs 466 of the 536 `app/` statements in the
  files it loaded, its `tests/Unit` 347 of 471, project-management 48 of 1,082, and erpsaas 197 of 3,675.
- **The five consumer tests were re-measured on 2026-12-04.** Every file parses (35,669 of 35,669), every class php
  loads loads (2,356 of 2,356), all five apps boot, four answer php's status, and three of five suites run. urlhub's
  Feature tree reports 191 tests and 541 assertions with 11 errors and 10 failures where php answers `OK (191 tests,
  578 assertions)`; its Unit tree reports 166 tests and 332 assertions with 6 errors and 23 failures where php
  reports 2 failures. project-management prints php's totals, erpsaas's 48 Pest tests stop at intl, relaticle at
  `php_user_filter`, and akaunting in a recursion.
- **`phpx/docs/TESTING.md` is the report**: per-project tables for the five tests and the apps' suites, the suite
  coverage table, what a pass means, and what the measurement means for someone integrating phpx.
- gates: `go build` and `go vet` under both tags, the two new fixtures on all three runtimes, and the app
  measurements above.

## 2026-12-04 - getopt, a nullable default, and phpunit 9's suite

- **`getopt()` is bound** (`stdlib/px/phpx/getopt.go`): phpunit's launcher reads `--prepend` with it, and phpunit
  9.5's `vendor/bin/phpunit` stops before it loads a test without it. The binding answers short options with a
  required or an optional value, long options with `=` or the next argument, a repeated option into a list, `--`
  and the first argument that is not an option, in php's order. The third argument is an output parameter, so
  `modelutil/phpx_byref.go` names position 2. `getopt_test.go` holds php 8.4's output for eighteen argument lists.
- **A typed parameter with a null default is nullable** (`runner/phpx_trace.go`): php reads `Foo $f = null` as
  `?Foo`. 8.4 deprecates the spelling and still accepts it. phpunit 9.5's `TestRunner(TestSuiteLoader $loader =
  null)` passes null, and the fork raised a TypeError. `implicit_nullable_param.phpt` settles a function and a
  promoted constructor parameter against php.
- **project-management's suite runs.** `phpx/testdata/apps/suite.sh bin/phpx /data/apps/project-management tests`
  prints `Tests: 2, Assertions: 2, Failures: 1`, php's totals, and the failure is the app's own
  200-where-it-expects-302. The wall it stopped on was phpunit's `getopt()` and the null loader, both closed here.
  Three of the five apps' suites now run. [phpx/docs/TESTING.md](phpx/docs/TESTING.md) and `README.phpx.md` say so.
- **A pcre pattern reads whitespace as php does** (`stdlib/ps/compat/regex_compile.go`, an overlay): every ASCII
  whitespace before the opening delimiter is skipped, and only a space, a newline or a carriage return between the
  closing delimiter and the modifiers. A tab there fails as php fails, and a space among modifiers matches.
  `preg_pattern_delimiters.phpt` carries both.
- **The suite tables were re-measured** on 2026-12-04: 4,862 Go tests (4,844 pass, 18 skip) and 71.6% of statements,
  573 fixtures over both trees (327 upstream and 246 fork) on all three runtimes with 0 failures. The fixture
  profile covers 57.7%, phpunit's nine files print php's totals, and lifecycle passes 9 of 9.
- **Dependencies:** `charmbracelet/x/ansi` 0.12.0, `go-sql-driver/mysql` 1.11.0, `modernc.org/sqlite` 1.64.0,
  `modernc.org/libc` 1.82.14, `modernc.org/memory` 1.13.1 and `ncruces/go-strftime` 1.2.0.
- **The OOP benchmark was re-run** (`phpx/bench/oop/README.md`): php 36.8 ms and phpx 205.3 ms on the OOP app
  (5.6×), and phpscript 39.8 ms and phpx 52.5 ms on the flat control (1.32×).
- gates: `go build` and `go vet` under both tags, `go test ./...` and `go test -tags phpx ./...` after the
  dependency update, the fixture matrices above, `test:phpunit` and `test:lifecycle`.

## 2026-12-03 - a static property must be declared, and one may not be unset

- **`Class::$name` read a name no declaration carried as null, and `unset(Class::$name)` deleted it.** php
  resolves the name against the class that runs the reference and its chain, and refuses both. A read or a
  write raises `Access to undeclared static property A::$x`, and an unset raises `Attempt to unset static
  property A::$x`. A declared property is seeded in its bag at the first access, a null default included,
  so a missing key is a name no declaration carries.
- **The check sits in `staticStorageFor`, the seam a read, a write, a compound write and the flat engine
  already share** (`runner/phpx_statics.go`): the interpreter's `helperStaticProp` and `setStaticProp`, the
  flat `GetStaticProp` and `SetStaticProp`, and `PhpxStaticProp` all reach it. `execUnset` resolves the
  class and raises php's message instead of deleting, so an unknown class still answers php's
  `Class "Nope" not found` (`runner/phpx_unset.go`, `phpxStaticOwner`).
- **The untagged build keeps upstream's answer.** `phpxStaticDeclared()` answers true under `-tags phpx`
  and false in the stub, so `go test ./...` still pins the leniency while `go test -tags phpx ./...` pins
  php's error, and `runner/static_test.go` is overlaid for the branch.
- **Settled by `phpx/testdata/classes/static_undeclared.phpt`**, whose expected output is php 8.4's: a
  read, a write and an inherited read raise the error, both unset forms raise theirs, and an inherited name
  still writes the declaring class's storage. The fixture passes the php, interpreter and flat stack
  columns.
- gates: `go build` and `go vet` under both tags, `go test ./...` and `go test -tags phpx ./...`, 327/327
  upstream fixtures on all three runtimes, and the fork's `phpx/testdata/*` matrix

## 2026-12-01 - upstream 8467f374

- follow `8467f374`, 105 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 73 files dropped
- the 105 commits are a toolchain move (the test, install and update commands under `toolchain/`), a
  generated class map that `runner.New` loads (and refuses a bad one for: `New` now answers
  `(*Runtime, error)`, and `newRuntime` keeps the constructor), a re-rooted test command, and the new
  `stdlib.RegisterFS` seam. Every overlay was three-way merged onto that upstream; 108 merged cleanly and
  four needed a hand (`runner/runtime.go`, `runner/coverage/coverage_test.go`, `runner/runtime_registry_test.go`
  and the moved `runner/coverage/cover_test.go`). The fork keeps its seams: the prelude and slot hooks in
  `runner/helpers.go`, the trait and abstract rules, `PhpxRunLate` after `RegisterFS`, and the fork's
  coverage default
- `runner/coverage/phpx_reserve.go` is new: upstream's `stmtTable` refactor dropped `reserve`, which the
  fork's batched profile writer calls, so it moves to a fork-owned file instead of an edit to upstream's
  `table.go`
- `lint` follows upstream's `ClassExists(class, true)`, which autoloads the fork's PHP prelude. A script
  naming `ReflectionClass` or `ReflectionMethod` is then known, as it is at runtime. Upstream's
  `TestFileReportsUndefinedClasses` asserted the opposite, so `lint/lint_test.go` is overlaid with
  `UndefinedClass`/`UndefinedMethod` in the two negative cases and keeps one positive host class
- fork Go tests now build a runtime through a `mustNew` helper, because `runner.New` answers an error. The
  helpers are fork-owned (`runner/phpx_testutil_test.go`, `stdlib/{px/phpx,ps/compat,ps/files,ps/pexec}/phpx_testutil*_test.go`)
- the generated documents were regenerated with `-tags phpx` (`internal/apidoc/godoc.json`,
  `docs/reference/extensions/implemented-apis.md`, `docs/reference/README.md`); the untagged generator
  publishes 42 classes, the phpx build 56
- direct edits the earlier runs had committed to upstream files (the coalesce lowering in `runner/errors.go`
  and `runner/runner_coalesce.go`, the compat buffers, the core closure and string compare, the http
  wrappers) were discarded by the verbatim checkout and are back as overlay files, so the next follow keeps
  them
- gates: `go build ./...`, `go build -tags phpx ./...`, `go vet` under both tags, `go test ./...` and
  `go test -tags phpx ./...`, 327/327 upstream fixtures on all three runtimes, the fork's own
  `phpx/testdata/*` matrix, `test-hello-world`, `test-shebang`, the database fixture on sqlite/mysql/postgres
  and `scripts/test-lifecycle.sh`

## 2026-11-28 - a generator's goroutine ends when its consumer drops it

- **A `foreach` that left a generator early left the body's goroutine parked for the process's life.** The
  consumer sent `resume` once and the body waited for the next send that abandonment never makes, so a
  SIGQUIT of the commonmark functional leg found the abandoned generators in `chan receive` and the heap
  kept what their frames held. `stdlib/px/phpx/generators.go` gives each body a `stop` channel that
  `runtime.AddCleanup` closes when the `Generator` is collected, and the yield selects on `resume` or
  `stop`, where `Goexit` ends the body. The step protocol is unchanged: the consumer still sends `resume`
  and waits for `paused`, and only abandonment takes the new path.
- **The body goroutine holds a `genRun` and never the `Generator`.** A cleanup attached to a `Generator`
  the body still named could never run, so the state the two sides share moved out of the `Generator` and
  the body reaches it there.
- **A frame a yield detached is marked.** The abandonment path runs the body's deferred `popFrame` calls,
  which would pop frames the runtime still holds. `runner/scope.go` marks the scopes a yield took off the
  stack and `popFrameHolding` returns for a marked one.
- **`TestAbandonedGeneratorStopsItsGoroutine` pins the lifetime.** It abandons 10,000 generators after one
  `current()`, forces GC and polls `runtime.NumGoroutine` back to its baseline. Without the fix it reports
  10,002 against a baseline of 2. The test drives the binding directly because php bounds no Go goroutine,
  so the fixture matrix cannot express the count.
- **Measured on the commonmark functional leg** under `GOGC=off GOMEMLIMIT=6GiB`, counterbalanced `A B B A`,
  six runs a side: the median is 59.8 s before and 60.4 s after, inside the spread of the samples. A
  SIGQUIT at the same test position finds 7 generator goroutines parked before and none after. The live
  heap at the forced GC is 184 MB before and 190 MB after, and the peak live heap at a mid-run collection
  is 553 MB before and 520 MB after: this leg abandons few generators and holds little in them, so its
  live heap is not where the 1.5 GB in the report came from.

## 2026-11-27 - the allocator's view of memory, and a walk that allocates nothing

- **`memory_get_usage(true)` ignored `$real_usage`.** php splits the figure: without the flag it is the live
  values the script holds, and with it the bytes the allocator has taken from the system. A queue worker reads
  the real form once a job (`Illuminate\Queue\Listener` stops at a configured limit) and php-timer formats
  `memory_get_peak_usage(true)` into a suite's report, where phpx answered the walk estimate for both.
  `runner/runtime_memory.go` answers the real form from the Go heap's system bytes, never below the live
  estimate or the peak it already reported, and `stdlib/ps/internals/internals.go` reads the flag. Both are
  overlaid whole under [`phpx/testdata/patches/`](phpx/testdata/patches/), so a follow keeps the answer.
  Settled by [`phpx/testdata/functions/memory_real_usage.phpt`](phpx/testdata/functions/memory_real_usage.phpt),
  whose expected output is php 8.4's, and `runner/phpx_memory_test.go` covers the relations the two forms hold.
- **The real read takes `runtime/metrics`, not `ReadMemStats`.** The four heap classes (`heap/objects`,
  `heap/unused`, `heap/free`, `heap/released`) sum to `MemStats.HeapSys` exactly, and `metrics.Read` answers
  them without the stop-the-world pass `ReadMemStats` runs. Measured on an Intel i9-9900K with
  `go test -tags phpx -run XXX -bench 'BenchmarkPhpxRealMemoryUsage' -benchmem -benchtime 1s -count 6 ./runner/`:
  314.2-316.1 ns/op against 15,969-17,253 ns/op for the fallback, 0 allocations either way. A name the runtime
  stops publishing answers `KindBad`, and the read falls back to `ReadMemStats`: a future Go that renames a
  class costs time and not a wrong figure.
- **A memory walk allocated three times per walk and kept nothing.** `newVisitedSet` made two maps per walk,
  their buckets grew with every container the walk saw, and the walk's own total escaped to the heap because a
  running flat VM's callback captures it. The maps now sit on the runtime and are cleared between walks, and
  that callback's sum lands on a field. Measured the same way with `BenchmarkPhpxMemoryWalk` over 1,000 live
  arrays: 121.7-125.0 µs, 74,512 B/op and 24 allocs/op before, 73.4-75.9 µs, 0 B/op and 0 allocs/op after. The
  reuse is bounded: a walk that saw more than 4,096 containers drops the maps, so a request that touched a
  large heap does not pin the buckets for the runtime's life.
- **Three fixtures the last entry added could not run on the bytecode engine, and a golden fixture cannot opt
  a column out.** `coalesce_assign_copy` and `append_binding_slice` became `.phpt` documents with
  `runner: {flatstack: false}`, the form the harness reads that opt-out from: the engine stores a coalesced
  handle where php copies, and refuses an append to a slice a binding answered. `eval_file_name_test.php`
  became `runner/phpx_eval_test.go`, because its answer is path-dependent and only a golden fixture runs in
  place, where no column can be skipped. The engine names an eval'd file without its caller. The Go test pins
  php's `<caller>(<line>) : eval()'d code` name and the `#[Test]` attribute the eval'd method carries.
- **`docs/flatstack-phpunit-walls.md` moved to [`phpx/docs/FLATSTACK-WALLS.md`](phpx/docs/FLATSTACK-WALLS.md).**
  `follow.sh` drops a tracked path upstream does not carry, and only its `fork_owns` list survives a follow, so a
  document the fork wrote belongs under `phpx/`.
- **upstream had nothing new to follow.** `upstream/main` is `30e1dce7`, which the 2026-11-26 follow absorbed.
  `go get ./...` and `go mod tidy` changed no dependency. 328 upstream and 237 fork fixtures pass on all three
  runtimes, and `go test ./...` and `go test -tags phpx ./...` pass.

## 2026-11-27 - a function import's own table, a backtrace site, and sqlite functions on :memory:

- **`eval()`'d code named no caller and kept no attributes.** php names it `<caller>(<line>) : eval()'d code`, and
  Pest's `TestSuiteLoader` accepts a test-case class `eval` declares only when that name holds `TestCaseFactory.php`;
  phpx answered `eval()'d code`, so Pest reported `No tests found.`. `PhpxEval` names the code with its call site,
  and the code's scan joins `evalMeta` so `ReflectionMethod::getAttributes()` reads the `#[Test]` each generated
  method carries. Settled by `phpx/testdata/functions/eval_file_name_test.php`
- **`??=` stored an array by handle.** `$x ??= $arr` kept one array, so `array_shift($x)` took an element out of
  `$arr` too; php copies at assignment. `runner/runner_coalesce.go` copies at its three stores and
  `runner/phpx_value.go` reads through a `Coalesce` when it decides a copy is due. Pest's `ArgvInput` reads
  `$argv ??= $_SERVER['argv']` and shifts the script name off, which emptied the superglobal and left PHPUnit with no
  test path. Settled by `phpx/testdata/syntax/coalesce_assign_copy_test.php`
- **An empty filename named the working directory.** `file_exists('')`, `is_dir('')` and `is_readable('')` answered
  true because `filepath.Join(root, "")` is the root; php answers false, and spatie/ray's settings factory included
  what `file_exists('')` named. An empty path resolves to nothing now (`stdlib/ps/files/files.go`, a new overlay),
  and `is_writable('')` answers false. Settled by `phpx/testdata/functions/empty_path_test.php`
- **`$a[] =` into a slice a binding answered raised "cannot append".** `array_values(array_filter(...))` answers a Go
  slice, an array literal keeps it, and Laravel's `Kernel::appendMiddlewareToGroup` appends to it at boot.
  `phpxAppendSlice` (`runner/phpx_append.go`) turns the slice into the array php holds and stores it back through
  the target's base. Settled by `phpx/testdata/syntax/append_binding_slice_test.php`
- **`use function Ns\f;` was recorded in the class import table**, so a class whose short name matched the alias
  qualified to the function's name and was never declared. Pest's `Plugins/Version.php` writes `use function
  Pest\version;` beside `final class Version`, so the class became `Pest\version` and Pest stopped with
  `Class "Pest\Plugins\Version" does not exist`. `parser/parser.go` (an overlay) and `parser/phpx_usegroup.go` keep
  a `funcImports` table apart from the class imports, a grouped `use function` item keeps its kind, and
  `parser/phpx_qualify.go` reads it for a call. Settled by `phpx/testdata/syntax/use_function_test.php` (php's
  output) and `parser/phpx_usegroup_test.go`
- **`debug_backtrace()` gave every frame no file and no line**, so Pest's `Support\Backtrace` raised `Backtrace not
  found.` A frame now records its call site when it is pushed (`runner/frames.go` and `runner/scope.go`, overlays;
  `runner/phpx_spl.go`), and the file is a scope field beside `__FILE__` so a call pays a field read and not a map
  lookup. Each entry carries the file and line php carries. Settled by
  `phpx/testdata/functions/debug_backtrace_site.phpt`. Pest starts past it and stops at `TestCaseFactory`'s
  `eval`, which is on the won't-build table
- **`sqliteCreateFunction` on `:memory:` reached no connection.** A `:memory:` DSN gives each pooled connection its
  own database, the driver applies a function only to connections opened after the registration, and the pool was
  not reopened for memory because closing it lost the rows. `stdlib/px/phpx/pdo.go` names the database in
  shared-cache mode and holds it open with a keeper connection, and the pool runs one connection as php's PDO does,
  so a reopen keeps the rows and the function reaches them. Settled by `phpx/testdata/pdo/udf_memory_test.php` and
  `TestPDOMemoryKeepsDataAcrossReopen`
- **`mb_ereg`, `mb_eregi` and `mb_regex_encoding` are bound over Go's `regexp`.** urlhub registers `mb_ereg` as
  its sqlite `REGEXP` function; the two `KeyGeneratorServiceTest` queries that answered `call to undefined
  function App\Providers\mb_ereg()` now match, and `phpx/testdata/functions/mb_ereg_test.php` settles php's
  answers for the ASCII patterns. Limit: Oniguruma's backreferences and look-around are not Go regexp syntax and
  answer false, and an unknown encoding answers false where php raises `ValueError`
- **`extension_loaded('xml')` answers true through the bound `utf8_encode`**, the step phpunit 10.5.66's launcher
  takes before it reads `--prepend` with `getopt()`, which is unbound and is the next wall
- **the apps' own suites are qualified per project** in [phpx/docs/TESTING.md](phpx/docs/TESTING.md): urlhub's `tests/Unit`
  166 tests and 330 assertions give 134 passing, 6 errors and 26 failures, and `tests/Feature` 191 tests and 541
  assertions give 170 passing, 11 errors and 10 failures; erpsaas's Pest suite runs all 48 tests, each stopping at
  the app's `NumberFormatter` (intl); relaticle stops on `php_user_filter`, akaunting on a stack overflow, and
  project-management on `getopt()`. The app list stays at five
- **`go get ./...` changed no dependency**

## 2026-11-27 - a memo for the magic methods, an OOP benchmark, and phpunit's own configuration

- **A magic-method miss was rescanned on every access.** `lookupPHPMethod` falls back to a scan of every method with
  `strings.EqualFold`, and the fork asks for the same name on every property read, write and instance:
  `__phpx_set_name` on each `$this->x = ...`, `__destruct` on each `new`. `runner/phpx_methods.go` answers it once
  per class and spelling on the Runtime, and `phpx_destruct.go`, `phpx_hooks.go`, `phpx_magiccall.go` and
  `phpx_magicprop.go` read it. `lookupPHPMethod` was 11.5% of a 300,000-iteration profile; the paired measurement is
  in the entry below. The types are declared in `phpx_methods_stub.go` for the untagged build, which carries the
  field and never fills it
- **`phpx/bench/oop/` is the comparison benchmark the standing prompt asks for**: one app in the OOP baseline and a
  flat control that prints the same lines, run under php, upstream phpscript and phpx, with `run.sh` taking the
  measurement lock and pinning one CPU. phpscript stops at the parse of a typed trait property, so only phpx runs the
  OOP app; on the control phpx is 21% over upstream and 38% over php. Memoised lookup: 210.9 ms to 190.0 ms on the
  OOP app (0.901 ± 0.003 in warm alternating blocks), unchanged on the control. The numbers and the profile reading
  are in [phpx/bench/oop/README.md](phpx/bench/oop/README.md)
- **phpunit runs a suite through its `phpunit.xml`.** `DOMDocument::loadXML`, `DOMXPath` and the writable
  `preserveWhiteSpace` property were bound with the DOM subset, and `phpx/testdata/phpunit` now proves the loader:
  `./compare.sh phpx --config` runs the whole directory through the file and prints exactly what php prints, 60 tests
  and 173 assertions. The fixture had two files declaring `Base`, which php refuses in one process, so the abstract
  class in `AssertionsTest.php` is `ShapeBase` now. `ACCEPTANCE.md` and `phpx/docs/TESTING.md` no longer rank the loader
  as a wall; the app suites still pass `--no-configuration` until they are re-measured against it
- **upstream had nothing new to follow.** `upstream/main` is `30e1dce7`, which the 2026-11-26 follow already
  absorbed; no migration step changed, so no follow ran
- **`go get ./...` changed no dependency**
- **an unfinished build cache waits on a branch.** An earlier run left an on-disk AST cache uncommitted
  (`internal/buildcache`, `model/astcodec`, `runner/buildcache.go`). It is outside the fork's scope, and a follow
  would drop every file of it while leaving the seams that call them, so it is parked on `wip/build-cache` rather
  than landed

## 2026-11-26 - the caller's name, the mail document, and a whole feature suite

- **`debug_backtrace()` named no function**, so every frame answered `''` for `function`. Laravel's
  `Model::belongsTo()` guesses a foreign key as `Str::snake($caller['function']).'_id'`, and an empty name made
  `Visit::url()` answer `_id`: every factory-created visit inserted a column the table does not have, which is 16
  of the 23 errors urlhub's Feature suite reported. A frame now carries the function or method it runs
  (`{closure}` for a closure) and the file body is left out, as php leaves it out of the trace. Settled by
  `phpx/testdata/functions/debug_backtrace.phpt`, whose expected output is php 8.4's
- **`new DOMDocument('1.0', 'UTF-8')` answered an arity error**, because the bound constructor took no arguments.
  Laravel's mail renderer builds the document that way, so a password-reset notification ended the request.
  The constructor takes php's two parameters and answers `ArgumentCountError` at the third. Settled by
  `phpx/testdata/classes/dom_document.phpt`. The renderer's next call is `new DOMXPath(...)`, which is the
  configuration-loader wall `phpx/docs/TESTING.md` already ranks first
- **`is_a()` answered false for a class-name string it had not loaded**, where php autoloads the name. Livewire's
  `#[Computed]` discovery asks `is_a($attribute, Attribute::class, true)`, so `$this->visibleColumns` was an
  unknown property on every PowerGrid table: 8 of urlhub's Feature failures. Settled by
  `phpx/testdata/classes/is_a_autoload_test.php`
- **`call_user_func([self::class, 'method'])` built a fresh empty instance** instead of running on the calling
  one, and `is_callable()` answered true for a non-static pair php refuses. CarbonPeriod keeps its filters as
  class-name arrays and reads `$this->options` in one of them, so urlhub's charts answered
  `Unknown getter 'options'`. A callable now resolves in the scope it is named from, for `call_user_func`,
  `array_map` and `usort` alike. Settled by `phpx/testdata/functions/call_user_func_scope.phpt`
- **`property_exists()` answered false for a class name**, where php reads the class's declarations, the static
  ones among them, and autoloads the name. Livewire's `Synthesizer::getKey()` asks
  `property_exists(static::class, 'key')`, so a component holding an array stopped with "You need to define static
  $key property". Settled by `phpx/testdata/functions/property_exists_class.phpt`
- **`ReflectionClass::isUninitializedLazyObject()` was unbound**, and php 8.4 has it on `ReflectionClass`;
  Livewire's `IsLazy` asks it of every model it hydrates. No object this runtime builds is a lazy object, so the
  method answers false, php's answer for an ordinary object. Settled by
  `phpx/testdata/classes/reflection_lazy_object.phpt`
- **urlhub's Feature suite runs as a suite**: 191 tests and 500 assertions on the dev install with
  `--no-configuration`, 162 passing, 22 failing and 7 erroring, where the first run of the tree passed 143.
  `AboutPageTest` passes 16 of 16 and `ForgotPasswordTest` reaches the mail renderer. The in-memory sqlite wall the
  morning's run hit — `cannot VACUUM from within a transaction`, `table "migrations" already exists`, 14 of its 21
  errors — does not reproduce on the tree after these fixes. What remains is named in `phpx/docs/TESTING.md#open`: `$errors` nil in a Livewire blade (`call getBag on nil`, 5
  errors), `route('link_detail', ...)` with its required parameter missing (2 errors), the late
  `sqliteCreateFunction` (10 `REGEXP` queries), a nil request in Livewire's table renderer (7), `DOMXPath`
  (phpunit's configuration and laravel's mail), the intl formatter (1), php's parsing of the dashboard's date
  string (2), and the unbound GD extension (1)
- `go test ./...` and `go test -tags phpx ./...` pass, and the fork's fixture job passes 219 of 219 plus the 327
  upstream fixtures, with the six fixtures above added

## 2026-11-26 - the validation path, a passing app test, and five apps answering php

- **`count($array, COUNT_RECURSIVE)` counted one level.** laravel's `MessageBag::count()` is
  `count($messages, COUNT_RECURSIVE) - count($messages)`, so a bag with messages counted 0, `isEmpty()` answered
  true and every validator rule passed: urlhub's registration endpoint inserted users with no name and no
  password. `stdlib/px/phpx/spl.go` now counts every element at every depth, descending arrays and Go collections
  and never an object. Settled by `phpx/testdata/functions/count_recursive.phpt` and
  `TestCountRecursive`
- **a fresh `RecursiveIteratorIterator` answered `valid()` false**, because the prelude filled its list in
  `rewind()` alone where php walks the tree on first access. urlhub's `HelperServiceProvider` loops
  `while ($rit->valid())` and so required none of `app/Helpers/Global`; every page calling `settings()` answered
  500. `runner/phpx_prelude/spl.php` starts on the first `valid()`, `current()` or `key()`, forwards `isDot()` to
  the inner iterator, and `RecursiveDirectoryIterator` declares it. Settled by
  `phpx/testdata/classes/recursive_directory_iterator.phpt`
- **`include` of a missing file warns and answers false.** `runner/runner_load.go` threw
  `load "x.php": no such file or directory`, and carbon's `AbstractTranslator::resetMessages()` probes locale
  files with `@include`; akaunting's request died there and answers php's 302 now. `require` stays fatal and a
  parse error still ends the program. Settled by `phpx/testdata/syntax/include_missing.phpt`, the tagged helper in
  `runner/phpx_include.go` and `TestPhpxIncludeAnswersFalse`
- **`ftruncate()` is bound.** phpunit's run history truncates its cache file, and without the function a suite
  stopped after its first test in urlhub. Settled by `phpx/testdata/functions/ftruncate.phpt`
- **a caught Go error keeps its message, file and line.** `catchError` unwrapped a `*fs.PathError` to
  `syscall.Errno`, which lost php's message and the site, and `instanceof Throwable` answered false where
  `catch (Throwable)` took the same value. The site is noted on the error and on every cause it unwraps to, and
  `instanceof` agrees with the catch. Covered by `runner/phpx_errsite_test.go` and
  `runner/phpx_instanceof.go`
- **urlhub's `RegisterTest` passes 13 of 13**, 75 assertions, from 3 of 13 in the morning's run, and a `--cover`
  pass over it records 43 of 94 `app/` statements in the files the suite loaded (45.7%). Its unit service suite
  passes 5 of 19: nine errors are `no such function: REGEXP` (a `sqliteCreateFunction` registered after the
  connection opened on `:memory:`), five are `partialMock` and `eval`. Both walls are named in
  `phpx/docs/TESTING.md#open`
- **the five apps re-measured.** Every one parses every file and loads every class php loads. Four answer php's
  status: erpsaas, project-management and akaunting 302, urlhub 500 on the same missing dev-only debugbar class;
  relaticle answers 301 where php 8.4 cannot boot it. The app trees, the class counts and the statement counts are
  in `phpx/docs/TESTING.md`
- `go test ./...` and `go test -tags phpx ./...` pass, and the fork's fixture job passes 213 of 213, with the four
  fixtures above added. `phpx/docs/TESTING.md` is rewritten around the new numbers: per-app verdicts, what a pass means,
  the blockers that remain (phpunit's XML loader, late `sqliteCreateFunction`, `eval` for mocks), and what it means
  to integrate

## 2026-11-26 - reflection of the throwables, php's call errors, and a resumed tree

- the run began on an interrupted working tree: the changes below were present
  and uncommitted (a destructor witness cache, a pinned PDO transaction, a lazy
  closure literal, an `ArrayAccess` nested write, `openssl`, a DOM subset and
  `getrusage`), with no changelog and no fixtures. They were reviewed, one
  semantic regression was reverted, the missing fixtures were added, and the
  whole is one commit
- **the destructor keeps php's statement boundary.** The interrupted work
  deferred a frame's drops to its return; `destruct.phpt` did not pin a local
  dropped mid-body, so it passed. With the deferral `function f() { $d = new D;
  echo "a"; $d = null; echo "b"; }` printed `a b drop`, where php prints `a drop
  b`. The condition is back to a flush after every statement, and a new case 11
  in `destruct.phpt` settles it against php. The witness cache (a mark remembers
  the root that reached a candidate and the value it held) and the negative
  walk caches keep the flush cheap: urlhub's `RegisterTest` runs in 29.9s
  against 27.1s with the deferral, about 10% over 13 tests
- **a built-in throwable reflects like php.** `Exception` and `Error` declare
  `message`, `string`, `code`, `file`, `line`, `trace`, `previous` in php's
  order and visibility, `$previous` is private, and `ErrorException` inherits
  the members through `extends` instead of redeclaring them, so its constructor
  chains to the parent's. `ReflectionClass('Error')` and
  `ReflectionClass('RuntimeException')` describe the hierarchy without a script
  extending it first; a child's `getProperties()` hides a parent's private
  names, as php does. `phpx/testdata/classes/throwable_reflection_test.php`
  settles it against php, and it cleared the wall that stopped 12 of urlhub's
  `RegisterTest` cases (`Property Exception::$trace does not exist`)
- **php's not-callable messages.** `$x()` on a value that is not callable now
  answers `Object of type W\Proxy is not callable`, `Array callback must have
  exactly two elements` and `Value of type int is not callable`; an object that
  declares only `__call` is not callable, while its methods still reach
  `__call`. `tests/runner/callable_test.go` names php's capital `Value`
- **named arguments resolve by the base name.** An unqualified call inside a
  namespace spells its own namespace, so `array_slice($a, 1, preserve_keys:
  true)` skipped the table and passed the boolean as `$length`; it answers
  `2,3,4` now. The gap also exposed that the interrupted defaults were never
  exercised in a namespace, which `phpx/testdata/classes/app_walls_oop_test.php`
  now does
- **the rest of the resumed tree**, each with the fixture or Go test that
  settles it: a nested write into an `ArrayAccess` object (`$config['a']['b'] =
  $v`), a closure literal built where the expression reaches it, an unresolved
  constant in a skipped branch, `isset($a, $b)` short-circuiting, `compact()`
  joined by `+`, a namespaced enum implementing `\UnitEnum`, `enum_exists()`,
  `ReflectionClass::isEnum()`, `ReflectionFunction::getClosureUsedVariables()`,
  `ReflectionProperty::isDefault()`, anonymous classes named by file and line,
  `new static::$classes[static::class]()`, `mb_strwidth()` with an encoding,
  `Random\Randomizer`, `getrusage()`, `$_SERVER['argv']` and `argc` on the CLI,
  and `exec('BEGIN')` pinning one PDO connection so `inTransaction()` follows
- **scope, reassessed.** `stdlib/px/phpx/openssl.go` and
  `stdlib/px/phpx/dom.go` bind surfaces the scope note called out of bounds.
  The argument is measured: three of five apps stopped on
  `openssl_cipher_iv_length()` and phpunit's XML configuration loader stopped on
  `DOMDocument`, and both are small surfaces over Go's crypto package and a
  hand-written HTML parser, not the host's extension.
  `README.phpx.md#scope`, `ACCEPTANCE.md` and `phpx/docs/TESTING.md` carry the
  decision and the superseded verdicts. The apps are to be re-measured; urlhub's
  PHPUnit suite now starts and runs 13 tests, 10 failing in its own code
- **the follow carries the seams.** Five upstream files are now in the overlay
  so the next follow keeps them: `cmd/phpscript/run/run.go` (the host-filesystem
  root), `runner/context.go` and `runner/context_superglobals.go` (the SAPI and
  `argv`), `runner/static.go` (php's not-callable message) and
  `tests/runner/callable_test.go`. `go get ./...` moved `golang.org/x/text` to a
  direct dependency. `go test ./...` and `go test -tags phpx ./...` pass, the
  upstream matrix passes 327 of 327, and the fork's fixtures pass with the new
  `throwable_reflection`, `app_walls_oop` and `pdo/begin` cases

## 2026-11-25 - testcov on the followed tree

- `phpx/bench/testcov/` run on the post-follow binary (533 fixtures, five
  measured runs per mode after one warm-up, best of five, container pinned to
  one core with `TESTCOV_CPUSET=1`): uncovered 3,315ms, atomic 3,348ms,
  count 3,356ms. Unpinned on the same four-core host the minima were 1,523,
  1,503 and 1,511ms. The suite is parse- and start-up-bound, so the recording
  mode stays under 1.5% and inside the host's noise; the mode separates on a
  compute-heavy loop, not here
- the benchmark prints all five times beside the best, warms the page cache
  before timing, and `run.sh` passes `TESTCOV_CPUSET` through to the compose
  service. A swapped-order run (`--covermode "count atomic"`) moved the slower
  sample to whichever mode ran second, which is the size of the order bias
- `profile: mode: atomic` and `mode: count`, 7,295 blocks each, 533/533
  fixtures passing under both

## 2026-11-25 - upstream 30e1dce7

- follow `30e1dce7`, 86 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 5 files dropped

## 2026-11-25 - a coverage mode you pick, and a name folded once

- `--covermode` selects what coverage records, named as go test names it: `count` counts every execution with
  an atomic increment, and `atomic` marks a line once with a compare-and-swap and leaves every later pass a
  load. The profile header names the mode that recorded it, the aggregator adds counts under `count` and
  unions marks under `atomic`, and the flag implies `--cover` like `--coverfile` does. phpx defaults to
  `atomic`; `count` stays available for a heat profile. `phpx/scripts/phpunit.sh` forwards the flag, and
  `phpx/testdata/packages/coverage.sh` takes `--covermode` and passes it through to the phpunit launcher
- a name lookup that missed its exact key scanned the table with `strings.EqualFold`. A `new Circle` in a loop
  scanned the whole host-constructor table every iteration, and `new` paid it: 22% of an OOP loop's cpu
  profile. Functions, classes, interfaces and host constructors now record a folded key at registration and
  resolve through exact then folded maps; a miss is one map access (`runner/runtime.go`,
  `runner/runtime_registry.go`)
- Go binding names fold consistently too: `foldGoName` lowercases and drops underscores, so `get_all`,
  `getAll` and `GetAll` name one method, and the exact/case/underscore ladder collapses to one comparison
  (`runner/dispatch_method.go`). A PHP variable stays exact and never passes through the fold
- `phpxOwned` folded the constant `Runtime\Go` namespace on every assignment; it is folded once and the check
  is a map access (`runner/phpx_named.go`). On a 22M-statement flat loop that was 16% of the profile
- counterbalanced on core 3, counterbalanced A B B A × 3, best of six: the flat loop went 6,947ms to
  4,601ms (-33.8%) and the OOP loop 9,716ms to 6,416ms (-34.0%). `CollectorHit` under `atomic` is 2.9ns,
  under `count` 7.0ns, both 0 allocations; a covered loop costs 1.4% over uncovered under `atomic` and 2.8%
  under `count`
- the same changes went to phpscript main (`a3280d42`, `db212703`, `30e1dce7`): the mode, the pointer-keyed
  statement table and the folded lookup tables. phpx keeps its own default and test expectations in the
  overlay (`phpx/testdata/patches/runner/coverage/`, `internal/flags/`, `cmd/phpscript/`), so a follow
  carries upstream's version and the fork's default stands
- `phpx/bench/testcov/` runs the coverage pipeline's fixture set in a container, once without coverage and
  once per mode, best of three. 533/533 pass: uncovered 2,792ms, atomic 2,687ms, count 2,714ms. The suite is
  parse- and start-up-bound, so the mode is inside the noise there; the coverage mode's cost shows on a
  compute-heavy loop, where the numbers above separate
- `go test ./...` and `go test -tags phpx ./...` pass; the fixture matrix passes 533/533 under both modes and
  writes a 7,295-block profile with the mode's header; splint reports nothing in the changed Go files

## 2026-11-25 - a coverage collector that marks a line, and the pipeline that runs it

- the collector marks a statement covered with a compare-and-swap instead of counting every execution
  (`runner/coverage`). A loop's later passes are an atomic load and no write, and the profile is go's set
  mode, 0 or 1 per line range; the aggregator and the fixture merge union the marks rather than adding counts
- the lookup under `Hit` was the remaining cost, at 15.9% of a covered run: the generic map hashed the
  statement's interface key on every executed statement. `stmtTable` keys the AST pointer (a concrete
  `uintptr`) in an open-addressed table and keeps the statement in the slot, so the AST stays alive and the
  allocation escapes; the table grows inside `Register`, never during a `Hit`
- counterbalanced on core 3 with `CGO_ENABLED=0` and `go1.27.4`, six samples a side: `BenchmarkCollectorHit`
  15.42n to 2.46n (-84.0%), `BenchmarkCollectorHitMany` 19.39n to 7.66n (-60.5%), `BenchmarkCollectorBlocks`
  2.457µ to 2.363µ (-3.8%). On a 22M-statement loop the covered run went 3.564s to 3.275s (-8.1%) and
  coverage overhead over the same binary's uncovered run went 15.6% to 3.1%; `Collector.Hit` fell from 15.9%
  to 2.0% of the cpu profile
- `atkins -f atkins.phpx.yml cover:phpx-test` passes: the matrix walks `phpx/testdata` without `patches/`,
  which is the overlay and holds fixture copies whose includes resolve against the real tree, not the copy.
  The job ran 533 fixtures green; the same set under `--cover` passes 533/533 and writes a 7,294-block set
  profile
- `go test ./...` and `go test -tags phpx ./...` pass; the covered set of the tests/fixtures profile is
  unchanged (4,947 blocks, 153 uncovered, 422 formerly counted blocks now marked 1); splint reports nothing
  in the changed Go files and vale grows no rule

## 2026-11-24 - an assignment as a prefix operator's operand

- `(int) $ch = $h`, `-$n = 3`, `@$s = "b"`, `clone $c = new X` and `yield $r => $chunk = new X` parse as php
  reads them: the prefix operator applies to the assignment, not to the operator's result. The parser read the
  assignment after the operator as a second statement or not at all, so the cast's write and the yield's chunk
  vanished silently. Symfony's `http-client` `CurlResponse` and `AsyncResponse` write it, and `intl`'s
  `EmojiTransliterator` caches `clone $c ??= ...`; every app carried the files
- `parser/phpxPrefixAssign` folds a trailing assignment onto the operand a prefix operator parsed, and the
  cast, unary, `@`, `clone` and `yield` paths call it (`parser/expr.go`, `parser/phpx_match.go`,
  `parser/phpx_generator.go`); the `??=` under `clone` reaches the same seam
- `phpx/testdata/syntax/assign_operand_test.php` settles the non-generator cases against php first, and
  `assign_operand_generator_test.php` the yield case; `go test -tags phpx ./parser -run TestAssignAsPrefixOperand`
  pins the parse and `go test -tags phpx ./tests/flatstack -run TestFlatstackRejectsGenerator` the engine's
  decline. A generator cannot be compiled, so `flatstack/engine/program_compiler.go` now declines it and the
  whole program falls back to the interpreter
- a limit stays: `phpx fmt` prints the lowered form (`__phpx_clone`, `__phpx_yield`) rather than the source
  spelling
- the five apps' framework and vendor trees now parse 100%: 35,669 of 35,669 files, up from 35,659, and every
  app's parse rate is 100%; the 10 files that failed on 2026-11-23 were the static property expression (fixed
  then), the assignment operand and the `??=` under `clone`
- 216 fork fixtures across the whole tree (one failure under `patches/`, which the pipeline skips and php fails
  too); the pipeline's per-area run is 206 of 206, `go test ./...` and `go test -tags phpx ./...` pass;
  `go get ./...` changed no dependency

## 2026-11-24 - a static property named by an expression

- `Class::${expr}` and `Class::$$name` name a static property at run time, as php does; the parser read the `$`
  as an empty variable name and built a `StaticProp` with no name, so `self::${$property}[$class]` read null and
  the write vanished. Symfony's `DebugClassLoader` writes it in five files, in every app, to record class aliases
  and final constants
- `model.StaticProp` gains `NameExpr`, the shape `model.PropAccess` already had; the `$` is the property sigil, so
  `$$name` names what `$name` holds and `$$$name` one level further, which `parser/phpx_staticname.go` reads and
  the formatter prints back
- the runtime resolves the name in every place a static property is read, written, appended through, compound
  assigned, incremented or unset (`runner_assign.go`, `phpx_unset.go`, `runner/expr/direct.go`); the bytecode
  engine declines the form, which keeps the atomic fallback
- `phpx/testdata/syntax/static_property_name.phpt` settles twelve cases against php first, `static` late binding
  through a child and a value base included; `go test -tags phpx ./parser -run TestStaticPropNamedByExpression`
  pins the parse and the untagged build still refuses it
- the untagged build refuses the form, as it refuses `new A::$b`: `parser/phpx_staticname_stub.go`
- a limit stays: `unset()` of a static property is accepted where php raises, and an undeclared one reads null;
  `phpx fmt` prints the `$cls::${...}` form as its intrinsic call, which predates this change
- 214 fork fixtures on the matrix (one failure under `patches/`, which the pipeline skips and php fails too),
  `go test ./...` and `go test -tags phpx ./...` pass; upstream is unchanged at `2a441959`, and `go get ./...`
  changed no dependency

## 2026-11-23 - the error renderer's highlighter, and a heredoc's embedded method call

- `highlight_file()`, `highlight_string()` and `show_source()` are bound in `stdlib/ps/core/phpx_highlight.go`.
  PHP's error page calls `highlight_file($file, true)` to show the failing source; the binding reproduces php
  8.4's `<pre><code>` output byte for byte, colour run for colour run, and answers a file it cannot read with
  false. Settled against php by `phpx/testdata/functions/highlight_test.php` and by comparing 80 vendor files
  byte for byte; `go test -tags phpx ./stdlib/ps/core -run TestPhpxHighlight` pins the core cases
- akaunting now answers a response: stage 9, HTTP 500, on `openssl_cipher_iv_length()`, the wall the other three
  apps meet. Before, the Symfony error renderer stopped the request at `highlight_file()`
- heredoc interpolation lost a `{$this->indent("y")}` silently. `phpxHeredoc` advanced the lexer past the literal
  before scanning it, and quoted the body as a literal, so the expression's own quotes ended the scan and the
  literal vanished. `scanInterpBody` reads the body directly (quotes literal, escapes as a double-quoted string
  except that `"` keeps its backslash), the new `tInterpHeredoc` token carries it to the parser, and a body that
  cannot be read leaves the position alone so the statement reports a parse error. The five `symfony/routing`
  files that failed on `{$this->indent(...)}` parse; `parser/interp_test.go` and an added case in
  `phpx/testdata/syntax/heredoc_test.php` pin it
- the consumer measurement reports the statements that ran in `app/`, in `vendor/laravel/framework/src/` and in
  all of `vendor/`, and the classes each runtime declared. `run.sh` resolves the binary before it enters an app
  directory, so the README's `bin/phpx` spelling works
- `WeakMap` named itself in an error where php names the key object; the prelude's message names the class now
- 327 upstream and 213 fork fixtures, `go test ./...` and `go test -tags phpx ./...` pass; the five apps load
  100% of the classes php 8.4 loads, and the report is `phpx/docs/TESTING.md`

## 2026-11-23 - the fork measured against the tree it followed

- `phpx/testdata/bench/upstream.sh` adds phpscript to the benchmark, built from `upstream/main` of the
  checkout when no binary is given. One workload, two programs, three runtimes, best of three
- flat.php: php 67 ms, phpscript 794 ms, phpx 1166 ms. oop.php: php 69 ms, phpx 1405 ms, phpscript
  refuses it at line 4 (`interface Shape`, `expected "(", got 3("name")`), which is the fork's reason
- the fork is 47% slower than phpscript on a program that uses none of its features. Two changes are
  measured here: copy on write 3% (1,130 ms at `1c0d6cb8`, before it, to 1,163 ms), the destructor 2%
  (1,141 ms before it). The rest of the gap is the overlay set the fork carried already
- the OOP program costs phpx 21% over its own flat program, php 3%; the engine declines `extends`, traits
  and now a destructor, so the 1.4 s has no bytecode path

## 2026-11-23 - the destructor, and akaunting registers all of php's routes

- `__destruct` is the lifecycle php has and upstream's design leaves out. Laravel's `Route::resource()`
  returns a `PendingResourceRegistration` whose destructor registers the routes, so a laravel app was
  missing every resource group: akaunting registered 282 routes where php registers 616
- the runtime keeps no reference count. `runner/phpx_destruct.go` remembers every instance whose class
  declares the method, notes a candidate wherever a reference can go (a statement whose value is
  discarded, an `unset()` of a name, an element or a property, a variable written over, a frame that
  returns) and destroys what a walk of every live root cannot
  reach, at the end of the statement that dropped it. What is still alive at the end is destroyed after
  the shutdown functions, in reverse creation order
- the seams: `runner/frames.go` for the frame stack, `helperNew` in `runner/helpers.go` for the instance,
  `execUnset` moved to `runner/phpx_unset.go`, and `setVar`/`helperSet` for a write over a name. The
  bytecode engine declines a program that declares a destructor, the atomic fallback the other fork
  features take
- `phpx/testdata/classes/destruct.phpt` settles nine cases against php first: unset, overwrite, a
  returning frame, a discarded statement value, an array element, a dropped array, an object held by
  another, an inherited destructor and `parent::__destruct()`. `go test -tags phpx ./runner/ -run
  TestPhpxDestruct` covers the interpreter and the engine's decline; the untagged build runs none
- cost: a program that declares no destructor pays a nil check per variable write (within noise:
  3M assignments 1735 ms before, 1740 ms after). One that holds a destructible instance while it loops
  pays a name comparison per write (3M assignments 1735 ms to 1875 ms, 8%). Akaunting's boot went 8.27 s
  to 8.82 s while registering 334 more routes
- akaunting now counts 616 routes, php's own 616, and reaches stage 8, the request; it stops in the
  Symfony error renderer, which calls `highlight_file()`, a standard function nothing binds yet. That is
  the next wall and it is in scope
- `go test ./...`, `go test -tags phpx ./...`, 327 upstream and 202 fork fixtures, the four framework
  shims and phpunit's nine files pass; `splint` reports nothing new in the files this touches

## 2026-11-23 - the fork's edits travel as overlays, and the suite is 3.3x faster

- the copy-on-write change is captured where a follow keeps it. Eight upstream files joined
  `phpx/testdata/patches/` (`model/array.go`, `model/array_test.go`, `modelutil/byref_test.go`,
  `runner/assign_container.go`, `stdlib/ps/core/arrays*.go`) and the seven the change already touched were
  refreshed with `phpx/scripts/overlay.sh capture`. A simulated follow (`git checkout upstream/main -- <files>`,
  `migrations/run.sh`, `go build ./...`) writes the change back and builds
- `internal/apidoc/godoc.json` was stale after the follow, missing 622 lines of the fork's registrations, which
  failed `go test -tags phpx ./...` in `scripts/list-apis`; regenerated with
  `go run -tags phpx ./scripts/list-apis --index`
- `memory_get_usage()` and `memory_get_peak_usage()` walked the whole live heap on every call, and PHPUnit's
  per-event telemetry snapshot calls both. A walk cheaper than 1 ms is exact on every read, which keeps a short
  script's figures and the memory fixtures right; an expensive one is reused for `max(100 ms, 32 x its cost)`.
  On the host the suite went 141.4 s to 59.7 s
- a function name that misses its exact spelling scanned the whole table with `strings.EqualFold`; the lowercased
  `funcsFold` index answers it. With the memory change the host went 141.4 s to 45.4 s
- a class description took its file from the first method, so a class with only properties reported no file, and
  its properties' attributes, doc comments and default values answered empty. `model.ClassDecl` now carries
  `Filename`. `ReflectionUnionType` is modelled, `ReflectionProperty::getDefaultValue()` is bound, and a
  Stringable written to a property declared string is stored as its string in both engines
- four tests fixed: `ConsoleCov8Test::testArgumentFromProperty`, `testBadProperties`, `testMapInput`, and
  `MonologCov3Test::testAttributeReflection`; console coverage 67.3% to 71.1%, all nine 81.1% to 82.3%
- `phpx/testdata/classes/attributes_on_properties.phpt` and `typed_property_string.phpt` settle the new answers
  against php first. `go test ./...`, `go test -tags phpx ./...`, 327 upstream and 201 fork fixtures pass, and
  `splint` reports nothing new
- measured on the nine-library PHPUnit suite in the throwaway image, one pinned CPU: php 20.5 s, phpx `7878770c`
  182.1 s, this tree **56.5 s, 3.22x**. The suite still runs 1,111 tests, with 93 failures and 23 errors, down
  from 97 and 23; the rest are the extension and design walls

## 2026-11-23 - upstream 2a441959

- follow `2a441959`, 82 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 files dropped

## 2026-11-23 - arrays copy on write, 1.33x faster on the suite

- an array copy is a copy on write, as php's is. `model.Array` holds a `shared` flag; `Clone` answers a second
  handle over one storage and every mutator calls `Split` first, which copies the storage and sets a separate
  handle on each nested array. The first write to either side is the only copy the pair pays. `modelutil.CopyArray`
  and `CopyValue` are that clone, where the earlier runtime deep-copied at every assignment from storage
- the write paths that write into an array a container holds split it on the way: `runner/assign_container.go` for a
  nested index or property write, `runner/phpx_value.go` (`phpxSplitBase`) for `unset`, a by-reference `foreach`
  and a builtin's in-place array argument, `runner/phpx_refs.go` for `$r = &$a['k']`, `runner/runner_assign.go` for
  a `list()` element, and the bytecode engine's `opVivifyIndex` and the interpreter's `__phpx_splitbase` match them
- `modelutil.ArrayWriteArg` names each builtin that writes an array argument in place (`sort` and the sort
  family, `array_push`/`pop`/`shift`/`unshift`/`splice`/`walk`/`multisort`, `shuffle`), and its call site resolves
  the container first, which makes `sort($q['k'])` write `$q` and leave the array `$q` holds a copy of unchanged.
  A builtin that builds a new array from another's values clones each array element with
  `modelutil.CopyArrayValue` (`array_merge`, `array_slice`, `array_filter`, `array_fill`,
  `array_reverse`, `array_chunk`, `array_column`, `array_combine`, `array_diff`), and `array_walk` splits the
  array it writes before the first element
- `phpx/testdata/arrays/copy_on_write.phpt` settles the top-level and nested copy, a by-reference loop, a reference
  to an element, a builtin that writes in place, a binding that builds a result, a `list()` element and both sides
  writing, against php on all three columns; `go test ./...`, `go test -tags phpx ./...`, the fixture matrix and
  `splint` pass
- measured on the nine-library PHPUnit suite (1,111 tests, 8,949 assertions, one pinned CPU, the throwaway image):
  phpx `1c0d6cb8` 245.5 s to 185.1 s with copy-on-write, **1.33x**, on the same 97 failures and 23 errors; against
  the interpreter's first measure in this harness (`de4f5501`, 436.7 s) the suite is 2.36x. A read-only copy of a
  2,000-element list is 0.103 s to 0.002 s over 3,000 iterations and a copy that takes a write is 0.225 s to 0.029 s.
  The report, the four arms and the profiles are in the run's artifacts

## 2026-11-23 - a PHPUnit run with coverage, profiled and 1.8x faster

- a PHPUnit run could not be profiled: `runOnce` called `os.Exit` for a script's `exit()`, so
  `--cpuprofile` wrote a 0-byte file and `--memprofile` wrote nothing. The exit error now reaches
  `main`, which exits after `RunWith` stopped the CPU profile and wrote the heap profile
- `ReflectionClass` rebuilt the whole class description on every construction, and PHPUnit builds one
  per test. The description is cached on the class pointer in `phpxDecls` and dropped when a
  registration merges members. Nine PHPUnit files, one per library: `PhpxReflectClass` held 50% of
  the samples before and none in the top 200 after; the 1,111-test suite went 477.7 s to 259.6 s with
  coverage, and one `Psr7Test` run allocated 1,596 MB before and 511 MB after
- the coverage collector charges a statement with an atomic increment instead of a mutex; on a
  20M-statement loop its overhead is 5.0% where it was 7.1%
- `Array.Set` writes a map key once and reads the length, instead of looking the key up first
- the memory walk dedups visited arrays and objects in two typed maps, so it hashes a pointer and not
  an interface; the walk is 46% of the full suite through `memory_get_usage()`. The heap benchmark
  went 74.3 s to 66.2 s and the suite 274.6 s to 259.6 s
- the profile fix, the collector, `Array.Set` and the visited set are shared with upstream:
  titpetric/phpscript#220. `go test ./...`, `go test -tags phpx ./...`, the fixture matrix, `splint`
  and the profile checks pass

## 2026-11-21 - keywords without regard to case, and the app re-measure

- php reads its keywords without regard to case and the parser compared them exactly, so akaunting's
  `Use App\Traits\Documents;` and `Use Documents;` were an expression and a parse error. `isKw`, the statement
  dispatcher, the prefix-expression switch, `::class`, `qualify`'s `self`/`static`/`parent` and the enum
  rewriter compare folded; `import` and `func` stay exact, since they are phpscript's own and not php's.
  `parser/phpx_keywords_test.go` and `phpx/testdata/syntax/keyword_case_test.php` (settled against php) pin it
- the five consumer tests re-measured on 2026-11-21 against `php 8.4.27`; `phpx/docs/TESTING.md` carries the numbers.
  akaunting's `app/` parses 1,086 of 1,086 and loads 1,085 of 1,085 classes (up from 1,072 of 1,076), and every
  app now loads every class php loads plus 21 that php 8.4 refuses. Parse failures stand at 15 files in four
  causes, all traced; boot and first request are unchanged
- the akaunting route gap (279 of php's 613) is traced: `Route::resource()` returns a
  `PendingResourceRegistration` that registers in `__destruct`, and phpx compiles no destructor, so its 52
  resource groups register nothing. It is a design decision, not a syntax gap, and it is recorded in
  `phpx/docs/TESTING.md` with the workaround
- `go test ./...`, `go test -tags phpx ./...` and the fixture matrix pass; one overlay-only fixture
  (`phpx/testdata/patches/tests/fixtures/namespaces/instanceof_namespace.phpt`) fails when run from its
  patches copy because its `instanceofns/lib.php` support file stays in the upstream tree

## 2026-11-21 - upstream 19cb9483

- follow `19cb9483`; upstream's tree moved from `23e4cc64` to `19cb9483`, eleven commits, and the
  history counts 79 because a follow commits the tree and not upstream's commits as ancestors
- `migrations/run.sh` wrote the generated tree again, 3 files dropped: `stdlib/ps/database/sqlx.go`,
  its test, and `tests/fixtures/runtime/global_binding.phpt`
- upstream dropped `github.com/jmoiron/sqlx` (`e880276b`, database/sql and pdo). The fork's PHP PDO
  binding was its last importer: `stdlib/px/phpx/pdo.go` now holds `*sql.DB` and `*sql.Tx`, and
  `phpxRebind` numbers `?` placeholders `$1`, `$2` for pgx while sqlite and mysql keep `?`. The
  server-version read is a `QueryRowContext`, and a transaction is `BeginTx`.
  `go test -tags phpx ./stdlib/px/phpx` and `phpx test --matrix ./phpx/testdata/pdo/...` pass
- the 84 overlays were merged three ways (base `23e4cc64`, ours the fork's copy, theirs `19cb9483`):
  56 merged clean, 16 were resolved by hand, the rest upstream had not touched. Upstream's two
  parser fixes (a top-level statement in a namespaced file, `{$...}` keeping the file's go imports)
  and its prose pass are absorbed; the fork keeps its own seams, and `lintExtends` stays deleted
  because `extends` inherits here while upstream still reports it as a no-op
- generated: `internal/apidoc/godoc.json`, `docs/reference/extensions/implemented-apis.md` (2,339
  lines across upstream's `Runtime\Go` areas) and `docs/reference/README.md`
- `ACCEPTANCE.md` retires five items that sat under "discovered, not implemented" after they landed:
  a function declared inside a top-level `if`, `foreach` destructuring, class redeclaration,
  `class_implements()`, and the `(string)` cast of an object with no `__toString`; each is a box now,
  with the fixture that settles it
- `go get ./...` marks `golang.org/x/text` direct again, as upstream's follow had marked it indirect
- `go test ./...` and `go test -tags phpx ./...` pass; `tests/fixtures/...` 327 of 327 and the fork's
  `phpx/testdata` folders 197 of 197 on all three runtimes
- not run: the atkins pipeline end to end, `lint-delta`, `vale`, the docker image, and the five
  consumer apps (not re-surveyed)

## 2026-11-18 - the rest of the fetch modes and the stream registries

- `fetchAll()` answers php's whole fetch-mode list: `FETCH_GROUP` (first column the key, a list of the remaining
  rows), `FETCH_UNIQUE` (first column the key, the last row winning), `FETCH_FUNC` (the callback receives each
  row's values), `FETCH_NAMED` (a duplicated column name collects under a list) and `FETCH_KEY_PAIR`; `fetch()`
  ignores the grouping flags as php does and answers a key-pair row
- `FETCH_CLASS` now fills the row's properties and then runs the class's constructor, which is php's order, and
  `setFetchMode()` keeps the arguments of `FETCH_CLASS`, `FETCH_COLUMN` and `FETCH_INTO`; the modes php refuses
  raise php's error (`No fetch class specified`, `No fetch-into object specified.`, the `FETCH_KEY_PAIR` column
  count and the `FETCH_FUNC` argument count), and the SQLSTATE message drops the `0` code php drops
- `phpx/testdata/pdo/fetchmodes_test.php` settles every mode and error against php; `rowCount()` on a select is
  reset to 0; `go test -tags phpx ./stdlib/px/phpx` covers grouping, unique keys and the named shape
- `stream_filter_register()` and `stream_wrapper_register()`/`unregister()`/`restore()` are bound as php's
  per-runtime registries: a name is recorded once, an empty or unknown argument answers php's ValueError and
  TypeError, and `stream_get_filters()`/`stream_get_wrappers()` report the registered names beside the built-ins.
  `phpx/testdata/streams/filters_test.php` is settled against php. Appending a filter or opening a registered
  wrapper is not wired, which is recorded in `phpx/docs/TESTING.md`
- `ReflectionReference::fromArrayElement()` answers null for an element that exists, the value-only case php
  answers too; sentry's data filter calls it on akaunting's boot path
- akaunting re-measured: class load 0 -> 1,072 of 1,076 (the four `Documents` files still fail to parse), boot
  stage 1 -> 9 (HTTP 500 vs php's 302, `openssl_cipher_iv_length()`), `app/` statements 0 -> 236 of 3,270. php
  registers 613 routes where phpx registers 279, the next open difference inside the framework
- `go test ./...` and `go test -tags phpx ./...` pass; `tests/fixtures/...` 326 of 326 on all three runtimes; the
  fork fixtures pass every folder (197); introspection regenerated
  (`docs/reference/extensions/implemented-apis.md`, `internal/apidoc/godoc.json`)
- not run: the atkins pipeline end to end, `lint-delta` and `vale`; the five apps other than akaunting were not
  re-surveyed, so their rows in `phpx/docs/TESTING.md` stay the 2026-11-18 PDO run's

## 2026-11-18 - the PDO binding

- `stdlib/px/phpx/pdo.go`, `pdo_statement.go`, `pdo_consts.go` and `pdo_error.go` bind `PDO`, `PDOStatement` and `PDOException` over `database/sql`: sqlite through a private `modernc.org/sqlite` driver (`sql.OpenDB`, no name in the global driver table), mysql and pgsql through the keyword DSN each speaks, and the 103 PDO constants through a host constant registry in `runner/phpx_hostparent.go` because the class table is cleared between programs and `new PDO` is the Go constructor
- it answers what Laravel's `Illuminate\Database` calls: `new PDO(dsn, user, pass, options)`, `prepare`, `bindValue`, `execute`, `query`, `fetch`/`fetchAll` in every mode the vendor tree uses, `setFetchMode`, `rowCount`/`columnCount`, `lastInsertId`, transactions, `exec` with savepoints, `quote`, `getAttribute(ATTR_DRIVER_NAME/SERVER_VERSION)`, and `sqliteCreateFunction` (urlhub registers a `REGEXP`)
- `PDOException extends RuntimeException` in the fork's throwable table, with php's SQLSTATE message and the three-part `errorInfo`; sqlite's result codes are read off modernc's message
- four fixtures settled against php in `phpx/testdata/pdo/` (basics, errors, transactions, an sqlite UDF on a temp file) pass all three runtimes; `go test -tags phpx ./stdlib/px/phpx` covers the DSN, placeholder, fetch-mode and error-mapping halves
- the five apps re-booted: urlhub 4 -> 9 (HTTP 500, the status php answers) and project-management 4 -> 9 (HTTP 500 vs php 302, `openssl_cipher_iv_length`); erpsaas unchanged; relaticle 9 (301); akaunting 1. PDO no longer stops an app; the next wall is openssl on three of the five
- limits recorded in `phpx/docs/TESTING.md`: rows are read at execute and kept on the statement, `FETCH_GROUP`/`FETCH_UNIQUE`/`FETCH_FUNC`/`bindColumn` are not implemented, `bindParam` stores the value it was given, `getColumnMeta` answers name and type, and an in-memory sqlite database keeps no function registered after its connection opened
- `go get ./...` moves `golang.org/x/text` to a direct requirement, which the phpx mbstring files import
- not run: the atkins pipeline end to end and `lint-delta`; `test:phpx:fixtures` passes every folder, and the pre-existing lint-delta counts are unchanged by this change

## 2026-11-17 - per-app verdicts in the testing report

- `phpx/docs/TESTING.md` gains a table per app (relaticle, erpsaas, project-management, urlhub, akaunting): the five consumer tests in order, what each returned, the first wall and whether the fork can move it, closed by a verdict
- the numbers are the 2026-11-17 run's; the five apps were not re-surveyed for this change
- not run: the atkins pipeline, `lint-delta` and `vale`; `splint ./...` reports nothing on `TESTING.md`

## 2026-11-17 - the ancestor's private slot

- a private property an ancestor declares keeps its own slot when a class declares the name again: `runner/phpx_properties.go` stores it under php's mangled key (`\0Class\0name`), `phpxBindProps` records each shadowed owner and its declaration, `phpxSeedShadow` writes the ancestor's default into a new object, and the read, write, compound, `unset`, `isset`, `foreach` and `get_object_vars()` seams redirect a body running as that ancestor; the approximation in `phpxMergeFields` (keeping the ancestor's default in the child's slot) is gone
- `phpx/testdata/classes/private_shadow_test.php` settled against php: two and three levels, reads and writes from each scope, a push, `get_object_vars`, `foreach`, `isset`, `unset`, `clone`, `json_encode` and the unpack of the ancestor's array; `go test -tags phpx ./runner/ -run TestPhpxSlotKey`
- a property redeclaration php refuses now raises php's fatal at hoist (`runner/phpx_inheritance.go`): narrowed visibility, static or readonly change, changed type, with the declaring class of the chain named in the message; `redeclare_visibility.phpt`, `redeclare_type.phpt` and `go test -tags phpx ./runner/ -run TestPhpxCheckRedeclared`
- restored the `phpx: true` mark on `tests/fixtures/syntax/assignment_as_value.phpt`, which the follow to `23e4cc6` dropped: the untagged `go test ./...` was red on it. The mark is in `phpx/testdata/patches/tests/fixtures/syntax/` now, so the next follow keeps it
- `tests/fixtures/...` 326 of 326 on all three runtimes; `phpx/testdata` 199 of 199 (the two fixtures under `phpx/testdata/patches/tests/fixtures/namespaces/` belong to the overlay tree, which `test:phpx:fixtures` skips); `go test` clean with and without the tag; the four framework launchers and brickmath print php's totals
- the `test:phpx:fixtures` job walks `phpx/testdata/*/` and every folder there, so it failed on `apps/`, `bench/` and the other folders that hold no fixture; it now skips a folder `find` finds no `.phpt` or `_test.php` in, and passes all 191 fixtures the loop covers
- not run: the atkins pipeline end to end, the five apps' survey. `phpx:overlay:capture` leaves no drift and `test:phpx:fixtures` passes; `fmt` stops at `mdox:fmt`, which calls `splint docs --markdown` and the installed splint spells it `--render markdown`; `lint-delta` fails at HEAD already under the installed splint (`pairing/unpaired` 14, `grouping/filename` 69) with the same counts before and after this change
- relaticle's boot re-run is unchanged: stage 9, HTTP 301, 519 of 3,431 `app/` statements
- next unchanged: PDO, then `stream_filter_register` for akaunting's class load

## 2026-11-17 - the five apps measured after the follow

- re-ran the five consumer tests with a fresh `-tags phpx` build (`phpx/testdata/apps/run.sh`): parse 19 failing files against 28 on 2026-11-05, class load 100% on four apps against 98.7%, boot unchanged
- class load: erpsaas 399 of 399, project-management 151 of 151, relaticle 679 of 679 (and 691 of 691 under phpx, 12 beyond php 8.4), urlhub 51 of 51; akaunting 0 of 1,076, still `stream_filter_register()` in its autoload files
- boot: relaticle 9 (HTTP 301) where php 8.4 stops at 4; urlhub and project-management 4 (`PDO::FETCH_OBJ`), erpsaas 9 (500, `openssl_cipher_iv_length`), akaunting 1. No app answers php's status
- parse: property hooks and `public(set)` in `symfony/http-foundation`/`http-kernel` and relaticle's `new readonly class` now pass; the 19 remaining are variable static property names (5), heredoc method interpolation (5), assignment as an operand (4), akaunting's `Documents` (4) and `??=` (1)
- `survey.sh` counted files and findings together: the lint summary's `Passing N, with W warnings` has a file count and a finding count, and the table read 2,705 files for relaticle's 655-file `tests/`. It now counts a file once, from the rows, so the parse table's `Files` is the tree's file count (relaticle `tests/` 655, its `symfony/` 1,615)
- `phpx/docs/TESTING.md` refreshed: verdict, the three tables, the fixture counts (326 upstream / 189 fork) and the benchmark paragraph that still said "not built"; `ACCEPTANCE.md`'s app box carries the new numbers
- not run: the atkins pipeline, `lint-delta`, the framework shims and the phpunit compare, unchanged since their last run
- next unchanged: PDO, then two real slots for a shadowed private property; `stream_filter_register` would unlock akaunting's class load

## 2026-11-17 - follow upstream 23e4cc6

- follow to upstream `23e4cc6` (68 commits: the go runtime namespace, go composite literals and pointer operators, typed literals, formatter template style)
- every one of the 83 overlays changed upstream; a three-way merge (base `6447d3a`, ours the overlay, theirs `23e4cc6`) absorbed the changes, and doc-comment conflicts keep the fork's longer form
- `model.Deref`, the fork's cell helper, collided with upstream's new `model.Deref` AST node; the helper is now `model.CellValue`
- `break`/`continue` printing keeps the fork's level syntax and now takes upstream's go-runtime terminator
- `tests/fixtures/...` 326 of 326 on all three runtimes; `phpx/testdata` fixtures 189 of 189; `go test -tags phpx ./...` clean; regenerated `godoc.json`, `implemented-apis.md`, `go-imports.md` and the reference README
- not run: vale, splint, `lint-delta` and the five apps; the input asks to skip the language linters
- next unchanged: PDO, then two real slots for a shadowed private property

## 2026-11-15 - comparison benchmark

- upstream still at `6447d3a`, no follow
- added `phpx/testdata/bench/` (`flat.php`, `oop.php`, `run.sh`, README): same workload with and without inheritance, traits, abstract; output matches php. phpx 1171 ms flat, 1425 ms OOP (+22%); php 68 and 72 ms
- not run: the matrix, the pipeline, the five apps
- next unchanged: PDO, then two real slots for a shadowed private property; the engine declining `extends` is the benchmark's lever

## 2026-11-14 - dependencies, boot.php names the 500

- upstream still at `6447d3a`, no follow
- `go get -u ./...` (templ, pgx, pflag, x/crypto, x/image, x/sync, x/sys, x/term, x/text, libc, sqlite); `go build` and `go test -tags phpx ./...` clean
- `phpx/testdata/apps/boot.php` prints the response's exception (`9a`) when the status is 500 or over, so the next wall shows without a patched copy
- not run: the fixture matrix, the atkins pipeline, `lint-delta`, the five apps
- next unchanged: PDO, then two real slots for a shadowed private property (needs a slot redirect at the property read in `runner/helpers.go` and the three writes in `runner/runner_assign.go`, plus compound, indexed, isset and unset paths; the approximation in `phpxMergeFields` stays until then)

## 2026-11-13 - follow upstream 6447d3a, erpsaas's 500 named

- follow to upstream `6447d3a` (2 commits: release scripts, vale pass over shell scripts); `follow.sh` clean, 83 overlays copied, `test:introspection` regenerated `godoc.json` and two reference pages
- `go test -tags phpx ./...` clean; matrix `tests/fixtures/...` 309 of 309 on all three columns; not run: the atkins pipeline, `lint-delta`
- erpsaas's 500 is `call to undefined function Illuminate\Encryption\openssl_cipher_iv_length()` (the response's exception, printed with a patched copy of `boot.php`). openssl is an extension, so under the scope check it is out of scope: the app cannot reach a 302 without it, and no OOP fix changes that. `phpx/docs/TESTING.md` row updated
- next: PDO (`PDO::FETCH_*` and a sqlite driver; the one extension the fork may bind), then two real slots for a shadowed private property. `boot.php` should print the response's exception on a non-2xx so the next wall shows without a patched copy

## 2026-11-12 - upstream 6447d3a

- follow `6447d3a`, 56 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 files dropped

## 2026-11-12 - follow upstream fc26e38, relaticle reaches a response

- follow to upstream `fc26e38` (4 commits: prose rules and generated docs, one test fix); `follow.sh` clean, 83 overlays copied, `go test -tags phpx ./...` clean after `test:introspection` regenerated `godoc.json` and two reference pages
- an untyped child redeclaration with no default (`protected $aliases;`) no longer nulls the ancestor's private array default (`phpxMergeFields`). This is an approximation of php's two slots: child code reads `[]` where php reads null. Laravel's console `Command` boots through it
- `new readonly class(...) {}` parses (`parser/expr.go`, overlaid) and sets `ClassDecl.Readonly`
- a call `config()` in a file with `use Pkg\Config;` named the class: `qualify` retries an alias case-insensitively, right for a class and wrong for a function. `parser/phpx_qualify.go` `qualifyCall` reads function aliases in exact spelling; the call sites in `parser/expr.go` (overlaid) use it
- apps (`boot.sh`): relaticle reaches stage 9 (HTTP 301, 519 of 3,431 `app/` statements) where php 8.4 itself fatals on a trait property composition; erpsaas 500 vs 302; urlhub and project-management stop at PDO; akaunting at `stream_filter_register`
- matrix `tests/fixtures/...` plus `phpx/testdata/classes/...` 376 of 376 on all three columns; not run: the atkins pipeline, `lint-delta`
- next: erpsaas's 500, then PDO (`PDO::FETCH_*` and a sqlite driver), then two real slots for a shadowed private property

## 2026-11-11 - upstream fc26e38

- follow `fc26e38`, 54 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 files dropped

## 2026-11-11 - spread of a Go collection, relaticle's real wall named

- no upstream movement: `upstream/main` is still `747a625`
- `[...$x]` and `f(...$x)` accept the Go slice or string-keyed map a binding returns (`runner/expr/phpx_spread_go.go`, `goPairs`; a map spreads in key order, since Go keeps none). Unit test `TestGoPairs`
- relaticle's `Only arrays and Traversables can be unpacked` was not a Traversable: it is `...$this->aliases` in `symfony/console` `Command::__construct` reading `null`. `Illuminate\Console\Command` redeclares `protected $aliases;` (null) over the parent's `private array $aliases = []`, and the fork keeps one slot per property name, so the child's null replaces the parent's default. php keeps two. This is the "private property of an ancestor shares the slot" limit, and Laravel's every console command reaches it. Repro: `class P { private array $a = []; function f() { return [...$this->a]; } } class C extends P { protected $a; }`
- next: two slots for a shadowed private property (mangle the ancestor's key by declaring class in the read, write, unset and iteration seams of `runner/phpx_properties.go` and the overlaid `helpers.go`, `runner_assign.go`), then PDO, then erpsaas's 500

## 2026-11-10 - DatePeriod, date ordering, erpsaas reaches a response

- no upstream movement: `upstream/main` is still `747a625`
- `DatePeriod` is a PHP class in the `runner/phpx_prelude/spl.php` prelude (end date, recurrences, `EXCLUDE_START_DATE`, `INCLUDE_END_DATE`, `getStartDate`/`getEndDate`/`getDateInterval`/`getRecurrences`), registered in `phpx_prelude.go`. `phpx/testdata/classes/dateperiod_test.php` is settled against php. Carbon's `DatePeriodBase extends DatePeriod` now resolves
- date ordering was a bug: `$a < $b` on two `DateTime`/`DateTimeImmutable` compared the empty strings of two host values and answered false for `<`, `>` and true for `==`. `internal/phpval/compare.go` (overlay) asks a host value to order itself (`hostComparer`, `phpx_compare.go`); `DateTimeImmutable.PhpxCompare` compares the moments
- `PHP_MAXPATHLEN` is bound
- apps run (`boot.sh`, prod trees): erpsaas passed boot and reaches `GET /` with a 500 where php answers 302 (was: stops at `DatePeriod`); urlhub is next stopped by PDO (`PDO::FETCH_OBJ`), as project-management is; akaunting by `stream_filter_register`; relaticle by argument unpacking of a non-array Traversable (`Only arrays and Traversables can be unpacked`)
- matrix `tests/fixtures/...` 309 of 309; `phpx test ./phpx/testdata/classes` 64 of 64; not run: the atkins pipeline, `lint-delta`. Next: PDO (`PDO::FETCH_*` and a sqlite driver), then the spread of a Traversable, then erpsaas's 500

## 2026-11-09 - follow upstream 747a625, `model` splits into `model` and `modelutil`

- follow to upstream `747a625` (3 commits: `feof`, a recursive list sweep that leaves `testdata` out, and the vale pass that moved the helpers of `model` into a new `modelutil` package and added `model.Valid`)
- `follow.sh` stopped at the build: `model.ToArray`, `CopyValue`, `UnwrapParenthesized`, `ByRefArg`, `IsCollection`, `CheckInterfaceContracts`, the `Go*` helpers and `GoNamespace` now live in `modelutil`. 51 overlays merged clean with `git merge-file` (base `2432830`), nine took a hand: `parser/{expr,parser,parser_test}.go`, `lint/lint.go`, `runner/{runner,runner_assign}.go`, `runner/expr/direct.go`, `flatstack/engine/program_compiler.go` and `tests/bindings_test.go` kept the fork's side of each conflict
- `model/{copy,byref,copy_test}.go` overlays moved to `phpx/testdata/patches/modelutil/`. `model/phpx_interfaces.go` moved to `modelutil/phpx_interfaces.go`, because `contractOf` and `interfaceIndex` went with the package. Every fork-owned file that read a moved name was rewritten to `modelutil.`
- `go test -tags phpx ./...` clean after `test:introspection` regenerated `godoc.json`; matrix `tests/fixtures/...` 309 of 309 on flatstack, the interpreter and php; phpunit `compare.sh` same as php on the six files
- not run: the atkins pipeline, `lint-delta`

## 2026-11-08 - follow upstream 2432830, php://memory is upstream's

- follow to upstream `2432830` (3 commits: `php://memory` and `php://temp` as a `memoryStream` wrapper, modes, `stream_get_contents` on a pipe)
- `follow.sh` stopped at the build: `Wrapper` gained a `mode` argument and upstream registers `memory` and `temp` itself. `stdlib/ps/files/phpx_wrappers.go` keeps only `stdout` and `stderr` and drops its scratch-file memory and its `phpxStreamContents`; `rememberStream` also tracks `*memoryStream`, so `stream_get_meta_data` still answers for it
- `stdlib/ps/files/{stream,read,write,csv_test}.go` overlays rebuilt on upstream (`git merge-file`, base `6904f62`); `stream.go` takes upstream's `stream_get_contents` and re-adds `pathinfo`, `stream_get_meta_data`, the `data:` URI, the fopen warning. `file_put_contents("php://...")` is upstream's again
- `go test -tags phpx ./...` clean after `test:introspection` regenerated `godoc.json`; matrix `tests/fixtures/...` 308 of 308; phpunit `compare.sh` same as php
- not run: the atkins pipeline, `lint-delta`, the apps run. Next: `phpx/testdata/apps/run.sh` against the new tip, then `DatePeriod` and PDO

## 2026-11-07 - follow upstream 6904f62, the operator PR landed

- follow to upstream `6904f62` (14 commits: phpscript#211 merged as `model.Coalesce` and `<=>`/`and`/`or`/`xor` binary ops, Go-package imports (`import "net/http"`), division and modulo by zero throw, `compareObjects` and array-vs-bool comparison in `phpval.Compare`)
- `follow.sh` stopped at the build: eleven whole-file overlays were stale. Rebased with `git merge-file` (base `dce927b`): ten merged clean, `flatstack/engine/vm.go`, `stdlib/imports.go` and `parser/lexer.go` took upstream's with the fork's line re-added (`stdlib/px/phpx` import, `?->` token); `runner/runner_assign.go` was rebuilt from upstream's new `assignValue`/`assignIndex`/`assignProp` split with the fork's seams (ref assign, copy-on-read, hooks, magic set, property access, indirect write, string offset, ArrayAccess) re-applied; `runner/expr/direct.go` took upstream's `markCall` fallback for non-variable assignment and kept the slot sync
- retired as the changelog below promised: `parser/phpx_coalesce.go`, `phpx_spaceship.go` (+ tests), `stdlib/px/phpx/spaceship.go`, the `xor` registration, `phpxParseLogical`, and the `parser/expr.go` seams. `phpxTemps` moved to `phpx_nullsafe.go`, its remaining user besides destructuring
- `internal/phpval/compare.go` is now upstream's plus one seam: an instance with `__toString` compares as its string against a string (`tostring.phpt` pinned it; upstream returns 1)
- `go test -tags phpx ./...` clean; matrix `tests/fixtures/...` 307 of 307; `phpx/testdata/...` all pass; phpunit `compare.sh` identical to php on the six files
- not run: the atkins pipeline, `lint-delta`, the apps run. Next: the fork's `phpx/testdata/{functions,syntax}` coalesce/spaceship/word fixtures overlap upstream's three; they stay while they cover `fn`, `print` and `global`

## 2026-11-07 - upstream PR for `??`, `??=`, `<=>`, `and`, `or`, `xor`

- opened [phpscript#211](https://github.com/titpetric/phpscript/pull/211), `phpx: null coalescing, spaceship and word operators`: the fork's parser lowering (`parser/phpx_coalesce.go`, `phpx_spaceship.go`, `phpx_logical.go`) ported as nodes: `model.Coalesce`, and `<=>`, `and`, `or`, `xor` as `model.Binary` ops, with `runner/expr`, the bytecode engine (`opJumpNotNil`), the formatter and the linter reading them. Three fixtures settled against php sit in `tests/fixtures/syntax/` (`null_coalescing`, `spaceship_operator`, `word_operators`), taken from `phpx/testdata/functions/{null_coalesce,spaceship}_test.php` and `phpx/testdata/syntax/word_operators_test.php` minus `global`, `fn` and `print`, which upstream lacks
- review pass on the PR found two parse bugs (`??=` folded onto an operand, `$a ?? $b ??= 3`), a bytecode-engine cliff and a parse-cost regression; all four fixed on the branch, the rest argued in the PR thread
- not ported: `?->` (needs a chain-aware node, not a flag), `print` as an expression, `fn`. `??=` refuses a call in its target where the fork's lowering accepted it with a temporary
- nothing in phpx changes until the PR merges: the next follow brings the nodes, and that follow's commit deletes `parser/phpx_coalesce.go`, `phpx_spaceship.go`, `phpx_logical.go` (the `or`/`xor`/`and` part), `stdlib/px/phpx/spaceship.go` and the `parser/expr.go` seams in the `expr.go` overlay, then drops the duplicated fixtures. Do not delete them before: the untagged and tagged builds both need an answer

## 2026-11-07 - follow upstream dce927b, areas.go overlay rebuilt

- follow to upstream `dce927b` (2 commits: area-qualified class names, `f47c42e` successor); `follow.sh` ran clean (`93c8ee0`)
- the follow left `stdlib` red: `phpx/testdata/patches/stdlib/areas.go` is a whole-file overlay of the old upstream file and shadowed upstream's `ErrorsArea`, `SetAreaClasses` and `areaClasses`. The overlay is rebuilt from upstream's new file plus the one block the fork owns (the `NamespaceLate` area). `overlay.sh report` after a follow is what names this; it ran before the tests this time, not after
- `godoc.json` and the two generated reference documents regenerated with `test:introspection`
- `go test -tags phpx ./...` clean; matrix `tests/fixtures/...` 299 of 299; `phpx/testdata/...` 193 of 194 (the known `patches/` copy)
- `go get -u ./...` would move `pflag` to 1.1.0 only; `go.mod` is upstream's file and a follow takes it verbatim, so the bump is not committed here. It belongs upstream
- not run: the atkins pipeline, `lint-delta`, the apps run

## 2026-11-06 - upstream dce927b

- follow `dce927b`, 22 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 files dropped

## 2026-11-06 - follow upstream (21 commits), godoc index rename

- follow to upstream `de399bb`..`f47c42e`'s successor (21 commits, `chore(phpx): follow upstream` `28882bc`); `follow.sh` ran clean
- the follow left four packages red (`list`, `internal/apidoc`, `scripts/list-apis`, `cmd/phpscript/list`): `internal/apidoc/godoc.json` is keyed by Go import path and migration 001 rewrote `*.go` only, so every `stdlib/ps/...` key kept the phpscript module and the embedded index documented nothing. `001-module-path.sh` now rewrites `godoc.json` too; the index and the two generated reference documents were regenerated with `test:introspection`
- `go test -tags phpx ./...` clean; matrix `tests/fixtures/...` 298 of 298; `phpx/testdata/...` 193 of 194 (the known `patches/` copy). Not run: the atkins pipeline, `lint-delta`, the apps run

## 2026-11-06 - ReflectionProperty raw accessors

- `ReflectionProperty::getRawValue()` and `setRawValue()` (php 8.4) in `runner/phpx_prelude/reflection.php`: they read and write the backing slot and skip a property hook. `testdata/hooks/rawvalue_test.php`, php's output beside it. This was the wall urlhub stopped at; the app run was not repeated, so the next wall is not measured
- upstream still `f47c42e`; nothing to follow. `go test -tags phpx ./runner` and the hooks fixtures pass. Not run: the matrix, the pipeline, `go get ./...`

## 2026-11-06 - property hooks, the first wall of the real apps

- `public int $n { get => ...; set { ... } }` parses and runs (php 8.4). `parser/phpx_hooks.go` lowers each hook to a method, `__phpx_get_NAME` and `__phpx_set_NAME`, on the class; `runner/phpx_hooks.go` calls the set hook from `$obj->name = v` (`runner/runner_assign.go`) and the get hook from a read (`runner/helpers.go`). The hook's own access to the property reaches the backing value, through the guard `__get` already used. `set => expr` stores expr, `set(T $v)` names its parameter, `public private(set)` parses (the `(set)` is read, not enforced). `testdata/hooks/hooks_test.php`, php's output beside it
- effect: urlhub no longer stops in `symfony/http-foundation`; it stops at `ReflectionProperty::setRawValue()`, which `symfony/var-exporter` calls. relaticle class load 678 of 679 php loads (was 675)
- limits: a compound write (`$o->n += 1`) and `unset` skip the hook; a hook in an interface, `final` and attributes on a hook are not read; the formatter prints a hook back as two methods
- `go test ./parser ./runner` clean, untagged and with `-tags phpx`. Not run: the matrix, the atkins pipeline, `lint-delta`, `go get ./...`

## 2026-11-05 - five real apps, and four bugs they found

- `phpx/testdata/apps/` measures five open-source Laravel and Filament apps (relaticle, erpsaas, project-management, urlhub, akaunting) with five tests: parse, class load, boot, first request, and the statements of `app/` that ran. `run.sh` prints every table. `phpx/docs/TESTING.md` is rewritten around them: a verdict, what a pass means, one table per project, the blockers ranked by apps stopped, and what the numbers mean to an integrator. The 2026-11-04 report is its appendix
- result: the apps parse at 99.8% to 100%, four of five load 98.7% of the classes php loads, none answers `GET /`. The walls: PHP 8.4 property hooks and `public(set)` in `symfony/http-foundation` (two apps), PDO, `DatePeriod`, `stream_filter_register`
- `\true`, `\false` and `\null` are the constants (`parser/phpx_fqconst.go`, hook in the `parser/expr.go` overlay); `testdata/syntax/qualified_constants.phpt`
- a trait reached by two paths composes once instead of raising a collision (`runner/phpx_traits.go`); `testdata/traits/shared_trait.phpt`. Livewire's `WithFileUploads` hit it in 22 classes
- `IteratorIterator` forwards an unknown method to its inner iterator (`runner/phpx_prelude/spl.php`); `testdata/classes/iterator_iterator_forwards.phpt`. symfony/finder's `ExcludeDirectoryFilterIterator` hit it
- a call to an inaccessible method goes to `__call` / `__callStatic` (`runner/helpers.go` and `runner/static.go` overlays); `testdata/classes/magic_call_inaccessible.phpt`. Laravel's `Route::prefix()` hit it. This lifts the "`__call` does not replace a refused call" limit of the method visibility box
- `go test ./...` and `go test -tags phpx ./...` clean; `phpx test --matrix tests/fixtures/...` 298 of 298; `phpx test --matrix phpx/testdata/...` 191 of 192, the one failure an overlay copy under `patches/` that cannot find its sibling directory (not touched by this run)
- not run: the atkins pipeline, `lint-delta`, `go get ./...`

## 2026-11-05 - upstream f47c42e: the standard library nests by runtime

- follow `f47c42e` (#209): `stdlib/<pkg>` is now `stdlib/ps/<pkg>`, the go bindings sit in `stdlib/go/<pkg>`, and `stdlib/px` is where a host overlay goes. The fork's `stdlib/phpx/` moved to `stdlib/px/phpx/`, its `phpx_*.go` files in `stdlib/{core,compat,crypto,files,pexec}/` to `stdlib/ps/<pkg>/`, and the overlays under `phpx/testdata/patches/stdlib/` the same way. That move is its own commit, made before the follow because a follow leaves a fork-owned file where it lies. `follow.sh` owns `stdlib/px/*` besides `stdlib/phpx/*`
- the overlays of `stdlib/ps/core/{reflect.go,json_test.go}`, `stdlib/ps/internals/internals_test.go`, `list/stdlib_test.go`, `runner/runtime.go` and `internal/phpval/phpval.go` were three-way merged onto the new upstream (`git merge-file`, base the old upstream, theirs the new one)
- earlier runs had edited upstream files in place and no follow carried the edit across, so the follow dropped them: `runner/invoke.go` (host class arguments), `runner/runner_load.go` (autoload re-entry), `stdlib/ps/compat/compat.go` (`phpxRegisterBuffers`), `stdlib/files.go` (`PhpxRunLate` after `RegisterFS`; `csv` and `file_get_contents` overrides were lost with it), `stdlib/areas.go` (the late area in the inventory), `tests/fixture.go` and `tests/fixture_load.go` (the `phpx:` fixture key), two parser and apidoc tests, and seven fixtures with php's answers. All are overlays now. `runner.NamespaceLate` is a fork-owned constant in `runner/phpx_namespace.go`
- `internal/apidoc/godoc.json` and `docs/reference/extensions/implemented-apis.md` regenerated with `-tags phpx`
- `go test ./...` and `go test -tags phpx ./...` clean; `phpx test ./tests/fixtures/...` 298 of 298; `phpx test --matrix tests/fixtures/...` 298 of 298 on flatstack, runtime and php; `phpunit/compare.sh` prints `same` for each file
- not run: the atkins pipeline, `lint-delta`, `go get ./...`

## 2026-11-05 - phpunit.yml and a glob runner

- upstream is still `de399bb`; nothing to follow
- `phpx/testdata/phpunit/phpunit.yml` lists the test globs and `phpx/scripts/phpunit.sh` runs each matched file through `launcher.php`; its totals match `compare.sh` for all nine files. The `phpx phpunit` subcommand is still open (needs a seam in `cmd/phpscript`)
- no Go tests, matrix or pipeline run this time

## 2026-11-05 - the walls an app run met: namespace\\f(), typed and intersection constants, mb_ucfirst

- upstream is still `de399bb`; nothing to follow. A previous run left this work uncommitted; this run verified it (`go test -tags phpx ./...` clean, 181 of 181 fork fixtures, each new fixture matches php) and landed it
- `namespace\f()` and `namespace\CONST` name a symbol of the current namespace, `use const A as B` aliases a constant, a typed class constant (`const int X = 1;`) and an intersection or parenthesised DNF type parse, `$obj::class` on a value, `[$a, $b] = $arrayAccess` reads through `offsetGet`, `mb_ucfirst`/`mb_lcfirst`, `strstr` with `$before_needle`, `stream_get_filters`
- fixtures: `functions/app_walls`, `functions/mb_first`, `syntax/namespace_relative`, `syntax/typed_const_intersection`, `classes/static_on_value`

## 2026-11-05 - the scope check settles on one file set

- upstream is still `de399bb`; nothing to follow
- the table's Slim and Latte columns skipped phpunit (a dev dependency in each `vendor/`) while the tally script did not, which was the whole of the mismatch. `extension-tally.php` now skips `vendor/phpunit`, `sebastian`, `phar-io` and `theseer` by default (`PHPX_TALLY_SKIP=` empty skips none), and its output matches the table's mbstring, dom, libxml, filter and pcntl rows. Laravel and Filament libxml read 17 and 23 calls, not 0, and are corrected. The scope-check box is ticked; the remaining rows are unchecked

## 2026-11-05 - the framework boxes tick

- upstream is still `de399bb`; nothing to follow
- Slim (5 tests), Latte (5), Laravel (4) and Filament (2) print the same `OK (...)` under php and phpx at this head, so their boxes in `README.phpx.md` and `ACCEPTANCE.md` are ticked, with the launcher command as the proof (`phpx test` over a folder finds no `.phpt` and never settled them)

## 2026-11-05 - bindings in the Runtime\PS, Runtime\PX and Runtime\Go namespaces; alternative syntax; WordPress boots to its database check

- every binding installer registers under an area (`runner.RegisterArea`): `stdlib/<folder>` is `Runtime\PS\<Folder>`, a file of `stdlib/core` is `Runtime\PS\Core\<File>`, `stdlib/phpx` is `Runtime\PX\<File>`. Every `Runtime\PS` area installs before every `Runtime\PX` area, so the overlay no longer depends on which Go package initialised first
- `runner.areas` in the configuration (`Options.Areas`) names the namespaces the default runtime installs; empty installs all. A function answers through its area: `\Runtime\PS\Core\Strings\strlen($s)` is `strlen`
- `phpscript list --areas` lists the areas with what each defines and replaces, `--bindings` has an Area column, and `implemented-apis.md` groups by area. `docs/reference/extensions/runtime-areas.md` describes it
- opt-in `Runtime\Go` areas map go's import paths under `stdlib/gostd`: `Runtime\Go\Strings` and `Runtime\Go\Path`, imported with `use`
- the alternative control syntax (`if (): ... endif;`, `while`, `for`, `foreach`, `switch`), `<?= expr ?>`, `$cls::$prop = v`, `ob_clean`, `ob_flush`, `ob_get_length`, `ob_list_handlers`, `header_remove`, `headers_list`, `flush`; wordpress 6 parses whole and stops at the missing `mysqli`
- a fixture marked `phpx: true` loads in a phpx build only, which fixes the untagged `go test ./tests` run that failed on fixtures the fork had rewritten to php's answers

## 2026-11-05 - carbon passes; the date classes are real classes

- `nesbot/carbon` 4/4: `class Carbon extends DateTime` works. A script class that extends a host class inherits its constructor, clones its host value, reads and writes its public properties (`DateInterval::$y`, `$f`, `$days`), passes as the host type into a binding, answers `static::createFromFormat()` with an instance of itself, runs `parent::format()` on the value behind `$this`, and gets `DateTimeInterface`'s constants; a method the host lacks falls to the class's own `__call`
- `DateTime::diff` counts the calendar as php 8.1 does in both directions, `createFromFormat`, `setISODate`, `DateInterval::format`, `createFromDateString`, `date_parse`
- an output parameter (`preg_match_all(..., $parts)`) holds an array `array_shift` changes in place

## 2026-11-05 - the date grammar, resources, the zone

- `strtotime` and the DateTime constructors read php's grammar (`stdlib/phpx/dateparse.go`): ISO, American and European dates, month and weekday names, clock times with a meridian, zones by abbreviation, offset and name, `+1 week 2 days ago`, `next friday`, `monday next week`, `first day of next month`, `last friday of this month`, `@stamp`. A hundred and seven specs differed from php; six do now, all odd ones (`back of 7pm`, `dec 25 noon`)
- `date_default_timezone_set` works and `date()`, `mktime()`, `strtotime()` and the constructors read it; `mktime`, `gmmktime`, `checkdate`, `idate`, `getdate`
- streams are resources with ids and a closed state: `(string)` gives `Resource id #5`, `gettype` and `get_debug_type` follow `fclose`, `tmpfile`, `umask`
- `isset($o->method)` is false; `ReflectionClass` over a trait; `ReflectionProperty` over a property the object grew

## 2026-11-05 - mustache's suite and what it found

- a class declared inside a block (`if (!class_exists('X')) { class X {} }`) is declared when the statement runs; an autoloader registered as `'Class::method'` for a class that has to be loaded no longer recurses until the Go stack overflows (php answers "not found" for a class already loading); `__halt_compiler()` stops the lexer and `__COMPILER_HALT_OFFSET__` is the offset; `file_get_contents` takes its offset and length; `trait_exists`, `class_uses` and `ReflectionClass` over a trait
- the missing string functions: `strtok`, `similar_text`, `str_increment`/`str_decrement`, `stristr`, `strrchr`, `chunk_split`, `quotemeta`, `count_chars`, `substr_compare`, `str_word_count`, `str_ireplace`, `sscanf`, `soundex`, quoted-printable, `htmlspecialchars` and its decode and entity relatives with their flags, `fprintf`/`vprintf`/`vfprintf`, `md5_file`/`sha1_file`, `array_multisort`

## 2026-11-05 - emailvalidator's suite, encodings, the throwable tree

- `egulias/EmailValidator`'s own suite: 358 tests, 472 of 477 assertions, the rest an intl `Spoofchecker`. What it found: `/u` makes `\w \d \s \b` Unicode and refuses invalid UTF-8 (`preg_last_error()` 4), `preg_grep` takes `PREG_GREP_INVERT`, DNS functions over Go's resolver, `mb_detect_encoding('auto')`, and `mb_convert_encoding` between Windows-1252, ISO-8859-x, UTF-16/32, SJIS, EUC and the rest (x/text), `utf8_encode`/`utf8_decode`, `iconv`
- a catch clause takes a child of a built-in throwable (`catch (RuntimeException)` takes `UnexpectedValueException`), `is_subclass_of` and `get_parent_class` agree, and `AssertionError`, `CompileError`, `ParseError` exist. Two upstream tests that pinned the old rule (`TestMatchCatchTypeUsesTheClassName`, `tests/fixtures/exceptions/throwable_classes.phpt`) are overlaid with php's answers

## 2026-11-05 - upstream suites, preg_replace over lists

- `phpx/testdata/upstream/run.sh <name> <git url> <tests>` clones a library, installs it with phpunit and runs its own suite under php and phpx: pimple 68 of 68 and doctrine/inflector 1215 of 1215 match php
- `preg_replace` takes lists of patterns, replacements and subjects, a limit and the count by reference; `preg_filter`, `preg_replace_callback_array`; the replacement follows php's `\n`, `$n`, `${n}` rules
- spread (`f(...$x)`, `[...$x]`) unpacks generators, iterators and aggregates, with string keys as names; this fixes a regression from the generator signature change that took the inflector coverage to 18%
- `ReflectionClass` and `class_exists` know `Closure`, `Generator` and the core interfaces, and report the engine's own classes as internal

## 2026-11-05 - csv, spl files, the array callbacks

- `SplFileObject` and `SplTempFileObject` in the prelude, with php's flags and line numbering; `str_getcsv`, `fgetcsv` and `fputcsv` ported from php's own parser (blank line is `[null]`, multi-line fields, the escape character, the enclosure rule), installed after the filesystem is rooted by the new late-binding phase (`runner.PhpxRegisterLate`)
- `IteratorIterator` and `FilterIterator` cache the inner element as php does and answer `valid()` from the cache, which a stream-backed inner iterator needs
- the array_u* family, `array_walk` with a by-reference value, `natsort`, `array_merge_recursive`, `array_pad`, `array_find` and friends, `mb_convert_case` and the mb search functions, trig and log functions, the ctype classes, `yield from` over a Go slice, a reference to an array element, `$a[$k] = v` on an `ArrayAccess` inside an expression
- php's Mersenne Twister: `mt_srand(n)` gives the sequence php gives, `shuffle`, `str_shuffle` and `array_rand` draw from it
- 700 constants generated from php (`phpx/scripts/gen-consts.php`); `file()` honours its flags; a Go error reaches only a `catch` of a built-in throwable class

## 2026-11-05 - php-parser, mustache, uuid; carbon blocked

- `phpparser` 3/3, `mustache` 4/4, `uuid` 3/3 on phpx; `carbon` stays 0/4 behind `class Carbon extends DateTime` (a user class on a Go-backed builtin)
- `pack()` and the machine-order `unpack` codes; variable variables (`$$name`, `${expr}`, read and write); `CI::CONST` through `interface CI extends A, B`; `clone` of a value a binding returned; a promoted by-reference constructor parameter shares the caller's variable; `class_alias` over an interface, and `instanceof` against either name

## 2026-11-05 - twig, commonmark and yaml shims

- three more shims, all 14 tests green on php and on phpx: `twig` 5, `commonmark` 4, `yaml` 5
- what they needed: `new ($expr)(...)`; `ReflectionFunction` over a builtin or a named closure, with `getClosureThis` and friends; `method_exists('Class', 'm')` autoloads the class; `settype()`; `mb_check_encoding($s, $enc)`; a by-value `foreach` walks a snapshot when the body can reach the array (an unset, a call), as php does; reference wrappers are stripped for `$f(...)` over a builtin and for calls into a Go method; `Throwable` and the other engine interfaces no longer ask the script's autoloaders

## 2026-11-05 - references, and the four frameworks pass

- `phpx/testdata/frameworks`: slim 5/5, latte 5/5, laravel 4/4, filament 2/2 on phpx, matching php
- references: a by-reference parameter binds the caller's variable (`function inc(&$x)`), `$this->p = &$param` shares a property with it, `$a = &$b` and `use (&$x)` share a cell. Array-element references and `function &f()` returns stay value copies. `tests/fixtures/runtime/byref_noop.phpt` pinned the old by-value behaviour and now pins the alias
- latte's generated LALR parser needed three quiet fixes: `goto` to a label inside a nested `if`, an array literal that copies the arrays it reads from storage (`[$this->stack]`), and identifiers with bytes above 0x7F (`$ʟ_args`). Also `addslashes`/`stripslashes`, `extension_loaded` true for the extensions the runtime carries, a nested or non-array destructuring pattern

## 2026-11-05 - phpunit shims for the four frameworks

- `phpx/testdata/frameworks/{slim,latte,laravel,filament}` each hold a phpunit shim: `composer install --ignore-platform-reqs`, `launcher.php`, a `tests/` file, and `summary.sh` for the table in the README. 16 tests, all green on php 8.4.27, none yet on phpx; the first wall of each is in the README. The walls that were parse errors are gone: a method that returns by reference (`function &getIterator()`), `Class::{"name"}()`, a float written `.1`, `new static::$cls()`. What remains: `goto` (laravel's `helpers.php`, latte's lexer), PCRE `(*SKIP)(*F)` and recursion (FastRoute), `hash('xxh128')`
- `static::$prop` reads the called class's redeclared static, as php does (slim's PSR-17 factories pick their classes this way); `key_exists`, `sizeof`, `chop` and the other aliases

## 2026-11-05 - curl, and guzzle passes

- curl in Go over net/http, no cgo: `curl_init`, `curl_setopt(_array)`, `curl_exec`, `curl_getinfo`, `curl_errno`/`curl_error`, `curl_reset`, the multi interface (a transfer runs to its end inside `curl_multi_exec`), a share handle that shares nothing, `curl_version`, and the 679 constants generated from php. Header, write, read and progress callbacks, redirects, timeouts, proxies, TLS options, gzip, `file://`. `CurlHandle`, `CurlMultiHandle` and `CurlShareHandle` are the instance-of names. Guzzle's `CurlHandler` and `CurlMultiHandler` run against a `php -S` child: 147 tests, guzzle at 87.6%, eight of nine libraries over the 80% gate
- what it needed: `proc_open` (+ `proc_close`, `proc_terminate`, `proc_get_status`), `fsockopen`, magic properties (`__get`, `__set`, `__isset` inside `isset()`, `__unset`) and `__callStatic`, an output parameter that is a property (`curl_multi_exec($mh, $this->active)`), `(int)` of a handle, `use (&$x)` as a cell shared with its frame (the promise closure of the multi handler reads `$promise` after the frame ended), a class whose trait or parent a later include declares, `extract()`, `get_defined_constants(true)` by category
- phpscript #208 (a static call opens no span) merged and followed

## 2026-11-05 - upstream de399bb

- follow `de399bb`, 20 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 3 files dropped

## 2026-11-05 - library coverage, and what it found

- `phpx/testdata/packages/coverage.sh` measures statement coverage of the nine libraries under phpx and gates each at 80%; seven pass, guzzle (53.4%, no curl) and console (64.2%) do not. The table, its blocker column and the by-design list are in `phpx/docs/TESTING.md`
- found by the new tests and fixed: `break N` and `continue N`; `json_encode` flags (slash and unicode escaping, pretty print, errors) and a `json_decode` that returns null and sets `json_last_error`; `set_error_handler` receiving `trigger_error` and a failed `fopen`; braced `namespace X { }`; `#[Attr]` inside a parameter list; a catch type written through a `use` import; `date()`/`gmdate()` with every format letter; `filter_var` with its constants; `gz*`, `inet_*`, `hash_init`/`update`/`final`, `strnat*`, `wordwrap`, `array_replace_recursive`, `grapheme_*`, `stream_copy_to_stream`, `stat`, `symlink`, `get_class_methods`; `data:` URIs; `stream_get_meta_data`; `parse_url` of `host:port` and IPv6; `isset` of a string offset past the end (also inside a namespace, where it was always true); a by-value `foreach` over rows a binding returned; sibling classes calling an overridden protected method

## 2026-11-05 - follow upstream af52ba4 (Runtime\Go, bindlint)

- upstream added the `Runtime\Go` bindings (#202) and `bindlint` (#203), a gate that fails a binding taking or narrowing a runtime value type. Overlays rebased with a three-way merge against the old base: `parser/parser.go` (`goRuntime` field, `[]T` types, `use` hook, kept `private \stdClass $x;`), `internal/phpval/phpval.go`, `runner/expr/closure.go`, `direct_operators.go`, `flatstack.go`, `runner_assign.go`, `helpers.go`
- upstream's `phpArith` now answers `(value, error)`, so the fork's division-by-zero check sits at one seam, the head of `phpArith` (overlaid `runner/operators.go`), where it sat in three call sites and a `DivZero` hook before. The `DivZero` field of `expr.Helpers` is gone. Upstream still answers 0 for `/` and `%` by zero
- `$s = Go\make("[]string", 2)` stays a slice: the fork's copy of a binding-returned slice into an array (`phpxOwnedArray`) is skipped once the program imported a namespace (`rt.phpxOwned`)
- `get_object_vars` hands a value that is no script object to upstream's binding, which now reads the exported fields of a struct
- `is_a`/`gettype` no longer narrow to `*model.Object` (bindlint). The 25 findings left in the fork's bindings are a baseline in `internal/cmd/bindlint/phpx_baseline_test.go` (overlaid `main_test.go`): the count may fall and may not grow. Fixing them is the next chore: each takes `any` and reads through `model.RangeValues`
- `list-apis` regenerated the two reference pages

## 2026-11-04 - what 75 more library tests found

- `/` and `%` by zero raise `DivisionByZeroError` ("Division by zero", "Modulo by zero") on every path: the interpreter, the bytecode engine and `/=`, `%=`. They answered 0 before, which hid a failed `intdiv`-style guard in library code. An error the runtime raises now answers `getFile()`/`getLine()` of the statement that failed (interpreter only; the bytecode engine keeps no site)
- `is_subclass_of` takes a class name and an interface (and `Stringable` for anything with `__toString`); `interface_exists('Throwable')`; `gettype` of a stream is `resource`; `defined('Enum::Case')`; `PCRE_VERSION`; `fileinode`
- reflection reports class names the way php does: `?Foo\Bar`, `Foo\Bar|int`, `?Closure` for `Closure|null`, through the namespace and the `use` imports (`Param.Resolved`, `FuncDecl.ResolvedReturn`, `Field.Resolved` beside the spelling the formatter prints). `ReflectionParameter::getDefaultValue` on an interface method
- regex: the `A` modifier anchors at the offset (symfony's `StringInput` tokenizer needs it), possessive quantifiers after a group (`(?:...)++`) and a count (`{2}+`) read as greedy
- a class whose parent only an autoloader can supply is declared where its statement runs, not at hoist (php's own order: `require 'vendor/autoload.php'; class Cmd extends Vendor\Base {}` in one file); `is_iterable` is true for a `Generator`, an `ArrayIterator` and an `IteratorAggregate`; `mb_detect_encoding` and `mb_convert_encoding` convert between UTF-8, ASCII and ISO-8859-1 and map arrays (they returned their input)
- the library suites: 120 tests, php 120, phpx 120. Not done: `idn_to_ascii` (needs `golang.org/x/net/idna`, which go.mod does not carry)

## 2026-11-04 - exceptions know where they were made

- `getFile()` and `getLine()` answer the file and line of the `new`, for a built-in (`new RuntimeException`, through the context the constructor is given) and for a declared subclass whose constructor never calls the parent (`runner/phpx_throwsite.go`, stamped in `helperNew`). `classes/exception_site_test.php` was settled against php 8.4. Errors the runtime raises itself (TypeError, DivisionByZeroError) still answer an empty file and line 0; `getTrace()` is still empty

## 2026-11-04 - phpunit mocks run

- `createStub`, `createMock`, `getMockBuilder`, `expects($this->once())`, `->with()`, `willReturn*`, `willThrowException`, `never()`, `exactly()`, mocking an interface and a class, and a failed expectation's message: `tests/MockTest.php` (9 tests) prints what php prints. What it took: `eval()` of source (declarations are hoisted, a return gives the value, a bad source raises `ParseError`), `serialize`/`unserialize`, `func_num_args`/`func_get_arg`, `debug_backtrace` with objects (phpunit finds the running TestCase on it), an abstract trait method answered by a concrete one, `ReflectionClass::isReadOnly`, and an array callable `[Class::class, 'method']` that autoloads its class. `eval` is in upstream's "Won't build" table; the fork builds it, for generated class source

## 2026-11-04 - token_get_all as php has it

- `token_get_all` and `token_name` in `stdlib/phpx/tokenizer.go` return php 8.4's token ids and all of its tokens: the 152 `T_*` constants, `TOKEN_PARSE`, names (`T_NAME_QUALIFIED`), casts, `T_ATTRIBUTE`, `T_ENUM`, `T_MATCH`, `T_THROW`, heredoc and interpolation pieces, `T_DOC_COMMENT`, the two `&` kinds, `T_OPEN_TAG_WITH_ECHO`. `parser/tokenizer.go` (overlaid) carries php's numbering for the ids it had, so upstream's tests agree. The generated table is `stdlib/phpx/tokens_gen.go` (`php phpx/scripts/gen-tokens.php`). Checked against php token for token on 1,100 files from phpunit, sebastian, symfony, guzzle, monolog, doctrine, php-parser and the fixtures: no difference; `functions/token_get_all_test.php` pins ten samples. This is what phpscript needs too: to be proposed upstream once it has settled here
- not done: `PhpToken` (the class form), backtick strings, `public(set)` asymmetric visibility tokens

## 2026-11-04 - nikic/php-parser leaves the library set

- the library suites are nine, not ten: `nikic/php-parser` is not wanted in the set (an earlier note said it needed the tokenizer extension; `token_get_all` was in phpscript all along, and what it lacked was constants). `PhpParserTest.php` and the entry in `composer.json` and `package-survey.sh` are gone (phpunit still requires it as a dependency). 45 of 45 pass

## 2026-11-04 - 46 of 50, and a measurement of each unit

- `unpack()`, the `PATHINFO_*` constants and `pathinfo()` with flags, `IteratorAggregate::getIterator()` returning a generator, and a generator closure that keeps what its enclosing closure captured: symfony/console 5 of 5, monolog 6 of 6, 46 of 50 across the libraries; only php-parser (tokenizer extension) is short
- `phpx/scripts/measure.py` measures each fixture area and phpunit file on its own through a coverage build: [phpx/docs/MEASUREMENTS.md](phpx/docs/MEASUREMENTS.md)

## 2026-11-04 - follow upstream 8960ad6, phpx.go is gone

- phpscript #207 reads `argv[0]` as `<binary>-<tool>` and puts the tool first (`toolchain.CommandArgs`), and a `-cover` build started without `GOCOVERDIR` sets `cover/<binary>` and starts itself again (`toolchain.CoverRelaunch`). `phpx.go` and its test are removed; `phpx test` reaches `phpx-test` through upstream's discovery and writes `cover/phpx-test`. The coverage guide in `docs/guides` is upstream's

## 2026-11-04 - upstream 8960ad6

- follow `8960ad6`, 16 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 files dropped

## 2026-11-04 - follow upstream 2011c01, toolchain discovery

- followed upstream to `2011c01`: phpscript #206 discovers `<binary>-<tool>` on PATH, so `phpx test` reaches `phpx-test` without the fork's exec. `phpx.go` keeps what discovery cannot do: a discovered tool is given its arguments without its own name, so `phpx-test` puts `test` in front, and it sets `GOCOVERDIR` and re-execs itself because the coverage runtime reads that before any init. `godoc.json` and the reference pages were regenerated

## 2026-11-04 - upstream 2011c01

- follow `2011c01`, 15 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 files dropped

## 2026-11-04 - phpx-test, the coverage build

- `go build -cover -covermode=atomic -coverpkg=./... -tags phpx -o bin/phpx-test .` is the coverage build (`atkins -f atkins.phpx.yml build:test-binary`, which also installs it under `PHPX_TEST_PREFIX`, `/usr/local/bin` by default). `phpx.go` makes `phpx test ...` exec a `phpx-test` found beside it or on PATH, and `phpx-test` set `GOCOVERDIR` (`cover/phpx-test`) and re-exec itself, because the coverage runtime reads that variable before any init runs. `atkins -f atkins.phpx.yml cover:phpx-test` runs both matrices through it and writes `cover/phpx-test.cov`. `go install` has no `-o`, so the job is `go build`. phpscript issue #195 asks for the general `<binary>-<tool>` discovery; the `phpx.go` hand-off is the fork's version until that lands

## 2026-11-04 - a phpunit suite for each of the ten libraries

- `phpx/testdata/packages/tests`: 10 files, 50 tests, `summary.sh` prints php against phpx. 10 of 50 passed at first, 39 of 50 now. Generators, SPL file iterators, `WeakMap`, `array_map` keys, `parse_url` and a dozen functions landed for it; Monolog waits on the date classes and php-parser on the tokenizer extension

## 2026-11-04 - more phpunit suites

- `OopTest`, `FunctionsTest`, `EnumMatchTest` join the five phpunit files: 8 files, 56 tests, all printing what php prints. They found four bugs, now fixed: `use (&$x)` did not write back (a closure that outlives its frame still does not), instantiating an abstract class raised no catchable `Error`, `UnitEnum`/`BackedEnum`/`UnhandledMatchError` were not classes, and a trait in another file was not found
- open: `createMock`/`createStub` (next wall: `ReflectionClass::isReadOnly`, then `eval`)

## 2026-11-04 - upstream 2a897ed

- follow `2a897ed`, 14 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 files dropped

## 2026-11-04 - follow upstream f57b4e7, and the prelude the follow dropped

- followed upstream `8b460c4` -> `f57b4e7` (`build(deps)`), by a run of the default pipeline at the end of the phpunit work
- found: `follow.sh` dropped `runner/phpx_prelude/reflection.php` and `spl.php`, the PHP the prelude embeds, because the fork-owned rule matched `phpx_*.go` and not a directory named `phpx_*`; the build broke on the `go:embed` and the regenerated `godoc.json` and reference pages lost the fork's entries. `fork_owns` now takes `*/phpx_*/*`; the files and the regenerated documents are back in the commit after the follow

## 2026-11-04 - upstream f57b4e7

- follow `f57b4e7`, 12 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 3 files dropped

## 2026-11-04 - phpunit runs

- phpunit 11.5 runs from its source tree: test discovery, `setUp`, assertions, `#[DataProvider]`, `#[TestWith]`, `#[Depends]`, exceptions, skips. `cd phpx/testdata/phpunit && ./compare.sh phpx` runs five test files under php and phpx and diffs what phpunit prints: all five print the same. [TESTING.md](phpx/docs/TESTING.md) carries the before and after numbers and the coverage. `phpunit/phpunit/src` lints 895 pass, 93 warn, 0 fail (was 795, 483, 25); the top ten composer libraries fail 18 files (was 71)
- syntax: destructuring (`[$a, [$b]] = `, `foreach ... as [$a, $b]`), heredoc and nowdoc, `and`/`or`/`xor`, `for` lists and `for (;;)`, `a ?? b = c`, assignment expressions on any target, named arguments, array spread, `print`, `match`, `throw` and `clone` as expressions, `enum`, `use A\{B, C}`, bare blocks, `$cls::NAME`/`$cls::method()`, string offset writes
- runtime: Reflection with attributes and doc comments (a PHP prelude over a source scan), array value semantics, `json_encode` of `JsonSerializable`, `php://memory`, the SPL structures, Iterator/IteratorAggregate/Countable/ArrayAccess on script classes, `new Exception($m, $c, $previous)`, `instanceof Throwable`, object comparison, `parent::` through a chain, a namespaced `catch`, Go slices that become script arrays, the `E_*`/`JSON_*`/`SORT_*` constants and about forty functions
- dropped, because they pinned decisions this fork reverses: `tests/fixtures/arrays/unset_native_slice_reindexes.phpt`, `tests/fixtures/stdlib/json_encode_flags.phpt`, two tests in `stdlib/core/json_test.go`, two cases in `tests/bindings_test.go` (reworded). Each has a fixture under `phpx/testdata` that settles the new answer against php
- upstream: [#204](https://github.com/titpetric/phpscript/pull/204) (`files.RegisterWrapper`) and [#205](https://github.com/titpetric/phpscript/pull/205) (`Runtime.RegisterClassSource`); [phpx/testdata/UPSTREAM.md](phpx/testdata/UPSTREAM.md) lists the seams that retire the other overlays
- open: a throwable's file and line are not recorded, `createMock` needs `eval`, `class_alias` does not feed `instanceof`, braced `namespace X { }` does not parse
- limit: the bytecode engine keeps upstream's answer for a string offset write and a Go slice result; two fixtures opt it out

## 2026-11-04 - `?->`

- `?->` parses and runs, on a property, a method call and a chain. `phpxNullsafe` and `phpxWrapGuards` (`parser/phpx_nullsafe.go`) record each guard in the postfix loop of the overlaid `parser/expr.go` and wrap the finished chain in `($t = a) === null ? null : <chain on $t>`, so a null skips the rest of the chain and its arguments, and the base evaluates once. A second `?->` nests in the first's else arm. The lexer (overlaid) reads `?->` as one operator
- `phpx/testdata/functions/nullsafe_test.php`, expected output from `php`: property, method, chain, short-circuited arguments, single evaluation, `??`, a condition, string concatenation, a loop. Matrix: 47 of 47 on all three runtimes
- limit: `$a?->b = 1` is not refused where php fatals; `?->` inside a double-quoted string is not read
- upstream still `8b460c4`; `go get ./...` and the atkins pipeline were not run
- next: `match`, `enum`

## 2026-11-04 - `$obj::class`

- `$obj::class`, `f()::class` and `$this->o::class` parse and run. `phpxClassOf` (`parser/phpx_classof.go`) is one seam in the postfix loop of the overlaid `parser/expr.go` and lowers the form to `get_class($obj)`; `Name::class` is read earlier and unchanged. Upstream is still `8b460c4`, so no follow; `go get ./...` was not run
- `phpx/testdata/functions/class_of_object_test.php`, expected output from `php`. Matrix: 46 of 46 on all three runtimes
- limit: a non-object operand returns get_class's answer, where php 8 throws a TypeError
- next: `?->` (nullsafe), `match`, `enum`

## 2026-11-04 - follow upstream 8b460c4, `<=>`

- followed upstream `ff20a8c` -> `8b460c4` (`list --classes --json`). No overlay drifted. `test:introspection` regenerated `godoc.json` and two reference pages, and `TestRunListsClasses` passed again. `go get ./...` was not run
- `<=>` parses and runs. The lexer reads it, `binPrec` puts it level with `==`, and `phpxBinary` (`parser/phpx_spaceship.go`) lowers it to `__phpx_spaceship(a, b)`, bound in `stdlib/phpx/spaceship.go` on `phpval.Compare`; NAN answers 1 as php does. Lowering to a call avoids an operator in both engines and in `runner/expr`, at the cost of the formatter printing the call
- `phpx/testdata/functions/spaceship_test.php`, expected output from `php`: ints, strings, numeric strings, arrays, null and bool, NAN, single evaluation of operands, `usort`, precedence against `+`. Matrix: 45 of 45 on all three runtimes
- next: `$obj::class` (32 files), `enum` (13), `match` (8), `?->`

## 2026-11-04 - upstream 8b460c4

- follow `8b460c4`, 11 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 2 files dropped

## 2026-11-04 - `??` with a call on the left

- `f()['k'] ?? b`, `$o->m()->p ?? b` and `f() ?? b` parse and run; the 6 files that stopped on this wall, `Application.php:1138` among them, now get past it. `phpxCoalesce` stores the left side once in a generated temporary, `($t = left) !== null ? $t : b`, and keeps `isset(a) ? a : b` for a side-effect free left. The runtime answers null for a missing key or property, so no `isset()` is needed
- found: a variable assigned inside an expression and read again in that expression read null the first time it ran, because the compiled expression reads the slot Eval bound before the assignment (`(($t = f()) !== null) ? $t : 'd'`, and `isset()` on it, are php-valid). The `AssignExpr` case in the overlaid `runner/expr/direct.go` now writes the slot too. An upstream bug, a candidate for a `phpx:` PR
- `phpx/testdata/functions/coalesce_call_test.php`, expected output from `php`: call under an index, a missing key, a null result, a chain, a builtin call, a deep miss. Re-lint of the phpunit tree: phpunit/phpunit src 83 failing files (was 84), sebastian 23 (24), phar-io 1 (3), nikic/php-parser 11
- next: `$obj::class` (32 files), `enum` (13), `match` arms (8)

## 2026-11-04 - scope: OOP baseline, extensions out

- `README.phpx.md` gains a Scope section: the OOP baseline is the scope, extensions are out of it, and a wall is classed in scope or out before it counts as a blocker. PDO and more standard library surface are the only candidates. phpunit runs minimally: a launcher calls `PHPUnit\TextUI\Application::run` and skips the entry script's `extension_loaded()` gate, with no `phpunit.xml`; coverage, XML logging and the phpt runner are unsupported
- `phpx/scripts/extension-tally.php` counts calls and class uses per extension with php's own `ReflectionFunction::getExtensionName`. `phpx/testdata/report.md` now holds the totals for phpunit, the ten packages and the four frameworks, and the biggest non-OOP blocker of each. dom (326 uses) and xmlwriter (186) lead in phpunit; mbstring leads everywhere else; PDO (306 and 329 uses) is the one extension in reach, in Laravel and Filament
- `packages/README.md`, `frameworks/README.md` and `ACCEPTANCE.md` point at the scope check. No Go code changed; no agents were dispatched, the tally was one script

## 2026-11-04 - follow upstream ff20a8c, arrow functions

- followed upstream `e40e38b` -> `ff20a8c` (trace_level, `Runtime\Router::Bind`, `list` API docs). The overlays of `runner/runner.go` and `stdlib/imports.go` held the old upstream files and the follow reverted `traceIncludes`, the `TraceLevel` gate and the `stdlib/runtime` import, which failed three observer tests; both overlays now carry upstream's hunks. `go get ./...` was not run
- `fn($x) => expr` parses and runs. `parser/phpx_arrow.go` parses the parameters, an optional return type, `=>` and an expression into a `model.Closure` whose body is one `Return`, and whose `Uses` are the variables the body's tokens name that are not parameters (php's by-value auto capture). `fn` not followed by a parameter list and `=>` falls back to upstream's reading, which `TestIfConditionSyntax` needs (`fn()` as a function name). Two seams in the overlaid `parser/expr.go` call `phpxClosureOf`; `static fn` takes the same path
- `phpx/testdata/functions/arrow_function_test.php`, expected output from `php`: two parameters, capture by value, nested arrows, typed, `$this` in a method, `static fn`, a parameter shadowing a captured name, `array_map`, `usort`
- limit: over-capture is harmless but an unset outer variable becomes null inside. A nested closure's own parameters are captured from the outer frame too, unused
- `atkins.phpx.yml` `test:introspection` lacked upstream's `list-apis --index` line, so `internal/apidoc/godoc.json` stayed upstream's and `list`/`list-apis` tests failed after a follow (the fork's registrations are not in upstream's index). Added, and both `list-apis` calls now run with `-tags phpx`; the index is regenerated and committed. Run `test:introspection` after every follow
- found: `<=>` is a parse error. Next wall for phpunit with `?->`, `match`, `enum`, and `extension_loaded()`

## 2026-11-04 - upstream ff20a8c

- follow `ff20a8c`, 10 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 files dropped

## 2026-11-04 - `??` and `??=`

- upstream is still at `e40e38b`; `go get ./...` was not run
- upstream parses neither `??` nor `??=`: `$a ?? 1` stopped at "unexpected token ?". The lexer (overlaid `parser/lexer.go`) now reads both, `parseTernary` parses the coalesce level through `phpxParseCoalesce` (right associative, tighter than `?:`, looser than `||`), and `??=` lowers to `a = isset(a) ? a : b` in `parseAssign`. The code is `parser/phpx_coalesce.go`; the overlaid `expr.go` and `parser.go` carry the hooks and the `??=` entry in `isAssignOp`
- `phpx/testdata/functions/null_coalesce_test.php`, expected output from `php`: undefined variable, null/false/0/"" left, missing and nested index, property, chain, `??=` on variable, index and property, precedence against `?:`
- limit: the left side is evaluated twice (isset, then read), so a call there is refused at parse time; php accepts it. Formatter prints the lowered form
- next walls for phpunit: `fn()`, `?->`, `match`, `enum`, then `extension_loaded()` for dom/libxml/tokenizer/xmlwriter

## 2026-11-04 - argument unpacking, PHP_BINARY, version_compare `=`

- upstream is still at `e40e38b`; `go get ./...` was not run
- `f(...$args)`, `$o->m(...$a)`, `C::s(...$a)`, `new C(...$a)` and `$f(...$a)` parse and run, with several spreads and spreads mixed with plain arguments before them. The parser (overlaid `parser/expr.go`, `parseArgs`) wraps the operand in a `model.Unary` with op `...`, so `model.Call` and the formatter need no change and the bytecode engine declines the unknown operator and the whole program runs on the interpreter. `runner/expr/phpx_spread.go` compiles a call that holds a spread into `spreadCall`, one seam at the top of `compile` in the overlaid `runner/expr/direct.go`. A call with no spread compiles as before
- `phpx/testdata/functions/argument_unpacking_test.php`, expected output from `php`, and `TestParseArgumentUnpacking`
- limits: only arrays unpack (a `Traversable` raises "Only arrays and Traversables can be unpacked"), and a string key is passed positionally where php names the argument. php's compile error for a positional argument after a spread is not raised
- `PHP_BINARY` is the running binary (`stdlib/phpx/environment.go`); phpunit reads it
- `version_compare()` accepted `==` and `eq` but answered null for `=`, which phpunit's entry script uses (`version_compare(PHP_VERSION, PHP_VERSION, '=')`). Added to `phpx/testdata/constants/version_compare.phpt`
- real phpunit 11 now parses `Assert/Functions.php` and starts its entry script. The walls behind it, none of them OOP: `extension_loaded()` answers false, so the script stops at "requires the dom, filter, json, libxml, mbstring, tokenizer, xmlwriter extensions"; with that check cut out, `TextUI/Application.php:1138` stops on `??`. Across `phpunit/` and `sebastian/` of the install, 39 of 1481 files use `??`, 49 use `fn(`, 13 `match`, 13 `enum`. Those are recorded in `phpx/testdata/report.md` as outside the five reversals and not started

## 2026-11-04 - namespaced top-level statements and conditional function declarations

- upstream is still at `e40e38b`; `go get ./...` was not run
- the parser no longer refuses a top-level statement in a namespaced file (overlaid `parser/parser.go`); the include runs it as php does. `TestParseNamespacedStatementAccepted` replaces upstream's `TestParseNamespacedStatementRejected` in the overlaid `parser/parser_test.go`
- a `function` statement below the top level declares its function when it runs: `phpxDeclareFunc` in `runner/phpx_funcdecl.go`, one seam in `exec` (overlaid `runner/runner.go`), untagged stub keeps upstream's no-op. `if (!function_exists('f')) { function f() {} }` and a function declared inside another function's body work; a name already registered is left alone
- the bytecode engine declines a program that declares a function below the top level (overlaid `flatstack/engine/program_compiler.go`), so the matrix passes on all three runtimes
- `phpx/testdata/functions/conditional_decl_test.php` with `conditional_decl_ns.inc`, expected output from `php`
- real phpunit 11 now gets past `deep_copy.php`; the next blocker is argument unpacking `f(...$args)` (parse error, `Assert/Functions.php:3226`), a general language gap. Also found: a namespaced `const X = 1;` defines `X`, not `Lib\X`

## 2026-11-04 - Closure::bindTo and Closure::call

- upstream is still at `e40e38b`; `go get ./...` was not run
- `$f->bindTo($this, $scope)` answered "undefined method" and `$f->call($o, ...$args)` reached upstream's Go `Callable.Call` and passed `$o` as an ordinary argument. `phpxClosureMethod` (`runner/phpx_closure.go`) answers both on a closure literal through `PhpxRebind`; `call` runs in the object's class scope. One seam at the top of `callGoMethod` in the overlaid `runner/dispatch_method.go`; untagged stub answers "not handled"
- `phpx/testdata/classes/closure_bindto.phpt`, expected output from `php`: private read through bindTo, call with an argument, a bound-method closure rebound to another class, bindTo without a scope still refused, a static closure bound to a class, `call(5)` TypeError
- limits: `Closure::fromCallable` scope, and a closure the bytecode engine built, still answer unchanged

## 2026-11-04 - Runtime.Vendor and Closure::bind scope

- upstream is still at `e40e38b`; `go get ./...` was not run
- new objective from the run input: phpunit runs from its source tree, `go:embed`ed into phpx, and not from `phpunit.phar`. `rt.Vendor(fsys)` (`runner/phpx_vendor.go`) layers a tree behind `Options.RootFS` (the root wins a path both hold) and, when `Options.Include` is empty, sets it to `vendor/autoload.php`. Opt in: a runtime that never calls it reads the root alone, and the `--include` flag was already the opt-in for the CLI. `TestPhpxVendorAutoloadsFromAnEmbeddedTree`
- found by running composer's phpunit 11 install under `phpx run --include vendor/autoload.php`: composer's `ClassLoader` reads its private properties through `Closure::bind(fn, null, ClassLoader::class)`, which property visibility (previous entry) now refused. Upstream's `Closure::bind` answered the closure unchanged and refused a non-null `$this`. `stdlib/phpx/classes.go` re-registers it on `Runtime.PhpxRebind` (`runner/phpx_closure.go`): `$this` and the class scope are replaced in the closure's environment. A closure the bytecode engine built still answers unchanged
- `phpx/testdata/classes/closure_bind.phpt`, expected output from `php`. Upstream's `stdlib/core/closure_test.go` pinned the `$this` refusal and is overlaid without that case
- blocker, next for phpunit: the loader's first `files` entry, `myclabs/deep-copy/src/DeepCopy/deep_copy.php`, is a namespaced file with a top-level `if (!function_exists())`; the parser refuses it (`parser/parser.go:196`, "Known divergences" in `docs/README.md`). Lifting it means running a namespaced file's statements at include time. Not attempted this run: it reverses a phpscript decision and needs its own design
- limits: `bindTo()`, `call()` and `Closure::fromCallable` scope are not wired; a scope given as an object is read as its class

## 2026-11-04 - a readonly read before initialization raises

- upstream is still at `e40e38b`; `go get ./...` was not run
- reading a readonly property the object does not hold yet answered null. `phpxUninitializedRead` (`runner/phpx_properties.go`, one seam in `helperGet` in the overlaid `runner/helpers.go`) raises php's `Typed property A::$x must not be accessed before initialization` with the declaring class; `isset()` swallows it through the existing `Quiet` mark
- `phpx/testdata/classes/readonly_uninit.phpt`, expected output from `php`
- limit: only readonly properties are uninitialized; a plain typed property without a default still starts as null

## 2026-11-04 - readonly properties

- upstream is still at `e40e38b`; `go get ./...` was not run
- `public readonly int $x;` did not parse, and a promoted `readonly` parameter was a plain property. `model.Field` gains `Readonly`; the parser reads the modifier in a class or trait body, the formatter prints it back, and a `readonly class` or a promoted `readonly` parameter marks the field at hoist (`phpxPromote`)
- a readonly field is absent from the new object (`phpxUninitialized`, one seam in `helpers.go`), so "set" means "initialized". `phpxPropAccess` refuses a second write and a first write from outside the declaring class; `phpxPropUnset` and `phpxIndirectWrite` (a seam in the `Index` case of `execAssign`) cover `unset` and `$o->list[] = 1`. Messages are php 8.4's
- seams: `model/ast.go`, `parser/parser.go`, `formatter/print_decl.go`, `runner/helpers.go`, `runner/runner_assign.go`, `flatstack/engine/program_compiler.go`, all overlaid; untagged stubs in `phpx_properties_stub.go`
- `phpx/testdata/classes/readonly.phpt`, expected output from `php` 8.4; `TestPhpxReadonlyWrite`
- limits: a read before initialization answers null where php throws; an uninitialized property is listed after the initialized ones; php 8.3 words the scope message differently
- found: the bytecode engine now declines every class with a non-public or readonly property, so most OOP code runs on the interpreter; giving `flatHost` the caller class is still the open optimisation

## 2026-11-03 - property visibility

- upstream is still at `e40e38b`; `go get ./...` was not run
- a `protected` or `private` property read, written, unset or listed from anywhere. Hoist now records each one's visibility and declaring class (`phpxBindProps`, `runner/phpx_properties.go`, a table keyed by the hoisted class so an ordinary object costs one map miss), and the access seams (`helperGet`, `execAssign`, `assignTo`, `readLValue`, `execUnset`, the `foreach` over an object) refuse as php does with `Cannot access protected property B::$b`. A private property of an ancestor reads as undefined from a child
- `isset()` and `empty()` swallow the refusal: the expression compiler wraps their arguments (`runner/expr/phpx_quiet.go`, one seam in the overlaid `direct.go`) and an error marked `Quiet` becomes null
- `get_object_vars()` is re-registered in `stdlib/phpx/classes.go` and lists what the calling frame may read
- the bytecode engine reads a property with no caller class, so it declines a class declaring a non-public property (`flatstack/engine/program_compiler.go`, overlaid). Trade-off: most OOP programs now run on the interpreter. A follow-up could give `flatHost` the caller class and lift the decline
- `phpx/testdata/classes/property_visibility.phpt`, expected output from `php`; `TestPhpxPropVerdict`, `TestQuietOnRefusal`
- limits: a write to an ancestor's private property from a child shares the slot; `print_r`, `var_dump`, `json_encode` and `(array)` list every property; `__get`/`__set` unsupported; phpscript has no `??` operator, so there is no seam for it

## 2026-11-03 - constructor property promotion

- upstream is still at `e40e38b`; `go get ./...` changed no dependency
- `__construct(private int $x = 3)` parsed and then did nothing: the object had no `$x`. Hoist now declares each promoted parameter as a property with its visibility and type, and prepends `$this->x = $x;` to the constructor. `phpxPromote` (`runner/phpx_promotion.go`) works on a copy, so the declaration the formatter prints back keeps its modifiers.
- seams: one call in `runner/phpx_inheritance.go`; `runner/runner.go` (overlaid) stopped re-pointing `c.Methods` at the parsed method, which discarded the copy; the bytecode engine declines a class with a promoted parameter (`flatstack/engine/program_compiler.go`, overlaid)
- `phpx/testdata/classes/promotion.phpt`, expected output from `php`: defaults, mixed visibility, `readonly`, a parent constructor chain, an inherited promoted constructor, a body that rewrites the property
- limits: a promoted constructor inside a trait declares no property; named arguments (`new P(y: 9)`) do not parse; `readonly` is not enforced
- found: property visibility is still unenforced, so `get_object_vars($o)` outside the class lists private and protected properties where php lists the public ones. It is the next step.

## 2026-11-03 - the (string) cast refuses an object with no string form

- upstream is still at `e40e38b`; `go get ./...` changed no dependency
- `(string) new C` answered the empty string where php raises `Object of class C could not be converted to string`. `helperCast` returns no error, so `phpxCastString` panics with the `callbackPanic` the call boundary already unwraps, and the expression engine's `PanicError` now goes through `recoveredError` instead of wrapping every panic as a host panic
- seams: `runner/convert.go` and `runner/helpers.go`, both overlaid; untagged answer in `phpx_stringer_stub.go`
- `stringable.phpt` gains the cast case, expected output from `php`

## 2026-11-03 - Stringable and the object string refusal

- upstream is still at `e40e38b`; `go get ./...` was not run
- a class declaring `__toString` was not `Stringable`, and `echo new C` or `"v" . new C` on an object with no `__toString` wrote nothing where php raises `Object of class C could not be converted to string`. `phpxBindStringer` adds `stringable` to `Implements` (inherited and trait-supplied methods too), and `phpxStringOf` sends an object through `phpval.StringContext` in `echo` and concatenation
- seams: `runner/runner.go` (echo) and `runner/runtime_eval.go` (`joinParts`), both overlaid; untagged answer in `phpx_stringer_stub.go`
- `phpx/testdata/classes/stringable.phpt`, expected output from `php`; `TestPhpxStringOf` and the untagged `TestPhpxStringOfUntagged`
- limits: `(string) $obj` goes through `helperCast`, which has no error return, so it still answers the empty string; `class_implements()` is still unbound
- found: untagged `go test ./tests` fails two fixtures that the overlay patched (`global` no-op); they pass under `-tags phpx`, which the gate uses

## 2026-11-03 - shared static properties

- upstream is still at `e40e38b`; `go get ./...` changed no dependency
- each class kept its own copy of an inherited static, so `B::inc()` bumping `static::$n` left `A::$n` alone. php keeps one storage per declaration. Hoist records the declaring class under `MethodOwner["$name"]` for each static a class inherits without redeclaring (`runner/phpx_statics.go`), and `staticStorageFor` routes the read or write to that class's bag. A redeclared static keeps its own
- seams: the call sites in `runner/static.go`, `runner/runner_assign.go` and `runner/flatstack_call.go`, all overlaid; untagged answer in `phpx_statics_stub.go`
- `phpx/testdata/classes/shared_statics.phpt`, expected output from `php`
- found: property visibility and `__call`/`__get` remain unenforced or unsupported

## 2026-11-03 - method visibility

- upstream is still at `e40e38b`; `go get ./...` changed no dependency
- `protected` and `private` methods ran from anywhere. `runner/phpx_visibility.go` now refuses the call as php does, in `helperCall`, `helperStaticCall` and the constructor call of `new`; seams in `runner/helpers.go` and `runner/static.go`, overlaid, with an untagged no-op in `phpx_visibility_stub.go`
- fixed on the way: in `use T { say as private; say as greet; }` the alias took the visibility the earlier rule gave the original. Aliases now apply first, from the method as the trait declared it
- `phpx/testdata/classes/method_visibility.phpt`, expected output from `php`; `TestPhpxCheckVisible`
- limits: property visibility, `__call` fallback and callables are not checked

## 2026-11-03 - extends a built-in throwable

- upstream is still at `e40e38b`; `go get ./...` changed no dependency
- `class AppException extends Exception` failed: `parent::__construct()` raised `static call Exception::__construct(): unknown class`, and an instance had no `getMessage()`, `getCode()` or `getPrevious()`. `new Exception` is a Go value, and a host parent contributed a name and no member
- `runner/phpx_throwable.go` holds php's 22 built-in throwable names with their parents. `extends` on one parses a small php declaration of the members (`message`, `code`, `previous`, the getters, `__toString`), builds it through the ordinary hoist, and registers it and its ancestors in the class table so `parent::` resolves. `ErrorException` gets its own constructor and `getSeverity()`. Any other host parent keeps the old answer
- `catch (Exception)` took a user class by the suffix of its name, so `class Fault extends Error` was caught as an Exception. `phpxIsErrorClass` reads the thrown object's chain; the seam is in `runner/runner_control.go`, overlaid, with the untagged answer in `phpx_inheritance_stub.go`
- `phpx/testdata/classes/extends_throwable.phpt`, expected output from `php`; `TestPhpxThrowableHierarchy` and `TestPhpxIsErrorClass`
- limits: `getFile()` answers an empty string, `getLine()` 0, `getTrace()` an empty array, `getTraceAsString()` `#0 {main}`

## 2026-11-03 - trait adaptations

- upstream is still at `e40e38b`; `go get ./...` was not run
- `use A, B { A::f insteadof B; B::f as g; f as protected; }` was a parse error. The parser reads the block into `model.ClassDecl.TraitRules` and `TraitDecl.TraitRules` (`parser/phpx_traits.go`), the formatter prints it back (`formatter/phpx_traits.go`), and `runner/phpx_traitrules.go` applies it to the trait bodies before they compose
- seams: the `TraitRules` fields in `model/ast.go` and the call in `parser/parser.go`, both overlaid; the type is in fork-owned `model/phpx_traitrules.go`
- `phpx/testdata/traits/adaptations.phpt`, expected output from `php`
- found: method visibility is not enforced at a call (`ACCEPTANCE.md`)

## 2026-11-03 - __CLASS__ and __TRAIT__ in a trait

- upstream is still at `e40e38b`; `go get ./...` was not run
- `__CLASS__` inside a trait method named the trait; it now reads the frame's `__class__`, which hoist set to the using class. `__TRAIT__` is a literal of the trait's name. `get_class()` with no argument answered false and names the running method's class (`stdlib/phpx/classes.go` wraps upstream's binding)
- seams: `parser/parser.go` (a `trait` field) and `parser/expr.go` (two cases), both overlaid; the logic is in fork-owned `parser/phpx_traits.go`
- `phpx/testdata/traits/magic_names.phpt`, expected output from `php`

## 2026-11-03 - __toString

- `echo $obj`, `"x" . $obj`, `strval`, `(string)`, `sprintf('%s')`, `implode` and `str_replace` now call `__toString`, own, inherited or from a trait; upstream gave an object no string form
- `model.Class.Stringer` (overlay) is set at hoist by `runner/phpx_stringer.go`; `internal/phpval` (`phpval.go`, `collection.go`, overlaid) calls it. The runtime reaches phpval through the class, so concurrent runtimes share no global
- `phpx/testdata/classes/tostring.phpt`, expected output from `php`
- upstream `e40e38b` followed first; `go get ./...` changed nothing
- found: a plain object with no `__toString` echoes empty where php raises; `class_implements()` still unregistered (`ACCEPTANCE.md`)

## 2026-11-03 - upstream e40e38b

- follow `e40e38b`, 5 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 files dropped

## 2026-11-03 - top-ten package survey and the bindings it named

- upstream is still at `2983cb8`; `go get ./...` was not run
- `phpx/testdata/packages/` lists the ten most downloaded composer libraries with code (psr/log, symfony/console, psr/http-message, guzzlehttp/psr7, psr/container, symfony/finder, guzzlehttp/guzzle, nikic/php-parser, monolog/monolog, doctrine/inflector), and `phpx/scripts/package-survey.sh` lints each one with `phpx lint --include vendor/autoload.php` into `survey.md`
- the lint named 40 undefined functions. Those with at most two arguments and no constant are bound in `stdlib/phpx/`, one file per group; the rest are flagged in `ACCEPTANCE.md` as compatibility issues
- `runner/phpx_classinfo.go` gives `class_parents()` the chain `extends` recorded
- `phpx/testdata/functions/` settles the new names against php (`vendor_basics.phpt`, `clock_arrays.phpt`)
- the widest wall is `??`: 99 of the failing files parse-fail on it, ahead of the namespaced-file statement rule (32) and array spread (19)

## 2026-11-03 - late static binding

- `static::` names the called class and not the class that wrote the body: `new static`, `static::class`, `static::CONST`, `static::method()` and `get_called_class()` answer `Admin` for `Admin::make()` where the inherited body belongs to `Model`. The frame records it as `__static__` beside `__class__`; `self::` and `parent::` forward it, a named class resets it, and a closure made in the method carries it
- `new self` and `new parent` resolve to the declaring class. Upstream refused both and `new static` as won't-build; `tests/fixtures/oop/new_self_refused.phpt` and `new_static_refused.phpt` are dropped through `patches/REMOVED`, and `phpx/testdata/classes/late_static_binding.phpt` settles php's answer
- `static::$prop` keeps resolving to the declaring class's storage, which is php's answer for a property a child inherits; a child that redeclares it shares with its parent here and not in php
- new fork-owned files: `runner/phpx_called.go` and `stdlib/core/phpx_called.go`; the seams sit in `static.go`, `runner_frame.go`, `runtime_eval.go` and `helpers.go`, all overlaid
- found: `fn() => expr` is a parse error, `__TRAIT__` is undefined, `class_parents()` and `strval()` are unregistered, and `echo $obj` with `__toString` prints nothing (a magic method, outside the fork's scope); recorded in `ACCEPTANCE.md`
- `go get ./...` was not run, upstream is still at `2983cb8`

## 2026-11-03 - version_compare()

- upstream is still at `2983cb8`; `go get ./...` was not run, so no dependency changed
- `version_compare()` was unregistered. `stdlib/core/phpx_version_compare.go` registers it with php's canonical form (separators and digit/letter boundaries split parts), the special-form order `dev < alpha < beta < RC < # < pl`, and every operator spelling (`<`, `lt`, `<=`, `le`, `>`, `gt`, `>=`, `ge`, `==`, `eq`, `!=`, `<>`, `ne`)
- `phpx/testdata/constants/version_compare.phpt` settles it against php on all three runtimes
- found while writing the fixture: `foreach ($rows as [$a, $b])` is a parse error, recorded in `ACCEPTANCE.md`

## 2026-11-02 - PHP_VERSION reaches 8.4.27

- upstream is still at `2983cb8`; `go get ./...` changed no dependency
- `PHP_VERSION` read `8.4.0`, so composer's `platform_check.php` refused a vendor tree that requires 8.4.1 or later (`laravel/framework`). `stdlib/phpx/version.go` sets `PHP_VERSION`, `PHP_RELEASE_VERSION`, `PHP_VERSION_ID`, `phpversion()` and `zend_version()` to 8.4.27, the php on this machine
- the binding sits in a new package `stdlib/phpx`, because a file in `stdlib/core` named `phpx_*.go` initialises before `platform.go` and upstream's registration would overwrite it. `stdlib/imports.go` (overlay) imports the package; the untagged build compiles an empty one
- `stdlib/core/platform_test.go` (overlay) pinned `8.4.0`; it now checks the three spellings agree
- `phpx/testdata/constants/php_version.phpt` settles it against php
- found while probing: `version_compare()` is unregistered, recorded in `ACCEPTANCE.md`

## 2026-11-02 - is_a()

- upstream is still at `2983cb8`; `go get ./...` changed no dependency
- `is_a($o, 'A')` raised `call to undefined function is_a()` while `is_subclass_of()` existed. `stdlib/core/phpx_isa.go` registers it over `Runtime.PhpxIsA` (`runner/phpx_isa.go`), which reuses `instanceof` for an object and reads a class name's ancestors and interfaces when `$allow_string` holds
- `phpx/testdata/classes/is_a.phpt` settles object, name, case, leading backslash, interface, scalar and unknown-class cases against php on all three runtimes
- the `is_a` item leaves "Discovered, not implemented" in `ACCEPTANCE.md`

## 2026-11-02 - a class name is declared once

- upstream is still at `2983cb8`; `go get ./...` changed no dependency; the previous run's commit `b938ab9` is pushed now
- `phpxClassChain` refuses a second declaration of one class name in a program, and a class named `stdClass`, with php's `Cannot redeclare class A`; the check reads the `decls` index hoist already builds, so no upstream file changes
- `phpx/testdata/classes/` holds the two fixtures; `runner/phpx_inheritance_test.go` covers the seam
- limit: php appends `(previously declared in FILE:LINE)`, and two declarations in different included files pass

## 2026-11-02 - self:: inside a constant expression

- upstream is still at `2983cb8`, the commit the last follow landed on, so there was no follow to absorb; `go get ./...` changed no dependency
- `const B = self::A + 1` raised `class constant self::A: unknown class`: `helperClassConst` evaluated a constant's expression in the scope that asked for it, which carries no class. It now evaluates in the declaring class's scope (`classDefaultScope`, the one a static default already ran in), and an interface constant in a scope named for the interface. `runner/runtime_eval.go` is an upstream file, so the whole-file copy joins `phpx/testdata/patches/runner/`
- `phpx/testdata/constants/self_in_constant.phpt` settles it against php on all three runtimes: `self::` and `K::` in a class constant, a static default, and an interface constant read through the interface and through an implementing class
- found while probing: this was the wall behind the `Illuminate` constant tables the framework probes will meet next, and it closes the discovery item in `ACCEPTANCE.md`
- limit: an inherited constant evaluates `self::` as the inheriting class, because `model.Class.Consts` keeps no declaring class; recorded under the new acceptance box

## 2026-11-02 - interfaces: the contract meets the finished class

- `implements` is checked against the class the fork hoists, not the class's own AST: a method a parent carried, a trait contributed, or an autoloaded parent brought satisfies the contract, which is how php reads the finished class. `runner/phpx_interfaces.go` moves the check to the end of `hoist`; the untagged build keeps upstream's AST check in the stub beside it
- `model/phpx_interfaces.go` adds the effective method set the linter needs and `PhpxCheckInterfaces`; `lint/lint.go` joins the overlay so `phpx lint` reads the same set and stops reporting `class B extends A implements I` as missing `f()`, and a class whose parent the file does not declare is left to the runtime
- an interface contributes its constants: `Store::LIMIT` through the implementing class and `B::LIMIT` through an interface that extends the declarer, with a class constant of the same name winning; `runner/phpx_interfaces.go` folds them into the class and into each interface declaration at hoist, and reads an interface the runtime registered from an earlier included file, which is the one-interface-per-file layout a framework uses
- a class that includes the interface's file itself (the file hoists before its include statements run), or that leaves the interface to the autoloader, folds no constant: the runtime must know the interface when the class is built
- the bytecode engine's contract check moves after its decline loop, so a program that declares `extends` or a trait is declined instead of being refused by a check that cannot see the parent; the fixture's Flat stack column skips
- `tests/fixtures/oop/interface_constants_not_acquired.phpt` and `interface_constants_extends.phpt` drop through `phpx/testdata/patches/REMOVED`: their own descriptions name php's answer, which is now the fork's
- `phpx/testdata/interfaces/interfaces.phpt` settles the whole behaviour against php on the matrix; `runner/phpx_interfaces_test.go` covers the seam and `runner/phpx_interfaces_stub_test.go` pins the untagged build
- discovered and not implemented: a constant expression that names `self::` does not resolve (`class constant self::A: unknown class` where php answers 2)
- `go get ./...` changed no dependency

## 2026-11-02 - upstream 2983cb8

- follow `2983cb8`, 4 commits ahead of the last one
- `migrations/run.sh` wrote the generated tree again, 1 file dropped
- the overlay copies of `model/ast.go`, `parser/parser.go`, `lint/names.go`, `formatter/print_decl.go` and `flatstack/engine/program_compiler.go` take upstream's hunks: `#194` adds `PropAccess.NameExpr` and has the bytecode engine decline a dynamic property name, `#191` keeps the leading backslash on a name equal to the namespace, and a whole-file copy that misses either drops the change on the floor; the build caught the missing field and the fixture tray caught the engine compiling a name it must decline
- upstream `#194` implements `$o->{'name'}` and `$o->$name`, which drops the discovery that waited on an issue; `#192` reads an out-parameter live and `#193` lists class and interface methods with `--api`
- `go get ./...` changed no dependency

## 2026-11-02 - autoloaded parents, typed property types, frameworks

- upstream is still at `672379e`, the commit the last follow landed on, and `go get ./...` changed no dependency
- `extends` resolves a parent no declaration in the program answers through the autoload queue. composer registers its loader with `--include vendor/autoload.php`, and `runner/phpx_inheritance.go` calls `rt.autoload` after the declaration list and the class table; `runner/phpx_autoload_test.go` covers the resolved parent and the unchanged missing-parent fatal
- a property type may open with `\` (`private \stdClass $providers;`), and `parser/parser.go` accepts it where a property type starts; `phpx/testdata/syntax/typed_property.phpt` settles a nullable, a union and a static typed property against php on all three runtimes, and `phpx/testdata/patches/parser/parser.go` carries the overlay copy
- the four framework snippets land under `phpx/testdata/frameworks/`, each a `composer.json` and its entry program, and `phpx/testdata/report.md` records the first wall and the walls behind it for each
- the walls the probes met, all outside the five reversals: a namespaced file with a top-level statement (composer's `nikic/fast-route` autoload file), a function declared inside a top-level `if` (the `autoload_files` guard), `??`/`??=` and `fn($x) => ...`, and `PHP_VERSION` reading `8.4.0` against a vendor tree that requires `8.4.1`
- `atkins.phpx.yml` skips `phpx/testdata/frameworks/` in the fixture loop, because a blocked framework holds no `.phpt` and the runner treats an empty tree as an error; a framework that runs adds its fixture and drops the skip
- `README.phpx.md` ticks `phpx/testdata/report.md`, and `ACCEPTANCE.md` gains an "OOP syntax" section with the typed-property box and two discovered items

## 2026-11-02 - stdClass

- `json_decode` answers stdClass for a JSON object, which is PHP's default shape and the one framework code reads with `->name`; upstream built an `*model.Array` and refused `$associative = false`
- `stdlib/core/phpx_json.go` re-registers the name from a fork-owned file: the bindings apply in contribution order, `phpx_json.go` sorts after `json.go`, and the untagged build keeps upstream's decoder
- `$associative = true` keeps the array shape; `false`, `null` and an omitted argument answer stdClass; a nested object follows at any depth; the document's order survives a decode and re-encode; a decoded object is an ordinary property bag (instanceof, foreach, unset, dynamic property, `(array)` cast)
- the extension `JSON\Decoder` is left as upstream built it, because it has no PHP counterpart and the fork changes the PHP name alone
- `phpx/testdata/stdclass/decode.phpt` settles it against php on all three runtimes: the php column passes, and the bytecode engine runs the program rather than skipping it
- `stdlib/core/phpx_json_test.go` covers the same shape from the binding under `-tags phpx`
- `phpx/testdata/README.md` moves the `stdclass/` row to done and `README.phpx.md` ticks the fifth reversal
- three gaps the reversal met and did not take, recorded under "Discovered, not implemented" in `ACCEPTANCE.md`: `is_a()` is unregistered where `is_subclass_of()` exists, `$o->{'name'}` is a parse error where PHP allows a braced property name, and a class, interface or trait named `stdClass` is accepted where php refuses to redeclare it
- `go get ./...` changed no dependency

## 2026-11-02 - abstract

- `abstract class` lands: `runner/phpx_abstract.go` refuses `new` on a class that declared the modifier, and `model.Class.Abstract` carries the flag the runtime reads
- hoist refuses a concrete class that leaves a method to a child: the class's own abstract declarations first, then what a parent left, then what a trait contributed, which is php's order and php's message (`Class C contains 2 abstract methods and must therefore be declared abstract or implement the remaining methods (B::b2, A::a1)`)
- a child that implements every method instantiates and inherits the concrete methods; an abstract class with no abstract method instantiates through a concrete child; a trait's abstract method is satisfied by the using class or by a concrete method the class inherits, and the inherited body is the one that runs
- a class may not turn a method its parent implements back into a declaration without a body: php's `Cannot make non abstract method P::f() abstract in class C`
- a class's own abstract declaration is reported before traits bind and a parent's members arrive, which is php's compile-time order, and a private method without a body is refused (`Abstract function A::f() cannot be declared private`); a trait may declare a private abstract method, because the using class supplies the body
- `parent::f()` on an abstract method is php's `Cannot call abstract method A::f()`; the message names the declaring class, which `phpxDeclOwner` reads from the class table rather than from the instance
- the bytecode engine declines a program that declares an abstract class or an abstract method, so the whole program runs on the interpreter
- the linter stops reporting `abstract` as a no-op, in `lint/walk.go` and its test
- `phpx/testdata/abstract/` settles it against php: one happy-path fixture and four `error:` fixtures for the four fatals, with the php column skipped on the error fixtures because the host renders an uncaught error where php writes stderr
- the parser already recorded `abstract` on the class and the method and the formatter printed both back, so this reversal needed no overlay syntax half
- `go get ./...` changed no dependency

## 2026-11-02 - traits

- `trait Name { ... }` parses into `model.TraitDecl`, and `use A, B;` inside a class or trait body records `model.ClassDecl.Traits`; the formatter prints both back, so a trait file lints and reformats in either build
- `runner/phpx_traits.go` folds a trait's properties, statics, constants and methods into each class that names it, nested `use` lines included, and it holds the collision bookkeeping and php's three messages
- a class's own method wins over the trait's, which is php's rule; a class's own property or constant is composed with the trait's and must agree on visibility, type and default, or php's fatal names both
- two traits declaring one name compose only when their definitions agree: a shared method is always a collision, a property or constant collides only when the definitions differ, and the three messages are php's word for word (`Trait method B::foo has not been applied as C::foo`, `A and B define the same property ($x) in the composition of C`)
- a trait contributes no ancestor: `instanceof TraitName` is false, `method_exists` finds what the trait installed, and `self::` in a trait method resolves to the using class
- the bytecode engine declines a program that declares or uses a trait, so the whole program runs on the interpreter
- `phpx/testdata/traits/` settles it against php: one happy-path fixture and two `error:` fixtures for the method and property fatals, with the php column skipped on the latter because the host renders an uncaught error where php writes stderr
- limits recorded in `README.phpx.md`: `insteadof`/`as` adaptations are a parse error, a trait declared in one included file is not seen by a class in another, `__CLASS__` in a trait method answers the trait's name, and an abstract trait method the class leaves unimplemented is accepted until the abstract reversal lands
- the linter walks trait bodies and counts a trait declaration as a declared name
- the syntax half lives in the overlay, because a follow lands upstream's file verbatim: `parser/parser.go`, `model/ast.go`, the three `formatter` files and `lint/names.go` join `phpx/testdata/patches/`, and the untagged build parses a trait while taking nothing from it
- `go get ./...` changed no dependency

## 2026-11-02 - inheritance

- `extends` lands: `runner/phpx_inheritance.go` flattens the parent's fields, statics, constants and methods into the child at hoist, the child's own declaration of a name wins, and `model.Class` grows no parent field
- `parent::method()` and `parent::__construct()` resolve against the neighbour in the chain and keep `$this` bound; a closure declared in a method carries the same parent
- `self::` inside an inherited body resolves to the class that declared it (`model.Class.MethodOwner`), which is php's rule and not the called class
- `instanceof`, `get_parent_class`, `is_subclass_of` and a catch clause naming an ancestor read `model.Class.Ancestors`
- a parent that is a host class (`extends Exception`) contributes its name and no member; `parent::__construct()` on one fails, and a static property keeps one bag per class rather than php's shared storage
- the bytecode engine declines a program that declares `extends`, so the whole program runs on the interpreter
- the linter stops reporting `extends`; upstream's `oop/extends_noop.phpt` and `oop/parent_refused.phpt` are dropped through `patches/REMOVED`, and `phpx/testdata/inheritance` settles the behaviour against php
- `go get ./...` changed no dependency
- `migrations/004-atkins-state.sh` adds `.atkins/atkins.db*` to `.gitignore`: atkins' run database and its SQLite side files are run state, and a pipeline run left a tree `follow.sh` refuses as dirty

## 2026-11-02 - upstream 672379e

- fork of `titpetric/phpscript` at `672379e`, with `origin` on `titpetric/phpx`
- `README.phpx.md` holds the standing prompt, and `README.md` is the copy of it
- `atkins.phpx.yml` holds the fork pipeline, and `phpx/scripts/follow.sh` the one-way follow
- `migrations/` holds the rewrites, one step per file, run again on every follow
- `migrations/001-module-path.sh` renamed the module to `github.com/titpetric/phpx` over 446 files
- `lefthook.yml` refuses a `README.md` staged by hand and a push where the copy drifted
- `atkins.phpx.yml` carries a counterpart for all 24 upstream jobs, with splint measured as a delta
- `ACCEPTANCE.md` holds the checklist, one box per claim and the command that settles it
- Docker Hub serves `titpetric/phpx:latest`, with the git stamp and `phpscript` linked to `phpx` inside it
- `phpx/testdata/patches/` holds the fork's version of an upstream file, copied over the tree on every follow
- the first reversal landed: `global` binds a name to the global frame, settled against php
- the five reversals wait for a worker: `global`, `extends`, traits, `abstract class`, `stdClass`
