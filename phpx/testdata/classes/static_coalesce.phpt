name: null coalescing reads an undeclared static property as null
description: >
  php reads the left of ?? through isset semantics: a static property no
  declaration carries answers null without the Error a plain read raises, so
  `static::$flags ?? []` returns the fallback. A declared property, a null
  property and an inherited declaration answer their value, and the Error of
  a plain read remains. Expected output is php 8.4's.
---
<?php
class A { public static $x = 1; public static $nil = null; }
class B extends A {}
var_dump(A::$nope ?? []);
var_dump(A::$x ?? 'fallback');
var_dump(A::$nil ?? 'fallback');
var_dump(B::$nope ?? 'fallback');
var_dump(isset(A::$nope));
var_dump(empty(A::$nope));
try { var_dump(A::$nope); } catch (Error $e) { echo $e->getMessage(), "\n"; }
---
array(0) {
}
int(1)
string(8) "fallback"
string(8) "fallback"
bool(false)
bool(true)
Access to undeclared static property A::$nope
