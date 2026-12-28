name: parse_ini_string reads comments, sections, arrays and scanners
description: >
  parse_ini_string reads php's INI syntax: section headers, quoted and unquoted values, inline comments, appended arrays and the normal, raw and typed scanners. Expected output is php 8.4's.
---
<?php
$ini = "; comment\na = 1 ; trailing\nb = yes\nc = off\nd = \"quoted ; value\"\ne = 'single ; value'\n[section]\nf[] = one\nf[] = two\ng = TRUE\n";
var_dump(parse_ini_string($ini, true));
var_dump(parse_ini_string("a=1\nb=2", false));
var_dump(parse_ini_string("a=hello world\nb=TRUE\nc=No\n", true, INI_SCANNER_TYPED));
---
array(6) {
  ["a"]=>
  string(1) "1"
  ["b"]=>
  string(1) "1"
  ["c"]=>
  string(0) ""
  ["d"]=>
  string(14) "quoted ; value"
  ["e"]=>
  string(14) "single ; value"
  ["section"]=>
  array(2) {
    ["f"]=>
    array(2) {
      [0]=>
      string(3) "one"
      [1]=>
      string(3) "two"
    }
    ["g"]=>
    string(1) "1"
  }
}
array(2) {
  ["a"]=>
  string(1) "1"
  ["b"]=>
  string(1) "2"
}
array(3) {
  ["a"]=>
  string(11) "hello world"
  ["b"]=>
  bool(true)
  ["c"]=>
  bool(false)
}
