name: a call that stops short of a variadic parameter raises ArgumentCountError
description: >
  `function tail($first, $second, ...$rest)` called as `tail("x")` stops
  short of a required parameter. PHP refuses the call with
  ArgumentCountError naming the function, the count passed and the count
  expected, and both engines now do the same; earlier phpscript padded the
  missing parameter with null. Expected output is php 8.4's.
---
<?php

function tail($first, $second, ...$rest) {
	echo "first=" . var_export($first, true) . "\n";
	echo "second=" . var_export($second, true) . "\n";
	echo "rest=" . count($rest) . "\n";
}

// Short of the variadic parameter: one argument for two named ones.
try {
	tail("x");
	echo "not reached\n";
} catch (ArgumentCountError $e) {
	echo get_class($e), "\n";
	echo str_starts_with($e->getMessage(), "Too few arguments to function tail(), 1 passed") ? "function wording\n" : $e->getMessage(), "\n";
	echo str_ends_with($e->getMessage(), "and exactly 2 expected") ? "exactly\n" : "not exactly\n";
}

// Exactly at it, which is the case that never crashed.
tail("x", "y");

// Past it, which collects the tail.
tail("x", "y", "z", "w");
---
ArgumentCountError
function wording

exactly
first='x'
second='y'
rest=0
first='x'
second='y'
rest=2
