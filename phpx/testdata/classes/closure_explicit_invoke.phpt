name: A closure, a method and a function answer an explicit __invoke()
description: >
  php's Closure covers a closure literal, a method bound to its receiver and a
  declared function, and each answers `->__invoke(...)` with the call the
  callable makes. Laravel's validator invokes a rule's closure through
  `$this->callback->__invoke(...)`, and the fork handed the Go method the
  callback's first script argument, so every closure rule raised a TypeError
  and an app's create form never validated. php defines the expected output.
---
<?php

class Holder
{
	public function tag($who)
	{
		return 'tag ' . $who;
	}

	public static function up($who)
	{
		return strtoupper($who);
	}
}

$closure = function ($who, $greeting = 'hi') {
	return $greeting . ' ' . $who;
};
echo 'closure: ', $closure->__invoke('world'), "\n";

$holder = new Holder;
$method = $holder->tag(...);
echo 'method: ', $method->__invoke('here'), "\n";

$static = Holder::up(...);
echo 'static: ', $static->__invoke('loud'), "\n";

$function = strlen(...);
echo 'function: ', $function->__invoke('four'), "\n";

$invokable = new class {
	public function __invoke($who)
	{
		return 'object ' . $who;
	}
};
echo 'object: ', $invokable->__invoke('called'), "\n";

echo 'callable: ', is_callable($closure), "\n";
?>
---
closure: hi world
method: tag here
static: LOUD
function: 4
object: object called
callable: 1
