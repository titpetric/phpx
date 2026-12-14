# phpx

The [phpx](https://github.com/titpetric/phpx) project is an automated fork of [phpscript](https://github.com/titpetric/phpscript). To hold fork fidelity, phpx keeps no hand-maintained diff of upstream's files: a follow takes phpscript's tree verbatim and `migrations/` runs again over it, renaming the module path and writing the files the fork owns.

## Is my application compatible?

Five consumer applications and twenty-one library snippets are the current measure. Every file of every app parses, every class php 8.4 loads loads, and every app boots. Four apps answer php's request, and relaticle answers where php 8.4 cannot boot at all. Four of the five suites start: urlhub's suite passes 351 of 357 tests and its union profile covers 526 of the app's 538 statements (97.8%), akaunting's whole `Common` directory passes 45 of 53, 39:25 and covers 3,940 of 21,245 (18.5%), with its `ReportsTest` at 8 of 9, its XLSX export and PDF render running end to end, and its cache counters passing now that the suite runs on the in-process store. Project-management prints php's totals, and erpsaas's 48 all stop at intl before an assertion. relaticle's Pest starts and stops at Pest Browser's sockets call. phpx is not yet a drop-in runtime. The column that says why is the last one.

| Application                                                                           | Stack                            | Parse            | Class load     | Boot | First request            | Own suite                                              | What blocks it                                                          |
|---------------------------------------------------------------------------------------|----------------------------------|------------------|----------------|------|--------------------------|--------------------------------------------------------|-------------------------------------------------------------------------|
| [`relaticle/relaticle`](https://github.com/relaticle/relaticle)                       | Laravel 13, Filament 5, Livewire | 10,355 of 10,355 | 691 of 691     | yes  | 301, php 8.4 cannot boot | Pest starts, stops at Pest Browser                     | php's 8.5 version gate, then `socket_create_listen`                     |
| [`andrewdwallo/erpsaas`](https://github.com/andrewdwallo/erpsaas)                     | Laravel 12, Filament 3           | 8,246 of 8,246   | 399 of 399     | yes  | php's 302                | 0 of 48                                                | intl, before the first assertion                                        |
| [`devaslanphp/project-management`](https://github.com/devaslanphp/project-management) | Laravel 9, Filament 2            | 4,298 of 4,298   | 151 of 151     | yes  | php's 302                | prints php's totals                                    | nothing on this suite                                                   |
| [`realodix/urlhub`](https://github.com/realodix/urlhub)                               | Laravel 13, Fortify              | 6,182 of 6,182   | 51 of 51       | yes  | php's 500, same wall     | 351 of 357; union 526 of 538 (97.8%)                   | intl, a GD-rendered page, a unit helper php fails too                   |
| [`akaunting/akaunting`](https://github.com/akaunting/akaunting)                       | Laravel 10, modules              | 6,588 of 6,588   | 1,085 of 1,085 | yes  | php's 302                | whole `Common` 45 of 53, 39:25; `ReportsTest` 8 of 9; union 3,940 of 21,245 (18.5%) | fileinfo, intl; the one `ReportsTest` error is fileinfo in an export step |

How each number is measured, what a pass means, and where each wall sits: [phpx/docs/TESTING.md](phpx/docs/TESTING.md).

| Library                                                                             | Snippet                                                                   | Tests | php | phpx |
|-------------------------------------------------------------------------------------|---------------------------------------------------------------------------|------:|----:|-----:|
| [slim/slim](https://packagist.org/packages/slim/slim)                               | [an app, routes, middleware, groups](phpx/testdata/frameworks/slim/)      |     5 |   5 |    5 |
| [latte/latte](https://packagist.org/packages/latte/latte)                           | [templates rendered to a string](phpx/testdata/frameworks/latte/)         |     5 |   5 |    5 |
| [laravel/framework](https://packagist.org/packages/laravel/framework)               | [container, collections, `Str`, `Arr`](phpx/testdata/frameworks/laravel/) |     4 |   4 |    4 |
| [filament/filament](https://packagist.org/packages/filament/filament)               | [panel classes and colour support](phpx/testdata/frameworks/filament/)    |     2 |   2 |    2 |
| [twig/twig](https://packagist.org/packages/twig/twig)                               | [templates, inheritance, macros](phpx/testdata/frameworks/twig/)          |     5 |   5 |    5 |
| [league/commonmark](https://packagist.org/packages/league/commonmark)               | [markdown to html, gfm](phpx/testdata/frameworks/commonmark/)             |     4 |   4 |    4 |
| [symfony/yaml](https://packagist.org/packages/symfony/yaml)                         | [parse and dump](phpx/testdata/frameworks/yaml/)                          |     5 |   5 |    5 |
| [nesbot/carbon](https://packagist.org/packages/nesbot/carbon)                       | [dates](phpx/testdata/frameworks/carbon/)                                 |     4 |   4 |    4 |
| [nikic/php-parser](https://packagist.org/packages/nikic/php-parser)                 | [parse and print](phpx/testdata/frameworks/phpparser/)                    |     3 |   3 |    3 |
| [mustache/mustache](https://packagist.org/packages/mustache/mustache)               | [templates](phpx/testdata/frameworks/mustache/)                           |     4 |   4 |    4 |
| [ramsey/uuid](https://packagist.org/packages/ramsey/uuid)                           | [identifiers](phpx/testdata/frameworks/uuid/)                             |     3 |   3 |    3 |
| [league/csv](https://packagist.org/packages/league/csv)                             | [read and write](phpx/testdata/frameworks/csv/)                           |     3 |   3 |    3 |
| [brick/math](https://packagist.org/packages/brick/math)                             | [big numbers](phpx/testdata/frameworks/brickmath/)                        |     3 |   3 |    3 |
| [symfony/string](https://packagist.org/packages/symfony/string)                     | [unicode strings](phpx/testdata/frameworks/symfonystring/)                |     2 |   2 |    2 |
| [egulias/email-validator](https://packagist.org/packages/egulias/email-validator)   | [addresses](phpx/testdata/frameworks/emailvalidator/)                     |     2 |   2 |    2 |
| [vlucas/phpdotenv](https://packagist.org/packages/vlucas/phpdotenv)                 | [environment files](phpx/testdata/frameworks/dotenv/)                     |     2 |   2 |    2 |
| [ramsey/collection](https://packagist.org/packages/ramsey/collection)               | [collections](phpx/testdata/frameworks/collection/)                       |     4 |   4 |    4 |
| [symfony/event-dispatcher](https://packagist.org/packages/symfony/event-dispatcher) | [listeners](phpx/testdata/frameworks/eventdispatcher/)                    |     2 |   2 |    2 |
| [symfony/routing](https://packagist.org/packages/symfony/routing)                   | [routes](phpx/testdata/frameworks/routing/)                               |     3 |   3 |    3 |
| [fakerphp/faker](https://packagist.org/packages/fakerphp/faker)                     | [seeded values](phpx/testdata/frameworks/faker/)                          |     2 |   2 |    2 |
| [pimple/pimple](https://packagist.org/packages/pimple/pimple)                       | [a container](phpx/testdata/frameworks/pimple/)                           |     2 |   2 |    2 |

Each row is a phpunit shim under [phpx/testdata/frameworks/](phpx/testdata/frameworks/), run by php first and then by phpx. [frameworks/README.md](phpx/testdata/frameworks/README.md) holds the current table, and [report.md](phpx/testdata/report.md) the wall each framework met on the way.

| Surface           | What runs under phpx                                                                    | Evidence                                                                                                                           |
|-------------------|-----------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------|
| PHPUnit           | suites 9.5, 10.5, 13.4 and 13.5 from a vendor tree; `phpx test` runs the vendored entry | [phpx/docs/TESTING.md](phpx/docs/TESTING.md), [phpunit/compare.sh](phpx/testdata/phpunit/compare.sh)                               |
| Composer          | the generated autoloader, `platform_check.php`, a mounted vendor tree                   | [phpx/testdata/frameworks/](phpx/testdata/frameworks/), `rt.Vendor`                                                                |
| Laravel, Filament | five applications, parse, class load, boot, first request and own suite                 | [phpx/docs/TESTING.md](phpx/docs/TESTING.md)                                                                                       |
| Streams           | `string.*` filters, base64, a registered `php_user_filter` class                        | [phpx/testdata/streams/](phpx/testdata/streams/)                                                                                   |
| PDO               | the sqlite driver                                                                       | [phpx/testdata/pdo/](phpx/testdata/pdo/)                                                                                           |
| DOM and XML       | `loadHTML`, `removeChild`, the XML writer phpunit gates on                              | [phpx/testdata/dom/](phpx/testdata/dom/)                                                                                           |
| SimpleXML         | `simplexml_load_string`/`_file`, child and attribute access, `children()`, `attributes()`, `xpath()`, `count` and `foreach`. The class is a script class, so `instanceof` and the casts answer php's | [simplexml.phpt](phpx/testdata/functions/simplexml.phpt)                                                                          |
| JSON              | `stdClass` at any depth, the array shape, a round trip                                  | [phpx/testdata/stdclass/](phpx/testdata/stdclass/)                                                                                 |
| Stream contexts   | `stream_context_create()` and its get/set pair; the PHP 8.4 response-header pair        | [stream_context.phpt](phpx/testdata/functions/stream_context.phpt), [http_headers.phpt](phpx/testdata/functions/http_headers.phpt) |
| Resources         | `var_dump`, `print_r`, `var_export`, `json_encode` and `get_debug_type` over a handle   | [resource_dump.phpt](phpx/testdata/functions/resource_dump.phpt)                                                                   |

## The suites of php's own libraries

The tables above measure applications and small library shims. The suites below belong to PHP libraries that pin the language itself, and the table orders them by the test count php reports. Each suite ran under its project's own `phpunit`, php first and phpx second, and [phpx/testdata/upstream/run.sh](phpx/testdata/upstream/run.sh) clones a library, installs its `phpunit` and runs both legs. A difference in the totals is a difference in the language. Carbon and CommonMark are two of the suites [turbocov](https://github.com/shipmonk-rnd/turbocov) benchmarks, and its coverage driver cannot load into phpx because it counts lines inside php's engine. [phpx/bench/turbocov](phpx/bench/turbocov/) holds that comparison. The third suite, `dead-code-detector`, loads PHPStan's classes from a Phar, and phpx reads no Phar. Roundcube's database setup is under [the Roundcube note](#roundcube).

| Suite                                                                               | php tests | phpx tests | phpx passing | php wall | phpx wall | What stops the rest                                                                                                                                                                                                                                               |
|-------------------------------------------------------------------------------------|----------:|-----------:|-------------:|---------:|----------:|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [symfony/validator](https://github.com/symfony/validator)                           |     6,435 |      6,356 |        5,327 |    3.2 s |     517 s | intl errors 223 and gates 49 data sets, fileinfo and simplexml gate 43 more; `DOMNodeList::getNamedItem`, `stream_is_local` and `ReflectionProperty::getModifiers` error 157; `Range` cannot read a date string; 174 Url cases pass where php reports a violation |
| [briannesbitt/Carbon](https://github.com/briannesbitt/Carbon)                       |     6,373 |      6,344 |        4,167 |   28.4 s |   1,322 s | the `phpstan` suite loads from a Phar; 2,058 date and localization failures and 107 timezone parse errors                                                                                                                                                         |
| [league/commonmark](https://github.com/thephpleague/commonmark)                     |     4,447 |      4,447 |        4,441 |    2.3 s |     140 s | none, 6 skipped on php too                                                                                                                                                                                                                                        |
| [roundcube/roundcubemail](https://github.com/roundcube/roundcubemail)               |     1,345 |      1,275 |          858 |    6.5 s |     128 s | intl, `session_write_close`, Washtml SVG and XSS                                                                                                                                                                                                                  |
| [doctrine/inflector](https://github.com/doctrine/inflector)                         |     1,215 |      1,215 |        1,215 |    0.3 s |    17.3 s | none                                                                                                                                                                                                                                                              |
| [phpexperts/datatype-validator](https://github.com/PHPExpertsInc/DataTypeValidator) |        76 |         76 |           76 |    0.1 s |     1.1 s | none                                                                                                                                                                                                                                                              |
| **Total**                                                                           |    19,891 |     19,713 |       16,084 |          |           |                                                                                                                                                                                                                                                                   |

A row reports the tests each stack ran and the wall of that run, and phpx pays for the interpreter. The test count is the conformance measure. A suite that prints php's totals under phpx is a suite phpx runs.

### The 15 library suites

The manifest [phpx/testdata/upstream/libraries.txt](phpx/testdata/upstream/libraries.txt) runs each library's own suite under its `phpunit`, php first and phpx second; `batch.sh` regenerates the totals. A row that prints php's totals is a suite phpx runs.

| Library                                                              | php                                                            | phpx                                                                          | What stops the rest                                                                                                                                                                   |
|----------------------------------------------------------------------|----------------------------------------------------------------|-------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [pimple](https://github.com/silexphp/Pimple)                         | 68 tests, 135 assertions                                       | the same                                                                      | none                                                                                                                                                                                  |
| [doctrine/inflector](https://github.com/doctrine/inflector)          | 1,215 tests, 1,238 assertions                                  | the same                                                                      | none                                                                                                                                                                                  |
| [ramsey/collection](https://github.com/ramsey/collection)            | 336 tests, 601 assertions                                      | blocked                                                                       | `PHPStan\Testing\TypeInferenceTestCase` loads from a Phar                                                                                                                             |
| [brick/math](https://github.com/brick/math)                          | 24,803 tests, 95,635 assertions, 7 errors                      | no report in 10 min                                                           | the suite does not finish in the bound                                                                                                                                                |
| [egulias/email-validator](https://github.com/egulias/EmailValidator) | 358 tests, 477 assertions                                      | 358 tests, 472 assertions, 5 errors                                           | 5 errors                                                                                                                                                                              |
| [vlucas/phpdotenv](https://github.com/vlucas/phpdotenv)              | 285 tests, 587 assertions                                      | the same                                                                      | none                                                                                                                                                                                  |
| [mustache/mustache](https://github.com/bobthecow/mustache.php)       | 511 tests, 839 assertions, 9 errors, 2 failures                | the same                                                                      | php reports the same                                                                                                                                                                  |
| [nikic/fast-route](https://github.com/nikic/FastRoute)               | 359 tests, 1,681 assertions                                    | the same                                                                      | none                                                                                                                                                                                  |
| [sebastian/diff](https://github.com/sebastianbergmann/diff)          | 5,836 tests, 23,442 assertions, 1,888 failures                 | no report in 10 min                                                           | php fails 1,888 too; phpx does not finish in the bound                                                                                                                                |
| [nikic/php-parser](https://github.com/nikic/PHP-Parser)              | 1,042 tests, 2,000 assertions, 8 errors                        | 133 tests, 173 assertions, 20 errors, 4 failures                              | a heredoc opening `<<<` with a `b`/`B` prefix                                                                                                                                         |
| [league/csv](https://github.com/thephpleague/csv)                    | 1,555 tests, 3,579 assertions, 3 skipped                       | no report                                                                     | `AbstractCsvTest::testOutputSize` prints past `ob_start()` and the process shuts down mid-test                                                                                        |
| [symfony/yaml](https://github.com/symfony/yaml)                      | 1,576 tests, 2,205 assertions, 153 skipped                     | 1,576 tests, 2,008 assertions, 48 errors, 151 failures, 152 skipped           | inline tabs in a double-quoted string; 48 errors and 151 failures                                                                                                                     |
| [symfony/string](https://github.com/symfony/string)                  | 3,084 tests, 3,775 assertions, 1 error, 7 skipped              | 3,016 tests, 3,583 assertions, 3 errors, 320 failures, 17 skipped             | a grapheme's display width; 3 errors and 320 failures                                                                                                                                 |
| [ramsey/uuid](https://github.com/ramsey/uuid)                        | 2,299 tests, 153,023 assertions, 7 skipped                     | 2,299 tests, 136,080 assertions, 201 errors, 4 failures, 7 skipped            | PHPUnit's `@runInSeparateProcess` child does not find the test class (201 errors); `unserialize` of the `C:` format answers false (2 of the 4)                                        |
| [twig/twig](https://github.com/twigphp/Twig)                         | 3,034 tests, 7,277 assertions, 2 failures, 5 skipped, 13 risky | 3,005 tests, 6,779 assertions, 156 errors, 122 failures, 20 skipped, 13 risky | 142 of the 156 errors are `SandboxTest`: `ReflectionParameter` has no `__toString`; `ReflectionClass::newLazyGhost` is unbound; a compiled `block('x', 'y.twig')` calls `load` on nil |

### Roundcube

Roundcube is the mail client and the largest application here. Its suite starts under phpx and runs most of its tests.

| Measure                            | php                                                                           | phpx                                                                          |
|------------------------------------|-------------------------------------------------------------------------------|-------------------------------------------------------------------------------|
| Parse of `program/` and `plugins/` | 158 files, 0 failing                                                          | the same                                                                      |
| Class load                         | 189 of 191                                                                    | 189 of 191                                                                    |
| Boot                               | 0.85 s                                                                        | 1.14 s                                                                        |
| Own suite                          | 1,345 tests, 1,213 passing (6 errors, 19 failures, 107 skipped or incomplete) | 1,275 tests, 858 passing (18 errors, 288 failures, 111 skipped or incomplete) |

Both stacks miss the same two classes. One is the optional `Net_LDAP3` package, and the other reads `RCUBE_INSTALL_PATH` outside the bootstrap.

The fixes moved it from a parse-only result to a running suite.

- `define()` answers false on a second definition, which keeps `RCUBE_CONFIG_DIR` on the test tree.
- `dir()` answers a `Directory` object.
- `ini_get()` and `ini_set()` answer `log_errors` and the session flags.
- `get_html_translation_table()`, `floatval()`, `DOMDocument::hasChildNodes()`, `documentURI` and `xinclude()` answer as php does.

Roundcube boots under phpx, and its suite runs there. A production mailbox needs intl. `idn_to_ascii`, `idn_to_utf8`, `collator_create` and `IntlDateFormatter` carry most of the difference, and the rest is `session_write_close` and the Washtml SVG and XSS cases.

A gap that is not in a table above is not yet measured. The reversals the fork makes, and the limit of each, are the bullets below.

The intent of the fork is to reverse the decisions that make phpscript incompatible with code written for PHP. The decisions this fork reverses:

- phpx implements global values, `global` keyword to use
- phpx implements inheritance, `extends`
- phpx implements traits
- phpx implements `abstract class`
- phpx implements `stdClass`
- phpx implements `goto`, with its labels, inside a function body

This is the complete goal of the fork. It aims to increase compatibility with code written for PHP. For this purpose, the agent should research more compatibility gaps against PHP, but keep to OOP issues.

Agent notes:

- `goto` is the sixth reversal, decided on 2026-11-05 after the framework shims met it: laravel's `Illuminate/Support/helpers.php` (`retry()`), latte's `TagLexer` and `TagParser`. It works (`parser/phpx_goto.go`, `runner/phpx_levels.go`); the "Won't build" row in `docs/design.md` stays upstream's. A fixture settled against php comes first, and the framework shims in `phpx/testdata/frameworks/` are the test that it works.
- [ACCEPTANCE.md](ACCEPTANCE.md) holds the command that settles each claim below. This file holds the status; that file holds the proof.
- `origin` is `git@github.com:titpetric/phpx.git` and `upstream` is `titpetric/phpscript`. `phpx/scripts/follow.sh` adds the second remote when a checkout has none.
- `model.ClassDecl` carries `Parent` for `extends` and an `Abstract` flag, and the parser fills both (`model/ast.go:181`). Of the five reversals, only traits needed parser work.
- `model.Class`, the runtime form, drops `Parent`; `Abstract` survives as a flag the runtime enforces. `runner.TestNoInheritanceAtRuntime` (`runner/runner_control_test.go:128`) fails the build when `model.Class` grows a field named `Parent`, `Extends`, `Parents`, `Super` or `Base`. Flattening the parent's fields, methods, statics and constants into the child's `model.Class` leaves that test passing.
- `rt.hoist` (`runner/runner.go:150`) turns a `ClassDecl` into a `Class`. One seam there carries `extends`, traits and `abstract`.
- `extends` works. `runner/phpx_inheritance.go` flattens the parent's members at hoist, keeps the chain in `model.Class.Ancestors` for `instanceof`, `parent::` and a catch clause, and records the declaring class in `model.Class.MethodOwner` so `self::` inside an inherited body resolves to the class that wrote it. `parent::__construct()` chains a constructor. A parent no declaration in the program answers resolves through the autoload queue: `--include vendor/autoload.php` registers composer's loader before the program runs, and `runner/phpx_autoload_test.go` holds the seam. The engine declines a program that declares `extends`, so the whole of it runs on the interpreter. A class may extend a built-in throwable (`Exception`, `Error` and the SPL family, `runner/phpx_throwable.go`): `parent::__construct($message, $code, $previous)`, `getMessage()`, `getCode()`, `getPrevious()` and the catch and `instanceof` hierarchy answer as php does, while `getFile()`, `getLine()` and `getTrace()` are empty. A static property an inherited class does not redeclare shares the declaring class's storage (`runner/phpx_statics.go`). Two limits stay: any other host class as a parent contributes its name and no member, and a trait a parent's file uses is not seen, because a trait lives in the declaration list of the file that hoisted it.
- `global` works. `runner/phpx.go` binds each name to the global frame through `Scope.bindStatic`, the mechanism `static $x` already used, and `phpx/testdata/patches/` carries the dispatcher case, the bytecode engine's refusal, the linter rule it drops and the two upstream fixtures that pinned the no-op.
- `stdClass` is `model.StdClass()` and `model.NewStdClass()` (`model/stdclass.go`), and `json_decode` answers it. Upstream's decoder builds an `*model.Array` for a JSON object and refuses `$associative = false`; `stdlib/core/phpx_json.go` re-registers the name after `json.go`'s init, because the bindings apply in contribution order and the fork-owned file sorts last. `$associative = true` keeps the array shape, `false`, `null` and an omitted argument all answer stdClass, a nested object follows at any depth, and the document's order survives a decode and re-encode. The extension `JSON\Decoder` is left as upstream built it: it has no PHP counterpart, and the fork changes the PHP name alone. Two limits stay: invalid input raises where php answers null, and `$depth` and `$flags` are ignored. A script may no longer declare its own `stdClass`. `is_a()` is registered in `stdlib/core/phpx_isa.go`.
- traits work. The parser reads `trait Name { ... }` into `model.TraitDecl` and the `use A, B;` line inside a class or trait body into `model.ClassDecl.Traits`, the formatter prints both back, and `runner/phpx_traits.go` folds a trait's properties, statics, constants and methods into every class that names it. A class's own method wins over the trait's; a class's own property or constant is an ordinary definition that must agree with the trait's, as php checks it; two traits declaring one name compose only when their definitions agree, and php's fatal with php's message otherwise. A trait composes another trait through its own `use` line. A trait contributes no ancestor, so `instanceof TraitName` is false. The engine declines a program that declares or uses a trait. The adaptation block works: `A::f insteadof B;`, `B::f as g;` and `f as protected;` parse into `model.ClassDecl.TraitRules` (`parser/phpx_traits.go`), print back, and `runner/phpx_traitrules.go` applies them to the trait bodies before they compose, in a class and in a trait that composes traits. Two limits stay: a trait declared in one included file is not seen by a class in another. `__CLASS__` inside a trait method reads the frame's class (`parser/phpx_traits.go`), `__TRAIT__` names the trait, and `get_class()` with no argument names the running method's class.
- a static property named by an expression works: `Class::${expr}` and `Class::$$name` name the property at run time (`parser/phpx_staticname.go`, `model.StaticProp.NameExpr`), read, written, appended, compound assigned, incremented and `isset()`, statically and through a value base, and the bytecode engine declines the form. The `$` after `::` is the property sigil, so `$$name` names what `$name` holds. A name no declaration in the chain carries raises php's `Access to undeclared static property` on a read or a write, and `unset()` of a static property raises `Attempt to unset static property` (`runner/phpx_statics.go`, `phpx/testdata/classes/static_undeclared.phpt`). Limit: `phpx fmt` prints the value-base `$cls::${...}` form as its intrinsic call.
- late static binding works: `static::` resolves to the called class (`runner/phpx_called.go`), so `new static`, `static::class` and `get_called_class()` name the child that inherited the method, and `new self` names the declaring class.
- method visibility works: `runner/phpx_visibility.go` refuses a private method outside its declaring class and a protected one outside its family at `$obj->f()`, `Class::f()` and `new`, with php's message (`Call to private method A::f() from scope B`). Trait `as private` and `as protected` therefore take effect. A callable (`call_user_func`, a first-class callable) skips the check.
- property visibility works: `runner/phpx_properties.go` records the visibility and declaring class of each `protected` and `private` property at hoist, and a read, write, compound assignment, `unset`, `foreach` and `get_object_vars()` outside the scope php allows raise `Cannot access protected property B::$b` or leave the property out, while `isset()` and `empty()` answer false and true. A private property of an ancestor reads as undefined from a child. A private property an ancestor declares keeps its own slot when a class redeclares the name: the ancestor's slot is stored under php's mangled key, seeded with the ancestor's default at `new`, and the ancestor's own body reads, writes, unsets and lists that slot while the redeclaring class answers its own (`phpx/testdata/classes/private_shadow_test.php`). A child's redeclaration php refuses raises php's message at hoist: a narrowed visibility, a static or readonly change, or another type (`Access level to C::$a must be protected (as in class P) or weaker`, `Cannot redeclare static P::$a as non static C::$a`, `Type of C::$a must be array (as in class P)`). Limits: a write to a private property of an ancestor that no class redeclared lands on the shared slot where php makes a dynamic property; `print_r`, `var_dump` and the `(array)` cast name a visible private or protected property plainly and a hidden slot under its mangled key; an indexed write that auto-creates an array through an unset hidden slot lands on the visible property; and the bytecode engine declines a class that declares a non-public property.
- `__destruct` works. php runs the destructor when the last reference to an instance goes and again for what is still alive when the program ends; the runtime keeps no reference count, so `runner/phpx_destruct.go` remembers every instance whose class declares the method, notes a *candidate* wherever a reference can go (`unset()`, a variable written over, a returned frame, a statement whose value nobody keeps) and destroys what a walk of every live root cannot reach, at the end of the statement that dropped it. `runner/frames.go`, `helperNew` in `runner/helpers.go` and `execUnset` in `runner/phpx_unset.go` carry the seams; the bytecode engine declines a program that declares one. Laravel's `Route::resource()` registers its routes in a `PendingResourceRegistration` destructor, and akaunting went from 282 to 616 routes, php's own count. `phpx/testdata/classes/destruct.phpt` settles the cases against php. Limits: destruction lands at the statement boundary and not inside one, an instance held only by a Go closure's capture is not seen by the walk, and the order at shutdown is reverse creation order where php's follows its object store.
- `__toString` works: `echo`, concatenation, `strval`, `sprintf` and `implode` call it through `model.Class.Stringer`, which `runner/phpx_stringer.go` sets at hoist; a class that declares the method is `Stringable`, and an object with no such method raises php's `Object of class N could not be converted to string` in `echo`, concatenation and the `(string)` cast (`runner/phpx_stringer.go`).
- constructor property promotion works: `runner/phpx_promotion.go` turns each `__construct(private int $x)` parameter that carries a modifier into a property with that visibility and a `$this->x = $x;` ahead of the body, before `extends` and traits compose. A promoted constructor in a trait declares no property, and named arguments do not parse.
- `readonly` works. The parser reads `public readonly int $x;` into `model.Field.Readonly` (`parser/parser.go`, `model/ast.go`, `formatter/print_decl.go`, all overlaid), a promoted parameter's `readonly` and a `readonly class` mark the property too, and `runner/phpx_properties.go` keeps a readonly property out of the new object until its first write. A second write, a compound assignment, an `unset` and an indexed write (`$o->list[] = 1`) raise php's `Cannot modify readonly property A::$x`, `Cannot unset readonly property A::$x` and `Cannot indirectly modify readonly property A::$x`; the first write from outside the declaring class raises php 8.4's `Cannot modify protected(set) readonly property A::$x from global scope`. The bytecode engine declines a class that declares one. A read before initialization raises `Typed property A::$x must not be accessed before initialization`, and `isset()` answers false. Limits: an uninitialized property sits after the initialized ones in `print_r` and `var_dump`, `clone` copies the value but a `__clone` cannot re-initialize it, and the 8.3 wording of the scope message differs from 8.4.
- `Closure::bind` rebinds `$this` and the class scope (`runner/phpx_closure.go`, registered in `stdlib/phpx/classes.go`), which property visibility reads; composer's `ClassLoader` depends on it. `bindTo()` and `call()` answer through `phpxClosureMethod`, one seam in the overlaid `runner/dispatch_method.go`; `Closure::fromCallable` scope is not wired.
- `rt.Vendor(fsys)` (`runner/phpx_vendor.go`) mounts a source tree, typically a `go:embed` of a composer `vendor/`, behind `Options.RootFS` and defaults `Options.Include` to `vendor/autoload.php`. It is opt in. The standing objective is phpunit run from its source tree this way, not from `phpunit.phar`, with a `phpunit.yml` and `phpx` passing `*Test.php` files to it. A namespaced file may hold a top-level statement, and a function declared inside an `if` or a function body is declared when control reaches it (`runner/phpx_funcdecl.go`, one seam in `exec`; the untagged build keeps upstream's no-op), which cleared `deep_copy.php`. Argument unpacking, `f(...$args)`, parses and runs (`runner/expr/phpx_spread.go`; arrays only). Arrow functions, `fn($x) => expr`, parse and run (`parser/phpx_arrow.go`; the body is a `return`, the closure captures every other variable the body names by value, and `fn()` with no `=>` after it stays upstream's function-name reading). `??`, `??=`, `<=>`, `and`, `or` and `xor` are upstream's since `6904f62` (`model.Coalesce`, `model.Binary`, the bytecode opcode `opJumpNotNil`); the fork's lowerings are gone. `$obj::class` parses and runs (`parser/phpx_classof.go`, lowered to `get_class($obj)`). `?->` parses and runs (`parser/phpx_nullsafe.go`; the whole rest of the chain sits in the else arm of `($t = a) === null ? null : $t->b->c`, so a null short-circuits it as php does). phpunit now runs from its source tree: `cd phpx/testdata/phpunit && ./compare.sh phpx` runs five test files under php and under phpx, `#[DataProvider]` and `#[TestWith]` included, and prints what php prints. The syntax that took (destructuring, heredoc, `and`/`or`/`xor`, named arguments, `match`, `enum`, `clone`, `throw` as an expression, `use A\{B, C}`), the library (Reflection with attributes, the SPL structures and iterators, `JsonSerializable`, `php://memory`) and the semantics (arrays copy where php copies, `parent::` through a chain, `instanceof Traversable`) are in [phpx/docs/TESTING.md](phpx/docs/TESTING.md) with the before and after numbers and the coverage. What stays: a throwable records no file or line, and a namespaced `const X = 1;` still defines the unqualified name. Two pull requests turn overlays into registrations; [phpx/testdata/UPSTREAM.md](phpx/testdata/UPSTREAM.md) lists the rest.
- an `ArrayAccess` element an internal class answers by reference is written in place: `$object[$k][] = $v` and `$object[$k]['x'] = $v` read the element through `offsetGet`, write into it and store it back through `offsetSet` (`runner/phpx_spl.go`, the seam in `runner/runner_assign.go`), `??` asks `offsetExists` before `offsetGet` (`runner/expr/phpx_offset.go`), and `??=` asks `offsetExists`, reads through `offsetGet` and stores through `offsetSet` only where the value is missing or null (`runner/phpx_spl.go`, the seam in `runner/runner_coalesce.go`). The prelude marks `ArrayObject`, `ArrayIterator` and `WeakMap` by reference; `SplObjectStorage`, `SplDoublyLinkedList` and `SplFixedArray` stay by value because php drops the write there. Settled by `phpx/testdata/classes/arrayaccess_write.phpt`, `arrayaccess_coalesce.phpt` and `arrayaccess_coalesce_assign.phpt`; the Twig shim passes. Limit: `$r = &$object[$k]` binds a value, not the element's slot.
- `php_user_filter` is a prelude class (`runner/phpx_prelude/streams.php`, registered in `runner/phpx_prelude.go`), so a stream filter class may extend it and `class_exists()` and reflection answer it. It carries php's three properties (`filtername`, `params`, `stream`) and a `filter()` with no return type, which a subclass may narrow, and it loads on the autoload that `extends` starts. Settled by `phpx/testdata/streams/php_user_filter_test.php`.
- a filter appended to a stream runs on every read or write through that handle. `stdlib/px/phpx/streams.go` keeps the chain beside the Go value the script holds and the `fwrite`, `fread`, `fgets`, `stream_get_contents` and `feof` bindings consult it before the handle. The built-ins are `string.toupper`, `string.tolower`, `string.rot13`, `string.strip_tags` and `convert.base64-encode`/`convert.base64-decode`, and the base64 encoder takes php's `line-length` and `line-break-chars`. A registered class is built without its constructor, given `filtername`, `params` and `stream`, and called through `onCreate`, `filter` and `onClose`, with the bucket API (`stream_bucket_make_writeable`, `stream_bucket_append`, `stream_bucket_prepend`, `stream_bucket_new`) carrying its data. `stream_filter_prepend` and `stream_filter_remove` are bound, and a remove flushes the tail. Settled by `phpx/testdata/streams/stream_filters_test.php` and `user_filter_test.php` against php. laravel's Pao capture filter now runs, and the next wall relaticle meets is Pest Browser's `socket_create_listen()`, an extension out of scope. Limits: `fgetcsv` and `fscanf` do not read through a filter, the zlib, iconv, quoted-printable and dechunk families are not built, and `fflush` leaves a filter's tail buffered as php's does.
- a trait method keeps the attributes it was declared with: `ReflectionMethod::getAttributes()` through the composing class asks the trait's key (`runner/phpx_methodsite.go`, `attrClass` in `runner/phpx_reflect.go` and the prelude), while `getDeclaringClass()` still answers the composing class. Livewire's `#[Computed]` lookup reads it, and in urlhub's `AuthPage` the dashboard's Overview page moves from the missing-property error to the intl formatter. Settled by `phpx/testdata/classes/trait_method_attributes.phpt`.
- arrays copy on write. `model.Array` holds a `shared` flag (`model/array.go`): `Clone` answers a second handle over one storage and every mutator calls `Split` first, which copies the storage and sets a separate handle on each nested array. The first write to either side is the only copy the pair pays. `modelutil.CopyArray` and `CopyValue` are that clone, and the write paths that write into an array a container holds split it on the way: `runner/assign_container.go` for a nested index or property write, `runner/phpx_value.go` (`phpxSplitBase`: `unset`, a by-reference `foreach`, an array builtin's in-place argument), `runner/phpx_refs.go` for `$r = &$a['k']`, `runner/runner_assign.go` for a `list()` element, and the bytecode engine's `opVivifyIndex` and the interpreter's `__phpx_splitbase` match them. `modelutil.ArrayWriteArg` names each builtin that writes an array argument in place, and its call site resolves the argument through the container, which makes `sort($q['k'])` write `$q` and leave the array `$q` holds a copy of unchanged; a builtin that builds a new array from another array's values clones each array element with `modelutil.CopyArrayValue`, which makes `array_merge($a, [])` answer a result that writes independently. `phpx/testdata/arrays/copy_on_write.phpt` settles it against php on all three columns; [phpx/docs/TESTING.md](phpx/docs/TESTING.md) holds the rule and the limits (the memory walk counts a clone's entries twice).
- property hooks work (php 8.4): `parser/phpx_hooks.go` lowers `get` and `set` hooks to methods named for the property and `runner/phpx_hooks.go` calls them from a read and a write; the hook's own access reaches the backing value. `private(set)` parses and is not enforced; a compound write and `unset` skip the hook. `phpx/testdata/hooks/` settles it against php.
- `abstract` works. `runner/phpx_abstract.go` refuses `new` on a class that declared the modifier and a call to a method with no body, and hoist refuses a concrete class that leaves a method to a child, with php's message and php's order: the class's own declarations, then what the parent left, then what a trait contributed. A child that implements every method instantiates; an abstract class with no abstract method instantiates through a concrete child; a trait's abstract method is satisfied by the class that uses the trait or by a concrete method it inherits. A class may not turn a method its parent implements back into a declaration without a body, and a class's own abstract declaration is reported before traits bind, which is php's compile-time order; a private method without a body is refused, while a trait may declare one because the using class supplies the body. The parser already recorded both spellings and the formatter printed them back, so no overlay syntax half was needed. The engine declines a program that declares an abstract class or an abstract method, so the whole of it runs on the interpreter.
- An interface is a contract and its constants. `extends` and traits satisfy a contract: `class B extends A implements I` needs no second `f()`, and `class C implements I { use T; }` takes it from the trait, because the runtime and the linter read the class after the fork has folded both in. `Store::LIMIT` through the implementing class and `B::X` through `interface B extends A` answer as php answers them, and a class constant of the same name wins. `phpx/testdata/interfaces/` settles it against php, and the two upstream fixtures that pinned the old answers are dropped through `phpx/testdata/patches/REMOVED`. An interface the runtime has not loaded when the class hoists contributes no constant, so the interface's file loads first, and a constant expression may name `self::`, which `runner/runtime_eval.go` (an overlay) resolves in the declaring class's scope; an inherited constant reads `self::` as the inheriting class, a limit recorded in [ACCEPTANCE.md](ACCEPTANCE.md).
- Of the five reversals, traits alone needed parser work, so its syntax half travels in the overlay: `parser/parser.go`, `model/ast.go`, `formatter/print_decl.go`, `formatter/print_stmt.go`, `formatter/printer.go` and `lint/names.go` sit under `phpx/testdata/patches/`. The untagged build parses a trait and takes nothing from it, the same one-direction rule `extends` follows.
- Coverage records a line two ways, named after go's `-covermode`: `count` increments a counter per hit, `atomic` marks the line covered once and stops writing, so `mode: count` reaches counts above one and `mode: atomic` answers 0 or 1. `phpx test --covermode` picks one and `runner/coverage/phpx_default.go` raises the untagged default `count` to `atomic` under `-tags phpx`, where a profile is reviewed and not counted. The pointer-keyed statement table and the mode branch are upstream's since `30e1dce7`.
- Names fold once, at registration. A PHP function, class or interface name folds by lowercase, so a lookup is exact then folded and never a scan; a Go binding's method or field folds by lowercase with underscores removed, which makes `get_all`, `getAll` and `GetAll` one key, as the binding name they are. A PHP variable stays exact: `$A` is not `$a`. `phpx/bench/testcov` measures the suite under both modes.

## Test suites

The tables below measure every suite at the tip, on 2026-12-12 (`7469c1a3`): the upstream follow moved 165 commits and the single-package `stdlib/ps` refactor landed under it. The test counts, the 68.9% coverage and the fixture coverage are this run's. A benchmark stays out of the run, and the fixture legs run one after another. Every enabled check passes.

| Suite                   | Command                                        | Tests                    | Passing                                                | Coverage       |
|-------------------------|------------------------------------------------|--------------------------|--------------------------------------------------------|----------------|
| Go unit and integration | `go test -tags phpx ./...`                     | 4,609 test cases         | 4,590 pass, 19 skip, 0 fail                            | 68.9%          |
| Go suite, untagged      | `go test ./...`                                | 4,430 test cases         | 4,413 pass, 17 skip, 0 fail                            | n/a            |
| Upstream fixtures       | `phpscript test --matrix ./tests/...`          | 319 fixtures, 957 runs   | 319 fixtures pass on all three runtimes                | 58.4% combined |
| Fork fixtures           | `phpscript test --matrix ./phpx/testdata/...`  | 283 fixtures, 849 runs   | 283 fixtures pass on all three runtimes                | 58.4% combined |
| PHPUnit compatibility   | `phpx/testdata/phpunit/compare.sh`             | 60 tests, 173 assertions | 9 of 9 files print what php prints                     | n/a            |
| Vendored PHPUnit        | `phpx run ./vendor/phpunit/phpunit/phpunit`    | 60 tests, 173 assertions | `phpx test .` finds and runs it                        | n/a            |
| Lifecycle               | `scripts/test-lifecycle.sh`                    | 9 checks                 | 9 pass                                                 | n/a            |
| Script fixtures         | `atkins -f atkins.phpx.yml test:phpscript:run` | 4 commands               | 3 clean, `test-database.php` reaches sqlite alone here | n/a            |
| Demo suites             | `atkins -f atkins.phpx.yml test:demos`         | none                     | `demos/` is absent from this checkout                  | n/a            |

The Go suite instruments every package with `-coverpkg=./...` and covers 68.9% of statements. The fixture binary, `cover:phpx-test`, writes a second profile and covers 58.4%. A fixture ships on three runtimes: flatstack, the interpreter and `php`. A `SKIP` is a runtime that declines the program, not a failure. Two trees carry no runnable fixture: [phpx/testdata/frameworks](phpx/testdata/frameworks) holds a composer tree per framework and reports its wall in [phpx/testdata/report.md](phpx/testdata/report.md), and [tests/fixtures/github](tests/fixtures/github) holds issue reproductions as `.yml`.

| Area        | Tests | Statements | Coverage |
|-------------|-------|------------|----------|
| stdlib      | 1,206 | 19,754     | 56.6%    |
| runner      | 770   | 11,851     | 71.4%    |
| parser      | 137   | 3,526      | 84.9%    |
| internal    | 426   | 2,157      | 93.9%    |
| flatstack   | 33    | 1,987      | 81.9%    |
| toolchain   | 120   | 1,866      | 77.7%    |
| formatter   | 82    | 1,164      | 87.9%    |
| cmd         | 148   | 1,068      | 76.0%    |
| tests       | 1,200 | 986        | 83.8%    |
| lint        | 63    | 556        | 79.3%    |
| modelutil   | 72    | 554        | 89.7%    |
| model       | 85    | 503        | 86.3%    |
| list        | 22    | 452        | 75.2%    |
| annotations | 75    | 422        | 87.4%    |
| scripts     | 2     | 239        | 5.4%     |
| config      | 138   | 219        | 95.0%    |
| root        | 2     | 125        | 0.0%     |
| telemetry   | 28    | 60         | 96.7%    |

## The components

Every part the fork adds, with a box that ticks when the part works. A worker ticks a box in the commit that earns it, and adds a line for a component this list does not name yet. A box stays open while the component exists and fails.

The harness a managed fork needs before a reversal can land:

- [X] `README.phpx.md`, the standing prompt and this list
- [X] `ACCEPTANCE.md`, one box per claim and the command that settles it
- [X] `CHANGELOG.md`, the scratchpad, one entry per follow
- [X] `atkins.phpx.yml`, a counterpart for all 24 jobs in `atkins.yml`
- [X] `migrations/run.sh`, every step in order
- [X] `migrations/001-module-path.sh`, the module rename and the import pass
- [X] `migrations/002-readme.sh`, `README.md` from `README.phpx.md`
- [X] `migrations/003-overlay.sh`, `phpx/testdata/patches/` copied over the tree
- [X] `phpx/scripts/overlay.sh`, the read-back and the report behind that copy
- [X] `phpx/scripts/splint-fix.sh`, `splint fix` with upstream's markdown kept
- [X] `migrations/README.md`, the contract a step holds to
- [X] `phpx/scripts/follow.sh`, upstream's tree verbatim, the steps over it, one commit
- [X] `phpx/scripts/lint-delta.sh`, splint ratcheted against a checked-in baseline
- [X] `phpx/splint-baseline.txt`, one rule and a count per line, lowered in the commit that lowers the finding
- [X] `lefthook.yml`, the `README.md` guard on commit and on push
- [X] `phpx/docker/Dockerfile`, the image. Docker Hub serves `titpetric/phpx:latest`, which carries the git stamp and answers `version` as `phpx` and as `phpscript`.
- [ ] `atkins -f atkins.phpx.yml` green from end to end, eleven legs including the 326-fixture matrix on all three runtimes. Measured 2026-12-07 at upstream `01259402`. The lint leg passes under `phpx/splint-baseline.txt`, whose per-rule counts are 59 `coverage/uncovered`, 169 `godoc/internals`, 74 `grouping/filename`, 75 `pairing/unpaired`, 181 `prose/semicolon` and 25 `prose/shape`, frozen because upstream's tip and the fork's prose have diverged. The fixture matrix passes 328 upstream and 165 fork fixtures on all three runtimes. `go test -tags phpx ./...` is 4,452 pass with 19 skip and `go test ./...` 4,279 pass with 17 skip, and the pipeline's covered run is 4,451 pass with 20 skip and 69.6% of statements. The phpunit comparison is `same` for all nine files, the lifecycle script passes and the 21 framework shims pass. The box stays open on two legs this host cannot run. `test:phpx:run` needs the mysql and postgres containers, whose published ports are unreachable here, so only the sqlite half of `test-database.php` runs. The image leg is unmeasured because no run built it. It is also open on the follow being hand-reconciled when an upstream file the overlay carries moved underneath it, which happened to `runner/expr/direct.go` this run.

The overlay a reversal lands in:

- [X] `runner/phpx.go`, `//go:build phpx`, the overlay's answer in the package that needs it
- [X] `runner/phpx_stub.go`, `//go:build !phpx`, upstream's answer, which keeps an untagged build reviewable
- [X] `phpx/testdata/patches/`, the fork's version of an upstream file
- [X] `phpx/testdata/`, one folder per reversal, documented in its own README.md
- [X] `phpx/testdata/phpunit/`, phpunit 11 from its source tree, five test files and `compare.sh` (`atkins -f atkins.phpx.yml test:phpunit`)
- [X] `phpx/docs/TESTING.md`, the before and after numbers, the coverage and the open walls
- [X] `phpx/testdata/UPSTREAM.md`, the seams that turn an overlay into a registration, and the pull requests that open them
- [X] `stdlib/phpx/`, for a reversal that needs a binding
- [X] `stdlib/px/phpx/pdo.go`, `PDO`, `PDOStatement` and `PDOException` over sqlite, mysql and pgsql, settled by [phpx/testdata/pdo/](phpx/testdata/pdo/)
- [X] `stdlib/px/phpx/openssl.go`, the AES-CBC/GCM encrypter laravel's `Encrypter` calls, settled by `TestOpenSSL` against php 8.4's ciphertexts
- [X] `stdlib/px/phpx/dom.go`, the DOM subset phpunit's XML configuration and the console renderer read, settled by `TestDOM`
- [X] `phpx/testdata/report.md`, the blockers and the standard library each snippet reached for
- [X] `phpx/testdata/streams/`, `stream_filter_register()` and `stream_wrapper_register()` as php's registries, which composer's autoload files call

The five reversals, each a folder under `phpx/testdata/` and a fixture that php settles first:

- [X] `global` values and the `global` keyword that reads them
- [X] inheritance, `extends`
- [X] traits, `trait` and `use`
- [X] `abstract class`
- [X] `stdClass`

The frameworks, one snippet tree each under `phpx/testdata/frameworks/`:

- [X] Slim router
- [X] Latte template engine
- [X] Filament
- [X] Laravel

What the follow already holds, with no box left to tick:

- [X] the module path reads `github.com/titpetric/phpx`, over 446 files
- [X] `README.md` is the generated copy, and a hand edit cannot land
- [X] `origin` is the fork and `upstream` is phpscript
- [X] a follow takes upstream's tree, runs the steps and commits without a hand on it

## The testdata tree

As the fork gets updated with repeated runs of this workflow, phpx should create a `phpx/testdata` tree, documented in its own README.md. On creation, it should perform research over what php frameworks are common, with this starting list:

- Slim router
- Latte template engine
- Filament
- Laravel

The agent should write test snippets against all the frameworks, and note any blockers or incompatibilities that remain. Anything the reverted decisions leave unstated, but that forms a foundational need of the runtime, stays the same. Adding extensions to the standard library is not the intention here, and `phpx/testdata/report.md` records what those extensions would be.

Agent notes:

- A fixture is a `.phpt` document, or a `<name>_test.php` body with its `<name>_test.txt` output beside it. The expected output comes from running the source through `php` first. A fixture's own folder is its include root.
- `phpscript test ./...` runs a tree. `phpscript test .` matches the fixtures sitting directly in one directory and passes over every folder below it.
- Filament is a Laravel package. Its blockers are Laravel's blockers plus a Livewire front end, and the report should separate the two.

## Scope

The scope of the fork is the OOP baseline: the five reversals and the class syntax and semantics code written for PHP leans on. PHP extensions are out of scope, and a testing criterion that needs one is not a criterion of this fork.

Agent notes:

- **Strict scope check.** Before a snippet, a package or a framework counts as a blocker, name the wall. A wall is in scope when it is OOP (a class, an interface, a trait, visibility, `static::`, `readonly`, `__toString`, promotion), or a syntax form the OOP code is written in (`??`, `fn`, `?->`, `match`, `enum`, `<=>`). A wall that is an extension is out of scope: report it in [phpx/testdata/report.md](phpx/testdata/report.md) and do not build it. A criterion that passes only with an extension enabled settles nothing about the fork.
- **Extensions that stay off the table:** xmlreader, intl, sockets, pcntl, posix, gd, session, fileinfo, Phar. `extension_loaded()` answers false for each. `xml`, `libxml`, `xmlwriter` and `tokenizer` answer true because each is bound in Go for phpunit's entry gate (`libxml_get_errors()`, `XMLWriter`, `token_get_all()` and `token_name()`, `utf8_encode()`; xml's expat parser stays unbound), and `curl`, `iconv`, `mbstring`, `filter`, `json`, `pcre`, `ctype`, `dom`, `simplexml`, `date`, `hash`, `Reflection`, `SPL` and `standard` answer true because each is bound in Go.
- **What may land.** PDO, `openssl` and a DOM subset, when a measured wall needs one and the surface is small, and more standard library surface (`standard`, `SPL`, `ctype`, `json`, `pcre`, `date`, `random`, and the small `mbstring` and `filter` helpers a package guards with `function_exists`). A binding follows the rule in [phpx/testdata/packages/README.md](phpx/testdata/packages/README.md). The three are bound in Go, not enabled from the host: `extension_loaded()` answers true for each because the marker is present, and a criterion that passes through them is fork work. `openssl` is the AES-CBC/GCM encrypter Laravel's `Encrypter` calls ([stdlib/px/phpx/openssl.go](stdlib/px/phpx/openssl.go)); the DOM subset is the parse, traversal and serialisation phpunit's XML configuration and Laravel's console renderer read ([stdlib/px/phpx/dom.go](stdlib/px/phpx/dom.go)). The reassessment on 2026-11-26: three of the five apps stopped on `openssl_cipher_iv_length()` and phpunit's configuration loader stopped on `DOMDocument`, and both are walls no OOP fix moves.
- **phpunit runs, with its XML configuration.** The entry script's extension gate answers for the names it needs, so `phpx run vendor/bin/phpunit` starts. `DOMDocument::loadXML`, `DOMXPath` and the writable `preserveWhiteSpace` are bound (2026-11-27), so `phpunit.xml` loads: `cd phpx/testdata/phpunit && ./compare.sh phpx --config` prints what php prints. urlhub's `tests/Feature` tree runs to a report; the tests that still fail stop on the walls [phpx/docs/TESTING.md](phpx/docs/TESTING.md) ranks, not on the request. project-management's PHPUnit 9.5 suite runs since 2026-12-04 and prints php's totals, on the bound `getopt()` and a null default read as a nullable parameter. erpsaas's Pest suite runs and its tests stop at intl. relaticle's runner stops on the app's `php_user_filter` base and akaunting's on a recursion.
- PDO is bound. `stdlib/px/phpx/pdo.go` and its three neighbours carry `PDO`, `PDOStatement` and `PDOException` over `database/sql`: sqlite through a private modernc driver, mysql and pgsql through the keyword DSN each speaks. `phpx/testdata/pdo/` settles the connection, both bind styles, the fetch modes, transactions, the error modes and `sqliteCreateFunction` against php, and the binding moved urlhub and project-management from the bootstrap to a response (2026-11-18). It answers what the apps call, and `fetchAll()` answers php's whole mode list: `FETCH_GROUP`, `FETCH_UNIQUE`, `FETCH_FUNC`, `FETCH_NAMED` and `FETCH_KEY_PAIR` beside the flat modes, `FETCH_CLASS` runs the class's constructor after it fills the row's properties, and `FETCH_INTO` fills the object `setFetchMode` was given ([phpx/testdata/pdo/fetchmodes_test.php](phpx/testdata/pdo/fetchmodes_test.php)). [phpx/docs/TESTING.md](phpx/docs/TESTING.md) names the limits: eager rows, no `bindColumn`, `bindParam` keeps the value it was given, and `getColumnMeta` answers name and type. An in-memory sqlite database is named in shared-cache mode and held open by a keeper connection, so `sqliteCreateFunction` reaches it after the first statement, as php's one connection does (`phpx/testdata/pdo/udf_memory_test.php`).
- **phpunit runs from its source tree.** `phpx/testdata/phpunit` composes phpunit and runs `phpx run vendor/bin/phpunit --testdox tests/ProviderTest.php`. A small launcher that calls `PHPUnit\TextUI\Application::run($argv)` stays for a tree that lacks one of the seven extension markers. The configuration loader reads `phpunit.xml` through the bound DOM subset. libxml's XSD validation, XML logging and the `phpt` runner need an extension and are not supported.
- **Extension totals.** [phpx/testdata/report.md](phpx/testdata/report.md) carries the count of calls and class uses per extension for every tested project, from `php phpx/scripts/extension-tally.php DIR`, and the biggest non-OOP blockers of each.

## The fork

The solution is a fork of phpscript. As such:

1. the fork follows new changes in one direction, phpscript to phpx, and never the other way,
2. prefer an addition over a fix, and treat an edit to an existing file as the last option

Agent notes:

- `atkins -f atkins.phpx.yml` is the whole gate. Every job in `atkins.yml` has a counterpart there, the binary is `bin/phpx` with `bin/phpscript` linked beside it for the shebang fixture, and `default` ends on `fmt` as upstream's does: `test:introspection` regenerates two tracked documents, the generator wraps its prose where mdox does not, and a run without that leg ends on a diff. `fmt` runs `splint fix` through `phpx/scripts/splint-fix.sh`, because splint rewrites markdown as well as Go and the fork keeps upstream's prose. `gen` stays out, and a follow refuses a dirty tree.
- `phpx/scripts/lint-delta.sh` stands in for the bare `splint ./...`. Upstream's tree runs clean under the splint on this machine. The fork's documents and fork-owned files keep prose splint reports at every severity, so a gate at zero would be red before the first commit. The rule is the ratchet `scripts/vale-gate.sh` uses: `phpx/splint-baseline.txt` holds one rule and a count per line, a run fails when a rule counts more, and the commit that lowers a finding lowers its line. The upstream column stays in the table as the backlog's measure and decides nothing.
- `atkins -f atkins.phpx.yml phpx:follow` is that follow, and `phpx/scripts/follow.sh` holds the logic: an `upstream` remote when the checkout has none, the removal of every path upstream stopped carrying, upstream's tree checked out verbatim, `migrations/run.sh` over the result, and one commit.
- The follow neither pulls nor merges. A pull asks git to reconcile two edits of one file, and the fork's edit of an upstream file is a migration over the whole tree: git would report a conflict on every file the rename touched, each one resolved by running the step again. The step runs instead, and no file has two authors.
- Three things come out of that. The history is append-only, and every push is a fast-forward. A conflict cannot happen. An edit the fork wants inside an upstream file belongs in a migration step, because upstream's version of that file lands verbatim and a committed edit to it disappears.
- `follow.sh` carries the list of files the fork owns, and the policy above reads back as code there: `README.phpx.md`, `ACCEPTANCE.md`, `CHANGELOG.md`, `atkins.phpx.yml`, `lefthook.yml`, everything under `phpx/`, `migrations/` and `stdlib/phpx/`, and any file named `phpx.go` or `phpx_*.go` in any package. A new fork-owned path goes on that list in the commit that creates it. [migrations/README.md](migrations/README.md) carries the contract a step holds to.
- `README.md` in the fork is the copy of this file that `migrations/002-readme.sh` writes. A follow takes upstream's version and the step writes over it, and the one file both projects edit produces no conflict. `lefthook.yml` refuses a commit that stages `README.md` by hand and a push where the copy drifted, and the pipeline passes `PHPX_README=1` to write it.
- `CHANGELOG.md` is the fork's scratchpad. Every follow records the upstream commit it landed on, and an agent adds what the overlay had to adjust under that entry.
- Migrations are for a change that reaches the whole tree. The overlay itself is hand-written code in a fork-owned file, and a seam of one line inside an upstream file is a step, because the follow overwrites that file.
- atkins opens its run database at `.atkins/atkins.db`, beside the tracked skills it reads, and SQLite leaves `-shm` and `-wal` files there while a run holds one. `migrations/004-atkins-state.sh` ignores the three in `.gitignore`, because a pipeline run otherwise leaves a tree `follow.sh` refuses as dirty.

## Local changes over upstream files

`phpx/testdata/patches/` mirrors the source tree: `phpx/testdata/patches/runner/runner.go` is the fork's `runner/runner.go`. `migrations/003-overlay.sh` copies each one over the tree after a follow has landed upstream's version, and that is how a local change to an upstream file survives.

Agent notes:

- The overlay carries a whole file. A diff fails on context drift and leaves the tree half-migrated, and a copy always applies. The cost is that an upstream edit to an overlaid file goes unseen, and `atkins -f atkins.phpx.yml phpx:overlay:report` is what reads it back: it diffs each overlay against `upstream/main` and names the lines the fork drops. Read it after a follow.
- The overlay sits under `testdata` because the go tool ignores every path with a `testdata` element. Without that, `go build ./...` compiles the copies as packages of their own and splint reads them as source: the first run of this mechanism reported a 1218-line file and three missing test files, every one of them a copy. `test:phpx:fixtures` skips the folder for the same reason, since the fixture runner would otherwise run an overlaid fixture twice.
- `phpx/testdata/patches/REMOVED` lists the upstream paths the fork drops. The removal runs before the copy, and a path there cannot also be overlaid.
- An overlay with no file under it in the tree is an addition, and that is the fork's route to a new file inside an upstream directory. `follow.sh` drops a tracked path upstream does not carry, and the step writes it again.
- `phpx:overlay:capture` reads every overlaid file back out of the tree, and `default` ends on it. A job in the run edits an overlaid file, gofmt regrouping an import or mdox rewrapping a paragraph, and without the read-back the overlay goes stale and the next follow installs the old version over the fixed one.
- Prefer a fork-owned file to an overlay. A new file named `phpx.go` or `phpx_*.go` in the package that needs it (or any file under a directory named `phpx_*`, which holds what the Go files embed) survives a follow by name and carries no review burden. The overlay is for the line that has to sit inside an upstream file: a `case` in a dispatcher, an expected output in a fixture, a rule the linter stops reporting.

## The module path

`migrations/001-module-path.sh` renames the module to `github.com/titpetric/phpx` and rewrites every import of it. `PHPX_MODULE` names a different target.

Agent notes:

- `go mod edit -module` is the whole of what the go toolchain carries for this. It writes the go.mod module line and leaves every import of the old path alone, and the go documentation names a text rewrite over the sources as the other half. `gomvpkg` and `gorename` under `golang.org/x/tools` move a package and rename an identifier, predate modules, and sit on no path here.
- The step rewrites one string, `github.com/titpetric/phpscript`. The word phpscript stays in the help text, in the fixtures and in every document. Rewriting those would edit the behaviour the fork inherits.
- `splint fix ./...` runs after the rewrite. The new path sorts into a different import group and the lint gate reads the grouping.
- After the rename, `go install .` writes a binary called `phpx`. A binary takes the last element of the module path.

## Expectations for the additions

- `phpx/testdata/{globals,inheritance,traits,...}` and assisting subfolders with code
- extend with the `/phpx` package, or prefer file additions in existing scopes for go code
- smallest change for the integration, enforce with `-tags phpx` in build steps
- can git clone phpscript into a gitignored subfolder or a go workspace

The agent should choose the methods of implementation based on what causes the least friction from phpscript imports. The phpscript project may adjust structure or add hooks that can make this integration smaller. Any change outside of `/phpx` and `/stdlib/phpx` has to carry phpx attribution, the preferred way is to avoid changes in other places, but if required then keep the changes to `phpx.go` in the relevant packages. It may be hard to integrate phpx. The result embeds phpscript and produces an overlay that implements these runtime compatibilities with the official PHP runtime.

Agent notes:

- A go build tag applies to a file in the module the build compiles. `-tags phpx` and an import of phpscript cannot both hold for one file. The choice is per package: a tagged file in this tree, or an exported hook upstream.
- An imported `runner` cannot see the AST of an included file. `runner/runner_load.go:47` and `runner/precompiler.go:124` call `parser.ParseFile` themselves, and a program the overlay never sees runs phpscript's rules. A transform hook upstream is the smallest change that enables it, and the first `phpx: ...` PR to write.
- The shape that holds each seam to one line: `runner/phpx.go` declares a hook variable the stock path calls, and `runner/phpx_overlay.go` carries `//go:build phpx` and assigns the implementation. An untagged build answers as phpscript does.

## Outputs

The intended outputs of the workflow are:

- A published docker image on `titpetric/phpx`
- Commits and pushes to the main branch of `phpx`

Agent notes:

- `phpx:image` builds `phpx/docker/Dockerfile`, which links `phpscript` to the `phpx` binary inside the image. A compose file or a script written against phpscript runs there unchanged.
- `docker/Dockerfile` upstream reads `./bin/phpscript-linux-amd64` while `go:build` writes `bin/phpx-linux-amd64`, which fails upstream's `atkins build` in this checkout. That file takes a `NAME` build argument and ignores it. Reading that argument is a one-file fix and a second `phpx: ...` PR.
- atkins reads the image name off the checkout directory (`$HOME/.atkins/skills/docker.yml`), and `titpetric/phpx` resolves without configuration.
- `phpx:push` and `phpx:image` sit outside the default pipeline. A run that publishes is a run somebody asked to publish.

## Contributing upstream

The phpscript contribution policy allows you to open PRs against phpscript, with the label of `phpx: ...`. The ideal solution would have phpx integrate against the phpscript `runner` package and wrap the `phpscript` cmd toolchain. The output binary of `phpscript` and `phpx` have to work the same way in use, hence the need for a maintained fork. This prompt lives in `README.phpx.md` to avoid git conflicts in the fork.

Agent notes:

- The first draft of this file named a `runtime/` package. The package is `runner/`, and the toolchain is `cmd/phpscript/`.
- This file answers to the same prose gate as every other document here. `scripts/vale-gate.sh` reads 39 rules at error level against a baseline of zero, and an edit to this file runs `atkins -f atkins.phpx.yml lint`.
