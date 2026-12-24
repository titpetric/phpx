name: "@ lowers php's error level for the expression and restores it"
description: >
  php 8 reads `@expr` as running expr with error_reporting() lowered to the
  fatal levels (4437), then restoring the level before it. A custom handler is
  still called under @ and reads that lowered level; an unhandled warning is
  suppressed. A nested call sees the lowered level, a throwing operand restores
  the level for the catch clause, and nested @ expressions restore in order.
  Expected output is php 8.4's.
---
<?php
error_reporting(E_ALL);
set_error_handler(function (int $errno, string $message): bool {
    echo "H($errno,$message,er=", error_reporting(), ")\n";
    return true;
});
echo "start=", error_reporting(), "\n";
$a = [];
echo @$a["missing"], "|\n";
echo @(1 + "2x"), "\n";
echo $a["missing"], "|\n";
function inner(): int { trigger_error("inner", E_USER_WARNING); return 7; }
echo @inner(), "\n";
$r = @(error_reporting());
echo "inside=", $r, " after=", error_reporting(), "\n";
try { @(function () { throw new RuntimeException("boom"); })(); } catch (RuntimeException $e) { echo "caught=", $e->getMessage(), " after=", error_reporting(), "\n"; }
echo @((@$a["one"]) . (@$a["two"])), "|\n";
$s = "abc";
echo @$s[1], " ", @($s[2]), " s=", $s, "\n";
echo "end=", error_reporting(), "\n";
---
start=30719
H(2,Undefined array key "missing",er=4437)
|
H(2,A non-numeric value encountered,er=4437)
3
H(2,Undefined array key "missing",er=30719)
|
H(512,inner,er=4437)
7
inside=4437 after=30719
caught=boom after=30719
H(2,Undefined array key "one",er=4437)
H(2,Undefined array key "two",er=4437)
|
b c s=abc
end=30719
