name: array_walk walks the live array and binds named by-reference callbacks
description: >
  array_walk visits an element appended during the callback, skips one removed
  before it is reached, writes through a named by-reference callback and reads
  a by-value closure's interpolated argument. Expected output is php 8.4's.
runner:
  flatstack: false
---
<?php
$list = ['one', 'two'];
$seen = [];
array_walk($list, function ($v, $k) use (&$seen, &$list) {
    $seen[] = "$k:$v";
    if ($v === 'one') { $list[] = 'three'; }
});
echo "list=" . json_encode($seen) . " " . json_encode($list) . "\n";
$map = ['a' => 1, 'b' => 2];
$seen = [];
array_walk($map, function (&$v, $k) use (&$seen, &$map) {
    $seen[] = "$k:$v";
    if ($v === 1) { $map['c'] = 3; }
});
echo "map=" . json_encode($seen) . " " . json_encode($map) . "\n";
$u = [1, 2, 3, 4];
$seen = [];
array_walk($u, function ($v, $k) use (&$seen, &$u) {
    $seen[] = "$k:$v";
    if ($v === 2) { unset($u[2]); }
});
echo "unset=" . json_encode($seen) . " " . json_encode($u) . "\n";
function suffix(&$v, $k, $s) { $v = $v . $s . $k; }
$named = ['m', 'n'];
array_walk($named, 'suffix', '!');
echo "named=" . json_encode($named) . "\n";
---
list=["0:one","1:two","2:three"] ["one","two","three"]
map=["a:1","b:2","c:3"] {"a":1,"b":2,"c":3}
unset=["0:1","1:2","3:4"] {"0":1,"1":2,"3":4}
named=["m!0","n!1"]
