---
name: a first-class callable keeps the called class for late static binding
description: >
  `static::build(...)` inside an inherited method creates a callable bound to
  the called class, so `static::fields()` in the callee reaches the child's
  override. Expected output is php 8.4's.
---
<?php
class Base {
    public static function resolve() { return static::build(...); }
    protected static function build() { return static::fields(); }
    public static function fields() { return ['base']; }
}
class Child extends Base {
    public static function fields() { return ['child']; }
}
$fn = Child::resolve();
echo implode(',', $fn()), "\n";
---
child
