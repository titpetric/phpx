name: array_keys() filters by value
description: >
  array_keys() answers every key, or the keys whose value matches the second
  argument; the third argument compares with === rather than ==. Expected
  output is php 8.4's.
---
<?php
var_dump(array_keys(['a' => 1, 'b' => 2, 'c' => 1], 1));
var_dump(array_keys(['a' => '1', 'b' => 1, 'c' => true], 1, true));
var_dump(array_keys(['a' => null, 'b' => 0], null));
var_dump(array_keys([]));
---
array(2) {
  [0]=>
  string(1) "a"
  [1]=>
  string(1) "c"
}
array(1) {
  [0]=>
  string(1) "b"
}
array(2) {
  [0]=>
  string(1) "a"
  [1]=>
  string(1) "b"
}
array(0) {
}
