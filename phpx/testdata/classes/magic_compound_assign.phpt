name: a compound assignment reads and writes a magic property
description: >
  A class without a declared property answers a compound assignment through
  __get and __set, as php resolves an overloaded property read and write:
  `$m->slug .= '-next'`, `$m->count += 2` and `$m->letter++` each call __get
  for the current value and __set for the result. A declared property keeps its
  own slot and calls neither magic method. Expected output is php 8.4's.
  Laravel's HasUniqueSlug retries a slug collision with `$this->slug .= '-...'`,
  and reading the raw slot made the retry insert the bare suffix.
---
<?php

class Magic {
    private array $attrs = [];

    public function __get($name) {
        echo "get:", $name, " ";
        return $this->attrs[$name] ?? null;
    }

    public function __set($name, $value) {
        echo "set:", $name, "=", $value, " ";
        $this->attrs[$name] = $value;
    }
}

$m = new Magic();
echo "concat: ";
$m->slug = "base";
$m->slug .= "-next";
echo "\nvalue=", $m->slug, "\n";

echo "add: ";
$m->count = 1;
$m->count += 2;
echo "\nvalue=", $m->count, "\n";

echo "inc: ";
$m->letter = "a";
$m->letter++;
echo "\nvalue=", $m->letter, "\n";

class Declared {
    public string $slug = "base";

    public function __get($name) {
        echo "unexpected get:", $name, " ";
        return null;
    }

    public function __set($name, $value) {
        echo "unexpected set:", $name, " ";
    }
}

$d = new Declared();
$d->slug .= "-next";
echo "declared: ", $d->slug, "\n";
---
concat: set:slug=base get:slug set:slug=base-next 
value=get:slug base-next
add: set:count=1 get:count set:count=3 
value=get:count 3
inc: set:letter=a get:letter set:letter=b 
value=get:letter b
declared: base-next
