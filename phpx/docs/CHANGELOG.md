# phpx changelog

User requests and the work in flight, newest first. The upstream follows and the
migration steps are in the root [CHANGELOG.md](../../CHANGELOG.md); the measure
each entry cites is in [TESTING.md](TESTING.md), and the areas and sprints are in
[AREAS.md](AREAS.md).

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

Sprint 38 reads the five apps' suites at the tip this sprint leaves, names the
first wall each suite meets, and lands one php-settled fixture per wall. The
compatibility tables in the root README take the new numbers.
