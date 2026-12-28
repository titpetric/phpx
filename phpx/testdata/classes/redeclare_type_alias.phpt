name: a child may redeclare a property type through its alias
description: >
  php resolves a property's type through the file's namespace and `use`
  imports before comparing it with the parent's, so an alias of the same class
  is not a change. phpx compared the written names and refused the class
  composition.
---
<?php
namespace Example;

use Example\Package as BasePackage;

class Package {}

class P
{
	protected Package $package;
	public function loaded(): bool
	{
		return isset($this->package);
	}
}

class C extends P
{
	protected BasePackage $package;
}

$c = new C();
var_dump($c->loaded());
---
bool(false)
