name: an ArrayAccess element an internal class answers by reference is written back
description: >
  A nested append or assignment through $object[$k] reads the element through
  offsetGet, writes into it and stores it back through offsetSet, as php does
  for ArrayObject, ArrayIterator and WeakMap. A copy taken before the write
  keeps the old values. Expected output is what php 8.4 printed.
runner:
  flatstack: false
---
<?php
$ao = new ArrayObject(['list' => [1]]);
$copy = $ao['list'];
$ao['list'][] = 2;
echo json_encode($ao['list']), ' / ', json_encode($copy), "\n";
$ao['n'] = 1;
$ao['n'] += 4;
echo $ao['n'], "\n";
$wm = new WeakMap();
$k = new stdClass();
$wm[$k] = [];
$wm[$k][] = 'h1';
$wm[$k][] = 'h2';
echo json_encode($wm[$k]), "\n";
$ao['d'] = [];
$ao['d']['a']['b'] = 7;
echo json_encode($ao['d']), "\n";
$it = new ArrayIterator(['x' => []]);
$it['x'][] = 'i';
echo json_encode($it['x']), "\n";
---
[1,2] / [1]
5
["h1","h2"]
{"a":{"b":7}}
["i"]
