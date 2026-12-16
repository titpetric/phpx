---
name: a write through a variable variable creates the variable's array
description: >
  php treats `${expr}` as a variable reference, so a write through it
  creates the variable and its array: `${$t . 's'}[] = 1` appends to the
  variable the name holds, and `${$k}['x'] = 'v'` creates a keyed array.
  phpx evaluated the variable variable as an ordinary read, which answered
  null, and the write failed with "cannot append to <nil>" or "target is
  not an array". akaunting's `Document` jobs write `${$tax->type . 's'}[]`,
  so every case stopped there. Expected output is php 8.4's. The bytecode
  engine declines a variable variable and the interpreter runs the whole
  program.
---
<?php
// A write through a variable variable creates the variable's array.
$t = 'inclusive';
${$t . 's'}[] = 1;
var_dump($inclusives);

$name = 'list';
${$name}['k'] = 'v';
var_dump($list);
${$name}[] = 2;
var_dump($list);
${$name}['k'] .= '!';
var_dump($list);

$target = 'store';
${$target}['a']['b'] = 'deep';
var_dump($store);

$i = 0;
${'slot' . $i++}[] = 'once';
var_dump($slot0, $i);
---
array(1) {
  [0]=>
  int(1)
}
array(1) {
  ["k"]=>
  string(1) "v"
}
array(2) {
  ["k"]=>
  string(1) "v"
  [0]=>
  int(2)
}
array(2) {
  ["k"]=>
  string(2) "v!"
  [0]=>
  int(2)
}
array(1) {
  ["a"]=>
  array(1) {
    ["b"]=>
    string(4) "deep"
  }
}
array(1) {
  [0]=>
  string(4) "once"
}
int(1)
