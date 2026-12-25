name: class_uses reads a trait name and a builtin class
description: >
  class_uses() answers the traits a class names in its own body, and for a
  trait name the traits that trait names in its own body. A builtin class
  answers the empty array and an unknown name answers false. Expected output
  is php 8.4's.
---
<?php
trait Inner { public function inner() {} }
trait Outer { use Inner; public function outer() {} }
trait Other { public function other() {} }
class C { use Outer, Other; }
class D {}

print_r(class_uses(C::class));
print_r(class_uses(new C));
print_r(class_uses(Outer::class));
print_r(class_uses('Inner'));
var_dump(class_uses(D::class));
var_dump(class_uses('NoSuchClass'));
var_dump(class_uses('stdClass'));
---
Array
(
    [Outer] => Outer
    [Other] => Other
)
Array
(
    [Outer] => Outer
    [Other] => Other
)
Array
(
    [Inner] => Inner
)
Array
(
)
array(0) {
}
bool(false)
array(0) {
}
