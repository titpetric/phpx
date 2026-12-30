name: eval runs in the caller's variable scope
description: >
  php's eval() runs its code in the caller's variable scope: a variable it assigns is the caller's, a read sees the caller's variables, closures capture them, and a method's eval sees `$this`. Expected output is php 8.4's.
runner:
  flatstack: false
---
<?php
function make() {
    $x = 1;
    eval('$y = $x + 2; $fn = function() use ($x) { return $x * 10; };');
    return [$x, $y ?? null, isset($fn) ? $fn() : null];
}
var_dump(make());
class Holder {
    public $v = 5;
    public function run() {
        eval('$this->v += 3; $local = "ok";');
        return [$this->v, $local ?? null];
    }
}
var_dump((new Holder)->run());
function calc($a) { return eval('return $a * 2;'); }
var_dump(calc(21));
---
array(3) {
  [0]=>
  int(1)
  [1]=>
  int(3)
  [2]=>
  int(10)
}
array(2) {
  [0]=>
  int(8)
  [1]=>
  string(2) "ok"
}
int(42)
