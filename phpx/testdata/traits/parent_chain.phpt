name: 'parent:: in a trait composed by a class and its parent'
description: >
  A trait folded into a class and into its parent gives each class its own
  copy of the method, and `parent::` inside the child's copy runs the parent's
  copy and not itself. php recurses one level per composition; the fork used
  to resolve the parent's copy back to the child's and overflowed the stack.
  The expected section is what `php` printed.
---
<?php

trait Greets
{
	public function greet()
	{
		return static::class . ":" . parent::greet();
	}
}

class Base
{
	public function greet() { return "base"; }
}

class Middle extends Base
{
	use Greets;
}

class Leaf extends Middle
{
	use Greets;
}

echo (new Leaf())->greet(), "\n";
echo (new Middle())->greet(), "\n";
---
Leaf:Leaf:base
Middle:base
