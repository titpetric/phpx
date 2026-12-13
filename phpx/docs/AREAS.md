# Areas

Every area of the tree, what it holds, and the measure that says whether it works. A follow takes upstream's files verbatim and leaves `phpx/` alone, so this page is the fork's own map of a tree that moves under it. A row whose measure is a command names the command that settles it.

## The runtime

| Area        | Path                        | What it holds                                  | Measured by                                                                    |
|-------------|-----------------------------|------------------------------------------------|--------------------------------------------------------------------------------|
| Parser      | `parser/`                   | the PHP grammar and the fork's syntax overlays | `phpx test --matrix ./tests/...`                                               |
| Model       | `model/`, `modelutil/`      | the AST, the class shape, copy on write        | `go test -tags phpx ./model/ ./modelutil/`                                     |
| Runner      | `runner/`                   | the interpreter, dispatch, the fork's seams    | `go test -tags phpx ./runner/`                                                 |
| Expressions | `runner/expr/`              | the evaluation of expressions and assignments  | `go test -tags phpx ./runner/expr/`                                            |
| Coverage    | `runner/coverage/`          | the statement table and the profile it renders | `go test -tags phpx ./runner/coverage/`                                        |
| Flat stack  | `flatstack/`                | the bytecode engine and its fallback rule      | `go test -tags phpx ./flatstack/...`, [FLATSTACK-WALLS.md](FLATSTACK-WALLS.md) |
| Formatter   | `formatter/`                | printing a program back                        | `go test -tags phpx ./formatter/`                                              |
| Linter      | `lint/`                     | the rules a program has to satisfy             | `go test -tags phpx ./lint/`                                                   |
| List        | `list/`                     | the job target listing                         | `go test -tags phpx ./list/`                                                   |
| Annotations | `annotations/`              | the source annotations the runtime reads       | `go test -tags phpx ./annotations/`                                            |
| Command     | `cmd/phpscript/`, `main.go` | the `phpx` command and its subcommands         | `go test -tags phpx ./cmd/...`                                                 |
| Toolchain   | `toolchain/`                | install, test, update and use                  | `go test -tags phpx ./toolchain/...`                                           |
| Internal    | `internal/`                 | `phpval`, `apidoc`, `testutil` and the tables  | `go test -tags phpx ./internal/...`                                            |
| Telemetry   | `telemetry/`                | spans and the trace a run may emit             | `go test -tags phpx ./telemetry/`                                              |
| Tests       | `tests/`                    | the fixtures and the integration harness       | `go test -tags phpx ./tests/...`                                               |

## The standard library

`stdlib/ps` is one package. `ps.Areas` names every area and its installer, `stdlib/ps/bindings` registers them from its `init()`, and `stdlib/go/<path>` binds one Go package. A binding registers under `Runtime\PS\<Area>` or `Runtime\Go\<Path>`, and the generated reference lists every name. A fork file beside an area is named `phpx_*.go`. `migrations/006-ps-package.sh` moves one there when upstream collapses an area directory.

| Area        | Files under `stdlib/ps/`                | PHP surface                                  |
|-------------|-----------------------------------------|----------------------------------------------|
| `core`      | `arrays*.go`, `strings*.go`, `lang.go`, `json*.go`, `output*.go`, `math.go` | strings, arrays, math, JSON, output |
| `compat`    | `compat.go`, `buffers.go`, `datetime.go`, `regex*.go` | `ob_*`, clock and date, `preg_*`  |
| `files`     | `files_*.go`, `dir.go`, `path.go`, `read.go`, `write.go`, `stream*.go`, `csv.go`, `upload.go` | streams, paths, the filesystem |
| `runtime`   | `runtime_go.go`                         | `phpversion`, `gc_status`, `function_exists` |
| `crypto`    | `hash.go`, `random.go`, `password.go`, `apr1.go`, `argon2.go`, `derive.go`, `identifiers.go` | hashes and random bytes |
| `http`      | `client.go`, `server.go`, `request.go`, `response.go`, `mux.go`, `sapi.go`, `tracker.go` | requests, responses, cookies |
| `database`  | `database*.go`, `dsn.go`, `pdo.go`, `query.go`, `open.go`, `migrate.go` | PDO over the drivers it lists |
| `session`   | `session*.go`, `storage_*.go`           | `$_SESSION` and its storage                  |
| `mail`      | `mail*.go`, `message.go`, `provider.go` | `mail()` and the message shape               |
| `time`      | `datetime.go`                           | `DateTime`, `DateInterval`, `DatePeriod`     |
| `auth`      | `auth*.go`, `format.go`, `user.go`      | password hashing and verification            |
| `pexec`     | `pexec.go`, `exec.go`, `escape.go`      | process execution                            |
| `info`      | `info.go`                               | `phpinfo` and the ini surface                |
| `internals` | `internals_bindings.go`                 | reflection and the engine's own tables       |
| `span`      | `span.go`                               | telemetry spans                              |
| `gd`        | `image.go`, `color.go`, `draw.go`, `drawable.go` | images, behind a build tag          |
| Go areas    | `stdlib/go/`                            | one file per Go package, bound as itself     |

