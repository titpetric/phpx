name: a constructor writes its parent's shadowed private property
description: >
  A child's promoted private readonly property lives in its own slot beside
  the private property an ancestor declared under the same name. Writing the
  ancestor's property from the parent's constructor was checked against the
  child's readonly flag, so constructing the object failed. Expected output is
  php 8.4's.
---
<?php
class A {
    public function __construct(private mixed $x) {}
    public function ax() { return $this->x; }
}
class B extends A {
    public function __construct(private mixed $x) { parent::__construct($x); }
    public function bx() { return $this->x; }
}
class C extends B {
    public function __construct(private readonly mixed $x) { parent::__construct($x); }
    public function cx() { return $this->x; }
}
$c = new C('v');
echo $c->ax(), $c->bx(), $c->cx(), "\n";
---
vvv
