name: named arguments reach a method called through a dynamic class name
description: >
  `$class::method(...)`, `$class::$method(...)` and the literal `Class::method`
  bind named arguments to the method's parameters, as php 8.4 does. Expected
  output is php 8.4's.
runner:
  flatstack: false
---
<?php
class NamedTarget {
    public static function f($a, $b = 'B', $c = false) {
        return json_encode([$a, $b, $c]);
    }
}
$class = 'NamedTarget';
echo $class::f(1, c: true), "\n";
echo NamedTarget::f(1, c: true), "\n";
echo $class::f(1, b: 'x', c: true), "\n";
$method = 'f';
echo $class::$method(2, c: true), "\n";
---
[1,"B",true]
[1,"B",true]
[1,"x",true]
[2,"B",true]
