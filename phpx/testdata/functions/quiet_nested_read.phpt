name: a nested read under isset(), empty() or ?? raises php's warning nowhere in the chain
description: >
  php's isset(), empty() and ?? answer for a value out of reach and raise
  nothing for any read the expression reaches: isset($a['x']['y']) reads
  $a['x'] first and warns for neither, and $a['x']['y'] ?? $d reads the same
  two keys quietly. The fork raised the inner read's warning and the outer
  read's on a null, which surfaced as three PHPUnit warnings once a warning
  with no handler was printed. PHPUnit's annotation registry reads
  isset($this->methodDocBlocks[$class][$method]) this way. The handler records
  every warning, so the fixture shows an empty log. The expected output is what
  php 8.4 printed.
---
<?php
set_error_handler(function (int $errno, string $message): bool {
    echo "warn: ", $errno, " ", $message, "\n";
    return true;
});

class Box { public $empty = []; public $null = null; }
$box = new Box();
var_dump(isset($box->empty['a']['b']));
var_dump(empty($box->empty['a']['b']));
var_dump(isset($box->null['a']));

$arr = ['x' => ['y' => 1]];
var_dump(isset($arr['x']['y']['z']), $arr['x']['y']);

$a = [];
var_dump($a['a']['b'] ?? 'd');
var_dump($GLOBALS['nope']['x'] ?? 'f');
var_dump($a['a']['b']['c'] ?? 'g');
$o = null;
var_dump($o?->x['y'] ?? 'h');
echo "done\n";
---
bool(false)
bool(true)
bool(false)
bool(false)
int(1)
string(1) "d"
string(1) "f"
string(1) "g"
string(1) "h"
done
