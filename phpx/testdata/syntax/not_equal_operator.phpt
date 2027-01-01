name: the <> operator answers not-equal as php binds it
description: >
  PHP's <> operator answers the same loose inequality as != and shares the
  comparison precedence, including the NaN case that answers true. Expected
  output is php 8.4's.
---
<?php
var_dump(1 <> 2);
var_dump(1 <> 1);
var_dump("2" <> 2);
var_dump([1, 2] <> [1, 2]);
var_dump([1, 2] <> [2, 1]);
var_dump(null <> false);
var_dump(NAN <> NAN);
$out = [];
foreach ([1, 2, 3] as $v) {
    if ($v <> 2) { $out[] = $v; }
}
echo implode(",", $out), "\n";
---
bool(true)
bool(false)
bool(false)
bool(false)
bool(true)
bool(false)
bool(true)
1,3
