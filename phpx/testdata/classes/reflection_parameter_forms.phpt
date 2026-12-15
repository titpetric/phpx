name: ReflectionParameter's constructor takes php's function and parameter
description: >
  php builds a parameter from a function and the name or the position of one of
  its parameters: new ReflectionParameter(['Repo', 'find'], 'id'), a function's
  name, or a closure. The fork's prelude took only the description its own
  getParameters() passes, so a caller reaching the php form read an undefined
  "name" key on the two-element array and kept a null. PHPUnit's mock builder
  constructs one that way for every mocked method's parameters. Each refusal is
  php's message. The expected output is what php 8.4 printed.
runner:
  flatstack: false
---
<?php
class Repo { public function find($id, string $x = 'a') {} }
function fnc($a, $b) {}

$p = new ReflectionParameter(['Repo', 'find'], 'id');
var_dump($p->getName(), $p->getPosition());
var_dump((new ReflectionParameter(['Repo', 'find'], 1))->getName());
var_dump((new ReflectionParameter('fnc', 'b'))->getName());
$f = function ($a, $b) { return $a; };
var_dump((new ReflectionParameter($f, 'b'))->getName());

try { new ReflectionParameter(['Repo', 'find'], 'nope'); } catch (ReflectionException $e) { echo $e->getMessage(), "\n"; }
try { new ReflectionParameter('nope', 'x'); } catch (ReflectionException $e) { echo $e->getMessage(), "\n"; }
try { new ReflectionParameter(['Repo', 'nope'], 0); } catch (ReflectionException $e) { echo $e->getMessage(), "\n"; }

$m = new ReflectionMethod('Repo', 'find');
foreach ($m->getParameters() as $q) { echo $q->getName(), "/", $q->getPosition(), "/", get_class($q->getDeclaringClass()), "\n"; }
echo $m->getParameters()[0]->getDeclaringFunction()->getName(), "\n";
---
string(2) "id"
int(0)
string(1) "x"
string(1) "b"
string(1) "b"
The parameter specified by its name could not be found
Function nope() does not exist
Method Repo::nope() does not exist
id/0/ReflectionClass
x/1/ReflectionClass
find
