---
name: a first-class callable reaches __call and __callStatic
description: >
  Koel's pipeline tests hand `$mock->next(...)` to a callback, where Mockery's
  mock provides next() through __call. php builds the closure and routes the
  call to the magic method; phpx answered "call to undefined method". Expected
  output is php 8.4's.
---
<?php
class MagicCallable
{
    public function __call(string $name, array $args): string
    {
        return $name . ':' . implode(',', $args);
    }

    public static function __callStatic(string $name, array $args): string
    {
        return 'static:' . $name . ':' . implode(',', $args);
    }
}

$object = new MagicCallable();
$instance = $object->next(...);
$static = MagicCallable::missing(...);
echo $instance('a', 'b'), "\n";
echo $static('c', 'd'), "\n";
---
next:a,b
static:missing:c,d
