name: isset and empty answer for an undeclared static property
description: >
  php answers isset(Class::$name) false and empty(Class::$name) true for a
  name no declaration carries, and raises only on a read. Laravel's HasFactory
  probes `isset(static::$factory)` before reading the attribute. Expected
  output is php 8.4's.
---
<?php
class A { public static $x = 1; }
class B extends A {}
var_dump(isset(A::$x));
var_dump(isset(A::$nope));
var_dump(empty(A::$nope));
var_dump(empty(A::$x));
var_dump(isset(B::$nope));
var_dump(empty(B::$nope));
try { var_dump(A::$nope); } catch (Error $e) { echo $e->getMessage(), "\n"; }
---
bool(true)
bool(false)
bool(true)
bool(false)
bool(false)
bool(true)
Access to undeclared static property A::$nope
