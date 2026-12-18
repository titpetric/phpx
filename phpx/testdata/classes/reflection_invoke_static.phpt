name: ReflectionMethod invoke binds the reflected class
description: >
  invoke() on an inherited static method answers static::class as the class
  the reflection was made for, while getDeclaringClass() and a closure the
  method hands out keep the declaring class. Laravel's Eloquent boots a model
  by invoking each boot trait method through ReflectionMethod::invoke(null),
  and a booted callback that reads static::class registered its observer on
  Model instead of the subclass, so no eloquent event fired. php defines the
  expected output.
---
<?php

class Base
{
	public static function scope()
	{
		return static::class;
	}

	public function name()
	{
		return static::class;
	}
}

class Child extends Base
{
}

$method = new ReflectionMethod('Child', 'scope');
echo "new: ", $method->invoke(null), "\n";
echo "declaring: ", $method->getDeclaringClass()->getName(), "\n";
foreach ((new ReflectionClass('Child'))->getMethods() as $found) {
	if ($found->getName() === 'scope') {
		echo "getMethods: ", $found->invoke(null), "\n";
	}
}
$instance = new Child;
$name = new ReflectionMethod($instance, 'name');
echo "instance: ", $name->invoke($instance), "\n";
$closure = $method->getClosure();
echo "closure: ", $closure(), "\n";
?>
---
new: Child
declaring: Base
getMethods: Child
instance: Child
closure: Base
