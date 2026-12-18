name: ReflectionClass answers a lazy ghost and a lazy proxy
description: >
  php 8.4's ReflectionClass::newLazyGhost() runs its initializer on the
  instance's first use and newLazyProxy() answers the real instance a factory
  returns. Livewire restores a model from the request through
  `makeLazyProxy()` and only the tests' model assertions read it, so the fork
  answers an eager ghost and proxy; each still answers the reflected class and
  the value the factory set. The identity of an uninitialised object is php's
  own, and the fork documents it as a divergence. php defines the expected
  output for what both runtimes answer.
---
<?php

class Proxied
{
	public $value = 'declared';

	public function say()
	{
		return 'said ' . $this->value;
	}
}

$reflector = new ReflectionClass(Proxied::class);

$ghost = $reflector->newLazyGhost(function ($instance) {
	$instance->value = 'ghost';
});
echo 'ghost: ', get_class($ghost), ' ', $ghost->value, "\n";

$real = new Proxied;
$real->value = 'proxied';
$proxy = $reflector->newLazyProxy(function () use ($real) {
	return $real;
});
echo 'proxy: ', get_class($proxy), ' ', $proxy->value, "\n";

echo 'uninitialized: ', var_export($reflector->isUninitializedLazyObject($proxy), true), "\n";
echo 'initialized: ', get_class($reflector->initializeLazyObject($proxy)), "\n";
?>
---
ghost: Proxied ghost
proxy: Proxied proxied
uninitialized: false
initialized: Proxied
