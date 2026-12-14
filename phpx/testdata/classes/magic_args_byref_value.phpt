name: a magic call's $arguments holds a variable's value, not its reference holder
description: >
  A call site passes a variable as the holder a by-reference parameter would
  make a cell from, and a callee that takes no reference reads the value. A
  magic call takes every argument by value, so its $arguments array holds the
  value too: akaunting's Money::$to($amount, $convert) reads
  `isset($arguments[1]) && is_bool($arguments[1]) && $arguments[1]`, and a
  holder in that slot made the false read as true and the amount convert by
  100. The expected section is what php 8.4 printed.
---
<?php
function bump(&$n)
{
    $n++;
}
$x = 0;
bump($x);
class Money
{
    public static function __callStatic(string $method, array $arguments)
    {
        $second = $arguments[1] ?? null;
        var_dump(get_debug_type($second), is_bool($second), isset($arguments[1]) && is_bool($arguments[1]) && $arguments[1]);
        return $arguments[0];
    }
}
$convert = false;
$method = 'USD';
echo Money::$method(40.0, $convert), "\n";
echo Money::$method(40.0, false), "\n";
$convert = true;
echo Money::$method(40.0, $convert), "\n";
---
string(4) "bool"
bool(true)
bool(false)
40
string(4) "bool"
bool(true)
bool(false)
40
string(4) "bool"
bool(true)
bool(true)
40
