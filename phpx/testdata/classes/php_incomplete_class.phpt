---
name: unserialize() without allowed classes answers __PHP_Incomplete_Class
description: >
  An object refusd by allowed_classes false is an instance of the built-in
  __PHP_Incomplete_Class, which class_exists() also reports. Expected output is
  php 8.4's.
---
<?php
$o = unserialize('O:8:"stdClass":0:{}', ['allowed_classes' => false]);
var_dump($o);
var_dump($o instanceof __PHP_Incomplete_Class);
var_dump(is_object($o), get_class($o));
var_dump(class_exists('__PHP_Incomplete_Class'));
---
object(__PHP_Incomplete_Class)#1 (1) {
  ["__PHP_Incomplete_Class_Name"]=>
  string(8) "stdClass"
}
bool(true)
bool(true)
string(22) "__PHP_Incomplete_Class"
bool(true)
