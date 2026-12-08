name: a weak-mode call coerces an argument to the parameter's declared scalar type
description: >
  php converts an argument to the scalar a parameter declares when the call is
  not strict: an int, a float or a bool reaches a string parameter as its
  spelling, a numeric string reaches an int or a float parameter, and a
  Stringable object reaches a string parameter as its __toString(). A union
  keeps a value whose own type is a member and otherwise prefers int, then
  float, then string, then bool. A value php cannot convert is a TypeError.
  Expected output is php 8.4's. Livewire's component update passes a
  Stringable into ReflectionProperty, which php's internal signature coerces.
---
<?php

class Str
{
    public function __toString(): string
    {
        return "stringable";
    }
}

function takesString(string $v)
{
    var_dump($v);
}

function takesInt(int $v)
{
    var_dump($v);
}

function takesFloat(float $v)
{
    var_dump($v);
}

function takesBool(bool $v)
{
    var_dump($v);
}

function takesIntOrString(int|string $v)
{
    var_dump($v);
}

function takesIntOrFloat(int|float $v)
{
    var_dump($v);
}

function takesStrings(string ...$parts)
{
    var_dump($parts);
}

takesString(42);
takesString(4.5);
takesString(true);
takesString(new Str());

takesInt("42");
takesInt(4.9);
takesInt(true);

takesFloat("4.5");
takesFloat(4);

takesBool(0);
takesBool("0");
takesBool("false");

takesIntOrString(42);
takesIntOrString("42");
takesIntOrString(4.5);

takesIntOrFloat("2");
takesIntOrFloat("2.5");

takesStrings(1, 2.5, true);

try {
    takesInt("abc");
} catch (TypeError $e) {
    echo get_class($e), "\n";
}

try {
    takesString([]);
} catch (TypeError $e) {
    echo get_class($e), "\n";
}

try {
    takesInt(new Str());
} catch (TypeError $e) {
    echo get_class($e), "\n";
}
---
string(2) "42"
string(3) "4.5"
string(1) "1"
string(10) "stringable"
int(42)
int(4)
int(1)
float(4.5)
float(4)
bool(false)
bool(false)
bool(true)
int(42)
string(2) "42"
int(4)
int(2)
float(2.5)
array(3) {
  [0]=>
  string(1) "1"
  [1]=>
  string(3) "2.5"
  [2]=>
  string(1) "1"
}
TypeError
TypeError
TypeError
