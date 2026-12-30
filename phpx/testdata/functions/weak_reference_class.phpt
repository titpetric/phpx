name: WeakReference values are instances of WeakReference
description: >
  WeakReference::create() answers a WeakReference object that answers get()
  with the held instance and is an instance of php's WeakReference class.
  Expected output is php 8.4's.
---
<?php
class Box {}
$box = new Box();
$ref = WeakReference::create($box);
var_dump($ref instanceof WeakReference, get_class($ref), $ref->get() === $box);
---
bool(true)
string(13) "WeakReference"
bool(true)
