name: ArrayAccess reference binding writes back by reference
description: >
  An internal ArrayAccess class whose offsetGet returns by reference, such as
  ArrayObject and ArrayIterator, allows `$r =& $object[$k]` and a later write
  through $r updates the element. A class whose offsetGet returns by value
  keeps the variable a value and raises php's notice that the indirect
  modification has no effect. Expected output is php 8.4's.
---
<?php
$ao = new ArrayObject([1, 2]);
$r =& $ao[0];
$r = 5;
var_dump($ao[0], $r);
$it = new ArrayIterator(["a"]);
$v =& $it[0];
$v = "b";
var_dump($it[0], $v);
set_error_handler(function (int $errno, string $message): bool {
    echo "W($errno): $message\n";
    return true;
});
$fx = new SplFixedArray(2);
$fx[0] = 1;
$x =& $fx[0];
$x = 7;
var_dump($fx[0], $x);
class Box implements ArrayAccess {
    public $d = [1];
    public function offsetExists(mixed $k): bool { return isset($this->d[$k]); }
    public function offsetGet(mixed $k): mixed { return $this->d[$k]; }
    public function offsetSet(mixed $k, mixed $v): void { $this->d[$k] = $v; }
    public function offsetUnset(mixed $k): void { unset($this->d[$k]); }
}
$b = new Box;
$y =& $b[0];
$y = 9;
var_dump($b[0], $y);
---
int(5)
int(5)
string(1) "b"
string(1) "b"
W(8): Indirect modification of overloaded element of SplFixedArray has no effect
int(1)
int(7)
W(8): Indirect modification of overloaded element of Box has no effect
int(1)
int(9)