## The fork's own areas

| Area              | Path                                                                                    | What it holds                                            |
|-------------------|-----------------------------------------------------------------------------------------|----------------------------------------------------------|
| Fork bindings     | `stdlib/px/phpx/`                                                                       | the classes and functions the fork adds, such as streams |
| Fork ps files     | `stdlib/ps/phpx_*.go`                                                                   | the fork's part of an area: verbs, buffers, wrappers, hashes, process |
| Prelude           | `runner/phpx_prelude/`                                                                  | PHP source the runtime declares before a program runs    |
| Overlays          | `phpx/testdata/patches/`                                                                | the upstream files a fork change has to edit             |
| Reversal fixtures | `phpx/testdata/`                                                                        | one folder per reversal, settled against php             |
| Framework shims   | `phpx/testdata/frameworks/`                                                             | one composer tree per library, run in phpunit            |
| Consumer apps     | `phpx/testdata/apps/`                                                                   | the five-app measure                                     |
| Upstream suites   | `phpx/testdata/upstream/`                                                               | a library's own suite under php and phpx                 |
| PHPUnit measure   | `phpx/testdata/phpunit/`                                                                | nine test files compared between php and phpx            |
| Migrations        | `migrations/`                                                                           | the steps that turn a phpscript clone into phpx          |
| Follow            | `phpx/scripts/follow.sh`                                                                | the one-way integration from upstream                    |
| Reports           | `phpx/docs/TESTING.md`, `phpx/docs/MEASUREMENTS.md`, [report.md](../testdata/report.md) | the current measure and the walls                        |

## Sprints

One row per workflow run that changed the tree. Previous and next name the row before and after, and the next run's row is written when it starts. A run that ends without a commit writes no row.

