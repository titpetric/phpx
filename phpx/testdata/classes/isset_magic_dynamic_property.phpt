---
name: isset() and empty() on a dynamic magic property ask __isset alone
description: >
  A property named by a variable is a property read like a literal name:
  without __isset, isset() and empty() answer false and true without calling
  __get; with __isset true, isset() answers true without reading and empty()
  reads __get. Expected output is php 8.4's.
---
<?php
class D { public function __get($k) { echo "GET $k\n"; throw new Exception("no $k"); } }
$d = new D();
$k = 'x';
var_dump(isset($d->{$k}));
var_dump(empty($d->{$k}));
class C {
    public function __isset($k) { echo "ISSET $k\n"; return true; }
    public function __get($k) { echo "GET $k\n"; return 5; }
}
$c = new C();
var_dump(isset($c->{$k}));
var_dump(empty($c->{$k}));
class Z {
    public function __isset($k) { echo "ISSET $k\n"; return true; }
    public function __get($k) { echo "GET $k\n"; return 0; }
}
$z = new Z();
var_dump(empty($z->{$k}));
---
bool(false)
bool(true)
ISSET x
bool(true)
ISSET x
GET x
bool(false)
ISSET x
GET x
bool(true)
