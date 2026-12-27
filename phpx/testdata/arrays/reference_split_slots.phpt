name: repeated array splits keep one reference slot, not one per split
description: >
  A reference element in an array lives in one slot however often a copy of
  the array splits. Registering the same array slot again must not make the
  reference look shared with another array, or unsetting the only name leaves
  it a live reference: php collapses it to a value, so a later copy writes
  its own element alone. The bytecode engine declines a program with a
  reference outside `foreach`, so its column skips. Expected output is php
  8.4's.
runner:
  flatstack: false
---
<?php
class C {
    public ?array $a = [];
}

$c = new C;
$c->a[] = ['name' => 'create'];
$state = &$c->a[0];
for ($i = 0; $i < 4; $i++) {
    $copy = $c->a;
    $c->a["k$i"] = $i;
}
$state['has'] = true;
unset($state);

$copy = $c->a;
$copy[0] = 'REPLACED';
echo json_encode($c->a), "\n";
---
{"0":{"name":"create","has":true},"k0":0,"k1":1,"k2":2,"k3":3}
