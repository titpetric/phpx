name: a Stringable names a reflection member like the string it renders
description: >
  php's reflection constructors and lookups take a string member name in a
  weak-mode call, so an object with __toString() reaches them as its string.
  Livewire's synthesizer reads a property name with str(), which is a Stringable,
  and passes it to ReflectionObject::getProperty(); php coerces it and the fork
  reads the same member. Expected output is php 8.4's. The bytecode engine
  declines a program that declares __toString, so the whole of it runs on the
  interpreter.
runner:
  flatstack: false
---
<?php

class Target
{
    public $keyword = 'value';

    public function method(string $name = 'x')
    {
    }
}

class Name
{
    public function __construct(private string $name)
    {
    }

    public function __toString(): string
    {
        return $this->name;
    }
}

$r = new ReflectionObject(new Target());
var_dump($r->hasProperty(new Name('keyword')));

$p = $r->getProperty(new Name('keyword'));
var_dump($p->getName());

$m = (new ReflectionClass('Target'))->getMethod(new Name('method'));
var_dump($m->getName());
var_dump($m->getParameters()[0]->getDefaultValue());
---
bool(true)
string(7) "keyword"
string(6) "method"
string(1) "x"
