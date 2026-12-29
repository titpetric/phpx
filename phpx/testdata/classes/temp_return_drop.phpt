name: a return value an expression discards is destroyed at the statement boundary
description: >
  A callback returning an instance whose class has __destruct is compared or
  otherwise consumed inside an expression, and the object is no longer named
  once that expression is evaluated. php drops it there, so Laravel's
  Collection::each() releases each PendingDispatch and dispatches its job
  before the next statement. Expected output is php 8.4's.

---
<?php
class P {
    public function __construct(public int $n) {}
    public function __destruct() { echo "drop {$this->n}\n"; }
}
function make(int $n): P { return new P($n); }
function each(array $items, callable $cb): void {
    foreach ($items as $item) {
        if ($cb($item) === false) { break; }
    }
}
each([1, 2], fn (int $n) => make($n));
echo "after\n";
$x = [make(3), make(4)];
unset($x);
echo "done\n";

---
drop 1
drop 2
after
drop 3
drop 4
done
