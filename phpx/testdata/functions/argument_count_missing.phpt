---
name: a call that stops short of a required parameter raises ArgumentCountError
description: >
  PHP refuses a userland call that omits a required parameter with
  ArgumentCountError, naming the function, the count passed at the call site
  and the count expected; a trailing variadic is optional and a parameter
  after a default stays required. Expected output is php 8.4's.
runner:
  flatstack: false
---
<?php
function f($a, $b) { return $a + $b; }
try { f(1); } catch (ArgumentCountError $e) {
    echo get_class($e), "\n";
    echo (str_starts_with($e->getMessage(), "Too few arguments to function f(), 1 passed") ? "function wording" : $e->getMessage()), "\n";
    echo (str_ends_with($e->getMessage(), "and exactly 2 expected") ? "exactly" : "not exactly"), "\n";
}
class C {
    public function m($a, $b = 2) { return $a + $b; }
}
try { (new C)->m(); } catch (ArgumentCountError $e) {
    echo get_class($e), "\n";
    echo (str_starts_with($e->getMessage(), "Too few arguments to function C::m(), 0 passed") ? "method wording" : $e->getMessage()), "\n";
    echo (str_ends_with($e->getMessage(), "and at least 1 expected") ? "at least" : "not at least"), "\n";
}
$fn = function($a, $b) { return $a + $b; };
try { $fn(1); } catch (ArgumentCountError $e) {
    echo get_class($e), "\n";
    echo (str_starts_with($e->getMessage(), "Too few arguments to function {closure:") ? "closure wording" : $e->getMessage()), "\n";
    echo (str_ends_with($e->getMessage(), "and exactly 2 expected") ? "exactly" : "not exactly"), "\n";
}
echo f(1, 2), "\n";
echo (new C)->m(1), "\n";
echo $fn(1, 2), "\n";
---
ArgumentCountError
function wording
exactly
ArgumentCountError
method wording
at least
ArgumentCountError
closure wording
exactly
3
3
3
