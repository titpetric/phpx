name: a read of a key an array does not hold raises php's warning
description: >
  php reads a missing array key as null and raises "Undefined array key" with
  the key as it is spelled: an integer unquoted, a string in double quotes. A
  read on null raises "Trying to access array offset on null", a byte outside
  a string raises "Uninitialized string offset", and ArrayObject's offsetGet
  raises the array warning from the storage read behind it. isset(), empty()
  and ?? read the same key with no warning, as php suppresses it there, and a
  key that is present holding null raises nothing. A compound assignment reads
  the element first, so `$a['k']++`, `.=` and `+=` raise the same warning php
  does before the write. akaunting's report cache
  counters read a missing ArrayObject key and need the warning Laravel's error
  handler turns into an exception. The expected output is what php 8.4 printed.
---
<?php
set_error_handler(function (int $errno, string $message): bool {
    echo $errno, ': ', $message, "\n";
    return true;
});

$a = ['present' => null, 'zero' => 0];
$x = $a['missing'];
var_dump($x);

$b = [10, 20];
$y = $b[5];
var_dump($y);

var_dump($a['present']);

var_dump(isset($a['missing']), empty($a['missing']), $a['missing'] ?? 'fallback');

$c = [];
$c['k'] = 1;
var_dump($c['k']);

$d = [];
$z = $d['p']['q'];
var_dump($z);

$ao = new ArrayObject([]);
$w = $ao['nope'];
var_dump($w);

$s = 'ab';
$t = $s[5];
var_dump($t);

$e = [];
$e['inc']++;
var_dump($e['inc']);
$e['cat'] .= 'y';
var_dump($e['cat']);
$e['sum'] += 2;
var_dump($e['sum']);
---
2: Undefined array key "missing"
NULL
2: Undefined array key 5
NULL
NULL
bool(false)
bool(true)
string(8) "fallback"
int(1)
2: Undefined array key "p"
2: Trying to access array offset on null
NULL
2: Undefined array key "nope"
NULL
2: Uninitialized string offset 5
string(0) ""
2: Undefined array key "inc"
int(1)
2: Undefined array key "cat"
string(1) "y"
2: Undefined array key "sum"
int(2)
