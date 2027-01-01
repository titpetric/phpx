---
name: str_replace replaces every element of an array subject
description: >
  Laravel's schema BlueprintState renames index columns with str_replace()
  over an array subject, which php answers with an array of the same keys.
  Expected output is php 8.4's.
---
<?php
var_dump(str_replace('a', 'b', ['a', 'aa', 'banana']));
var_dump(str_replace(['a', 'b'], ['x', 'y'], ['a' => 'a', 'b' => 'b', 5 => 'ab']));
var_dump(str_replace('a', 'b', 'banana'));

---
array(3) {
  [0]=>
  string(1) "b"
  [1]=>
  string(2) "bb"
  [2]=>
  string(6) "bbnbnb"
}
array(3) {
  ["a"]=>
  string(1) "x"
  ["b"]=>
  string(1) "y"
  [5]=>
  string(2) "xy"
}
string(6) "bbnbnb"
