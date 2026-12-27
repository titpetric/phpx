name: a coalesce assignment reads and writes a magic property
description: >
  `$obj->p ??= v` is `isset($obj->p) ? $obj->p : ($obj->p = v)` for an
  overloaded property: __isset answers first, __get runs only when it says the
  property holds a value, and __set takes the write when it does not. Reading
  the raw slot skipped __set, so Eloquent's `$booking->booking_number ??= ...`
  left the attribute unset. A declared property keeps its own slot and calls
  neither magic method. Expected output is php 8.4's.
---
<?php
class Magic {
    private array $attrs = [];

    public function __isset($name) {
        echo "isset:", $name, " ";
        return isset($this->attrs[$name]);
    }

    public function __get($name) {
        echo "get:", $name, " ";
        return $this->attrs[$name] ?? null;
    }

    public function __set($name, $value) {
        echo "set:", $name, "=", $value, " ";
        $this->attrs[$name] = $value;
    }

    public function attrs(): array {
        return $this->attrs;
    }
}

$m = new Magic();
$m->slug ??= "first";
echo "\nslug=", $m->slug, "\n";
$m->slug ??= "second";
echo "\nslug=", $m->slug, "\n";
var_dump($m->attrs());

$m->empty = null;
$m->empty ??= "filled";
echo "\nempty=", $m->empty, "\n";

class Declared {
    public ?string $slug = null;

    public function __set($name, $value) {
        echo "unexpected set:", $name, " ";
    }
}

$d = new Declared();
$d->slug ??= "kept";
echo "declared=", $d->slug, "\n";
---
isset:slug set:slug=first 
slug=get:slug first
isset:slug get:slug 
slug=get:slug first
array(1) {
  ["slug"]=>
  string(5) "first"
}
set:empty= isset:empty set:empty=filled 
empty=get:empty filled
declared=kept
