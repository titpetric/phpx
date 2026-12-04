name: a null default makes a typed parameter nullable
description: >
  php reads `Foo $f = null` as `?Foo`, so a caller may pass null; 8.4
  deprecates the spelling but accepts it. phpunit 9's command builds its
  TestRunner with a null loader this way. Expected output is php 8.4's.
runner:
  flatstack: false
---
<?php
class Foo {}
function takes(Foo $f = null) { echo $f === null ? "null\n" : "foo\n"; }
takes(null);
takes();
takes(new Foo);
class T {
    public function __construct(Foo $f = null) { echo $f === null ? "null\n" : "foo\n"; }
}
new T(null);
new T();
new T(new Foo);
---
null
null
foo
null
null
foo
