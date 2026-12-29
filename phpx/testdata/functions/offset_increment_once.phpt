name: ArrayAccess and SplFixedArray assignments evaluate the offset expression once
description: >
  `$object[$i++] = $value` evaluates the offset expression once, so both
  ArrayAccess and SplFixedArray store into the expected index and increment
  the counter by one. SplFixedArray::fromArray() keeps sparse keys up to the
  highest index and rejects non-integer keys. Expected output is php 8.4's.
---
<?php
class Box implements ArrayAccess {
    public $d = [];
    public function offsetExists($o): bool { return isset($this->d[$o]); }
    public function offsetGet($o): mixed { return $this->d[$o] ?? null; }
    public function offsetSet($o, $v): void { $this->d[$o] = $v; }
    public function offsetUnset($o): void { unset($this->d[$o]); }
}
$i = 0; $box = new Box();
$box[$i++] = 'a';
$box[$i++] = 'b';
var_dump($i, $box->d);
$i = 0; $fixed = new SplFixedArray(3);
$fixed[$i++] = 'x';
var_dump($i, $fixed->toArray());
$x = SplFixedArray::fromArray([2 => 'p', 4 => 'q']);
var_dump($x->getSize(), $x->toArray());
$y = SplFixedArray::fromArray([2 => 'p', 4 => 'q'], false);
var_dump($y->getSize(), $y->toArray());
try { SplFixedArray::fromArray(['k' => 1]); } catch (Throwable $e) { echo get_class($e), ': ', $e->getMessage(), "\n"; }
---
int(2)
array(2) {
  [0]=>
  string(1) "a"
  [1]=>
  string(1) "b"
}
int(1)
array(3) {
  [0]=>
  string(1) "x"
  [1]=>
  NULL
  [2]=>
  NULL
}
int(5)
array(5) {
  [0]=>
  NULL
  [1]=>
  NULL
  [2]=>
  string(1) "p"
  [3]=>
  NULL
  [4]=>
  string(1) "q"
}
int(2)
array(2) {
  [0]=>
  string(1) "p"
  [1]=>
  string(1) "q"
}
InvalidArgumentException: array must contain only positive integer keys
