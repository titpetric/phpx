name: a dynamic class constant fetch reads Class::{expr}
description: >
  PHP 8.3 reads a class constant through an expression in braces, as in
  DateTimeZone::{Str::upper($name)}. The parser only allowed a brace name before
  a call's parentheses, so Laravel's ValidatesAttributes trait failed to parse.
  Expected output is php 8.4's.
---
<?php
class C { const FOO = 'bar'; const BAZ = 42; }
$k = 'FOO';
echo C::{$k}, "\n";
echo C::{strtoupper('baz')}, "\n";
echo DateTimeZone::{strtoupper('all_w' . 'ith_bc')}, "\n";
$m = 'strtoupper';
echo C::{$m('foo')}, "\n";
---
bar
42
4095
bar
