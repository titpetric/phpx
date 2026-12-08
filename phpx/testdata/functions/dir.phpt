name: dir() answers a Directory object
description: >
  dir() opens a listing and answers an object with the path and handle
  properties and the read(), rewind() and close() methods, or false for a
  directory it cannot open. Expected output is php 8.4's.
runner:
  flatstack: false
---
<?php
$d = dir('dir_support');
$names = [];
while (($e = $d->read()) !== false) { $names[] = $e; }
sort($names);
var_dump($d->path === 'dir_support');
var_dump($names);
$d->rewind();
var_dump($d->read());
var_dump(@dir('/nonexistent-path'));
---
bool(true)
array(4) {
  [0]=>
  string(1) "."
  [1]=>
  string(2) ".."
  [2]=>
  string(5) "a.txt"
  [3]=>
  string(5) "b.txt"
}
string(1) "."
bool(false)
