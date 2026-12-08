name: reflection reads a trait's properties, their defaults and a method's parameters
description: >
  A trait is a ReflectionClass like a class is, with isTrait() true. Its
  properties answer getProperty(), getDefaultProperties() lists them static
  first and then instance, in declaration order, and a method's ReflectionMethod
  answers its parameter defaults and types without the class that composes the
  trait. php reads a mock's composed traits this way while it builds the mock,
  so the fork has to answer the trait's own members. Expected output is php
  8.4's. The bytecode engine declines a program that declares a trait, so the
  whole of it runs on the interpreter.
runner:
  flatstack: false
---
<?php

trait HasDefaults
{
    public static $limit = 10;
    public $label = 'label';

    public function greet(string $who = 'world'): string
    {
        return "hello " . $who;
    }
}

$r = new ReflectionClass('HasDefaults');
var_dump($r->isTrait());
var_dump($r->getDefaultProperties());
var_dump($r->getProperty('label')->isPublic());

$m = $r->getMethod('greet');
var_dump($m->getDeclaringClass()->getName());

$p = $m->getParameters()[0];
var_dump($p->getName());
var_dump($p->getDefaultValue());
var_dump($p->getType()->getName());
---
bool(true)
array(2) {
  ["limit"]=>
  int(10)
  ["label"]=>
  string(5) "label"
}
bool(true)
string(11) "HasDefaults"
string(3) "who"
string(5) "world"
string(6) "string"