| Sprint                   | Date       | Head       | Focus                                                                                                                                                                | Previous         | Next             |
|--------------------------|------------|------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------|------------------|
| <a id="sprint-30"></a>30 | 2026-12-06 | `884ae2d3` | akaunting's suite runs, quiet magic, private dispatch, `removeChild`                                                                                                 | 29               | [31](#sprint-31) |
| <a id="sprint-31"></a>31 | 2026-12-07 | `832998bc` | a magic call's named arguments, coverage measured by files                                                                                                           | [30](#sprint-30) | [32](#sprint-32) |
| <a id="sprint-32"></a>32 | 2026-12-08 | `3bf7d665` | the `php_user_filter` base, follows `9538b36f` and `c3383f8f`                                                                                                        | [31](#sprint-31) | [33](#sprint-33) |
| <a id="sprint-33"></a>33 | 2026-12-08 | `79b08842` | the stream filter chain, follow `305488f1`, the compatibility table                                                                                                  | [32](#sprint-32) | [34](#sprint-34) |
| <a id="sprint-34"></a>34 | 2026-12-08 | `0c1bacdc` | `phpx test` over a vendored phpunit, follow `24f314a1`                                                                                                               | [33](#sprint-33) | [35](#sprint-35) |
| <a id="sprint-35"></a>35 | 2026-12-08 | `10ad6b2b` | the five-app measure at the new tip, suite coverage per app                                                                                                          | [34](#sprint-34) | [36](#sprint-36) |
| <a id="sprint-36"></a>36 | 2026-12-08 | `74a6101e` | follow `704ddb75`, dependencies upgraded, the suite re-run at 68.7%                                                                                                  | [35](#sprint-35) | [37](#sprint-37) |
| <a id="sprint-37"></a>37 | 2026-12-08 | `30b6e247` | weak-mode parameters, trait reflection, the flatstack coverage overlay                                                                                               | [36](#sprint-36) | [38](#sprint-38) |
| <a id="sprint-38"></a>38 | 2026-12-09 | `717608e1` | four php surfaces urlhub's vendor reached; its suite at 328 of 357                                                                                                   | [37](#sprint-37) | [39](#sprint-39) |
| <a id="sprint-39"></a>39 | 2026-12-09 | `de4b2601` | a date subclass compares by moment; the five apps re-measured, table rebuilt                                                                                         | [38](#sprint-38) | [40](#sprint-40) |
| <a id="sprint-40"></a>40 | 2026-12-09 | `d41e25c1` | the shorthand ternary runs its left operand once, urlhub's Unit at 162 of 166                                                                                        | [39](#sprint-39) | [41](#sprint-41) |
| <a id="sprint-41"></a>41 | 2026-12-09 | `04592411` | the suite measure divides by the whole app, the destructor list releases                                                                                             | [40](#sprint-40) | [42](#sprint-42) |
| <a id="sprint-42"></a>42 | 2026-12-10 | `d2b66dcd` | the interpreter answers simple expressions directly, four php surfaces                                                                                               | [41](#sprint-41) | [43](#sprint-43) |
| <a id="sprint-43"></a>43 | 2026-12-10 | `5e4a980d` | the union suite profile, 97.8% of urlhub's app; akaunting's 211 MB per case                                                                                          | [42](#sprint-42) | [44](#sprint-44) |
| <a id="sprint-44"></a>44 | 2026-12-11 | `cc818cb9` | a host value is freed with its object; `(*MARK)` in `preg_match`; `self:` and `parent:` labels; `gettimeofday`; `ArrayObject`'s flag constants; `SplFileObject::eof` | [43](#sprint-43) | [45](#sprint-45) |
| <a id="sprint-45"></a>45 | 2026-12-11 | `93994133` | a tmpfile read raises php's end flag; `fputcsv`/`fgetcsv` named arguments; `??=` reads its element once; league/csv's suite reports; four union coverage profiles    | [44](#sprint-44) | [46](#sprint-46) |
| <a id="sprint-46"></a>46 | 2026-12-12 | `0cbb04f2` | follow `e427524f`; upstream's single `stdlib/ps` package, the fork's files moved under it, six lost edits restored as overlays; deps upgraded; 572 ms loop; the five apps and their unions re-measured at the tip; akaunting's whole `Common` tree measured (43 of 53, 18.4% of `app/`) and the three report-path bugs it found fixed; TESTING.md rebuilt around the per-project verdicts | [45](#sprint-45) | [47](#sprint-47) |
| <a id="sprint-47"></a>47 | 2026-12-13 | `89234ccb` | php's stream context surface; the PHP 8.4 response-header pair; a resource prints as php prints one; libc v1.83.2; 557 ms loop; the fork's fixture tree at 299; the PDF path moves to `DOMImplementation` | [46](#sprint-46) | [48](#sprint-48) |
| <a id="sprint-48"></a>48 | 2026-12-13 | `520b0fb4` | the document factory the HTML5 parser builds into; a static property aliases through `&`; a resource is identical only to itself; a constructor's instance survives a later drop; a host ancestor builds its value lazily; the fork's fixture tree at 304; akaunting's whole `Common` at 43 of 53; the PDF render runs, the XLSX export stops at zlib | [47](#sprint-47) |                  |

The next run starts at the row after the last one and updates that row's head and focus. A plan that moves to another run moves to that row, and the row it left says where it went.
