name: isset(), empty() and ?? ask a magic property in php's order
description: >
  A property a class does not hold is read through __isset and __get in the
  order php compiles: isset() answers from __isset alone, even when the object
  is a computed expression such as (new C)->p; an intermediate property of a
  chain and the left operand of ?? call __get only after __isset answers true;
  empty() always needs the value; and an index key in any of them is an
  ordinary read, so a property there calls __get with no __isset before it.
  The expected output is php 8.4's. Livewire's Component::__isset and
  Filament's dynamic page properties read a missing $record this way.
---
<?php

class Magic {
    public function __isset($name) {
        echo "isset:", $name, " ";
        return $name !== "absent";
    }
    public function __get($name) {
        echo "get:", $name, " ";
        if ($name === "seven") {
            return 7;
        }
        if ($name === "arr") {
            return ["empty" => null, "full" => 1];
        }
        return $this;
    }
}

$o = new Magic();
echo "isset single: ";
var_dump(isset($o->a));
echo "isset new base: ";
var_dump(isset((new Magic())->a));
echo "isset chain: ";
var_dump(isset($o->a->b));
echo "coalesce single: ";
var_dump($o->a ?? "default");
echo "coalesce absent: ";
var_dump($o->absent ?? "default");
echo "empty: ";
var_dump(empty($o->a));
$keyed = [7 => "seven"];
echo "isset key read: ";
var_dump(isset($keyed[$o->seven]));
echo "coalesce key read: ";
var_dump($keyed[$o->seven] ?? "default");
echo "isset base once: ";
var_dump(isset($o->arr["full"]));
echo "isset base null: ";
var_dump(isset($o->arr["empty"]));
---
isset single: isset:a bool(true)
isset new base: isset:a bool(true)
isset chain: isset:a get:a isset:b bool(true)
coalesce single: isset:a get:a object(Magic)#1 (0) {
}
coalesce absent: isset:absent string(7) "default"
empty: isset:a get:a bool(false)
isset key read: get:seven bool(true)
coalesce key read: get:seven string(5) "seven"
isset base once: isset:arr get:arr bool(true)
isset base null: isset:arr get:arr bool(false)
