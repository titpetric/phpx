name: Closure::fromCallable keeps the object and scope a reflection reads
description: >
  fromCallable over an instance method answers a closure bound to that
  instance, and ReflectionFunction reports the same this and scope class
  ReflectionFunction reports for the method's declaring class. A callable
  naming a plain function has no this.
---
<?php
class Greeter
{
    public function hello(): string { return "hi from " . get_class($this); }
}
$g = new Greeter();
$c = Closure::fromCallable([$g, 'hello']);
echo $c(), "\n";
$a = new ReflectionFunction($c);
var_dump($a->getClosureThis() === $g);
var_dump($a->getClosureScopeClass()?->getName());
$s = Closure::fromCallable('strlen');
$b = new ReflectionFunction($s);
var_dump($b->getClosureThis());
---
hi from Greeter
bool(true)
string(7) "Greeter"
NULL
