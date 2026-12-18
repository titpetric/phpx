name: get_defined_vars lists a script's double-underscore names
description: >
  The interpreter keeps the magic constants and the class a method binds as
  frame slots, and get_defined_vars() hides them. It hid every
  double-underscore name, so a script's `$__env` was missing, and Laravel's
  compiled views read `$__env` back through get_defined_vars() before
  extracting it into a captured closure. php defines the expected output.
---
<?php

$__env = "environment";
$__file = "user variable";
$args = get_defined_vars();
ksort($args);
echo "listed: ", implode(",", array_filter(array_keys($args), fn($name) => str_starts_with($name, "__"))), "\n";
$read = (function ($args) {
    return function () use ($args) {
        extract($args, EXTR_SKIP);
        return $__env;
    };
})($args);
echo "extract: ", $read(), "\n";
$top = get_defined_vars();
echo "magic: ", var_export(isset($top["__FILE__"]) || isset($top["__DIR__"]), true), "\n";
?>
---
listed: __env,__file
extract: environment
magic: false
