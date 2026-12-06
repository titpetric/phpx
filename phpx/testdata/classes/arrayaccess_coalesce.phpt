name: ?? on an ArrayAccess object asks offsetExists before offsetGet
description: >
  php reads `$object[$k] ?? $r` through offsetExists and calls offsetGet only
  when the object holds the key, so a missing key reads as null and the right
  operand runs. A plain read of the same key may still call offsetGet and
  throw, as php's does. Expected output is what php 8.4 printed.
runner:
  flatstack: false
---
<?php
$wm = new WeakMap();
$o = new stdClass();
$wm[$o] = ['safe'];
echo json_encode($wm[$o] ?? []), "\n";
$missing = new stdClass();
echo json_encode($wm[$missing] ?? ['none']), "\n";
var_dump(isset($wm[$missing]));
$ao = new ArrayObject(['a' => 1]);
echo $ao['missing'] ?? 'fallback', "\n";
---
["safe"]
["none"]
bool(false)
fallback
