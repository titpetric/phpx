name: a magic call receives named arguments as keys of its array
description: >
  php's __call and __callStatic keep the name of a named argument as the key of
  the $arguments array, so an unpacked string-keyed array arrives keyed and the
  name never reaches the script as a value. Livewire's lifecycle hooks spread
  ['view' => ..., 'data' => ...] into wrap($component)->$method(...), which
  reaches the component through __call, then reindex with array_values() before
  calling the real method. Expected output is php 8.4's. The bytecode engine
  declines a program that declares __call, so the whole of it runs on the
  interpreter.
runner:
  flatstack: false
---
<?php
class Target
{
    public function method()
    {
        echo "target method\n";
    }

    public static function staticMethod()
    {
        echo "target static\n";
    }
}

class Magic
{
    public function __call($name, $arguments)
    {
        var_export($arguments);
        echo "\n";
        (new Target())->$name(...array_values($arguments));
    }

    public static function __callStatic($name, $arguments)
    {
        var_export($arguments);
        echo "\n";
        Target::$name(...array_values($arguments));
    }
}

$magic = new Magic();
$magic->method(...['view' => 'page', 'data' => ['a' => 1]]);
$magic->method(view: 'page', data: 2);
Magic::staticMethod(...['x' => 1]);
---
array (
  'view' => 'page',
  'data' => 
  array (
    'a' => 1,
  ),
)
target method
array (
  'view' => 'page',
  'data' => 2,
)
target method
array (
  'x' => 1,
)
target static
