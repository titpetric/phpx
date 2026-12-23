name: arithmetic over a non-numeric string, array or object raises TypeError
description: >
  php 8 refuses a non-numeric string, an array and an object as an arithmetic
  operand with TypeError naming both operand types, before a zero divisor is
  read; two arrays still add as a union and a numeric string converts.
  Expected output is php 8.4's.
---
<?php
function t(string $label, callable $fn): void {
    try {
        $r = $fn();
        echo $label, " => ";
        var_dump($r);
    } catch (Throwable $e) {
        echo $label, " => ", get_class($e), ": ", $e->getMessage(), "\n";
    }
}
t('int + string', fn() => 1 + "x");
t('empty string', fn() => 1 + "");
t('string + int', fn() => "x" + 1);
t('int + array', fn() => 1 + []);
t('array + int', fn() => [] + 1);
t('int + object', fn() => 1 + new stdClass);
t('float + string', fn() => 1.5 + "x");
t('null + string', fn() => null + "x");
t('subtract', fn() => 5 - "x");
t('multiply', fn() => 2 * "x");
t('divide', fn() => 2 / "x");
t('modulo', fn() => 2 % "x");
t('power', fn() => 2 ** "x");
t('array union', fn() => ["a" => 1] + ["b" => 2]);
t('numeric string', fn() => "10" + 2);
---
int + string => TypeError: Unsupported operand types: int + string
empty string => TypeError: Unsupported operand types: int + string
string + int => TypeError: Unsupported operand types: string + int
int + array => TypeError: Unsupported operand types: int + array
array + int => TypeError: Unsupported operand types: array + int
int + object => TypeError: Unsupported operand types: int + stdClass
float + string => TypeError: Unsupported operand types: float + string
null + string => TypeError: Unsupported operand types: null + string
subtract => TypeError: Unsupported operand types: int - string
multiply => TypeError: Unsupported operand types: int * string
divide => TypeError: Unsupported operand types: int / string
modulo => TypeError: Unsupported operand types: int % string
power => TypeError: Unsupported operand types: int ** string
array union => array(2) {
  ["a"]=>
  int(1)
  ["b"]=>
  int(2)
}
numeric string => int(12)
