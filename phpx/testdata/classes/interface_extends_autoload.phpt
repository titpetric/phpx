name: an interface an interface extends loads before instanceof walks the chain
description: >
  A class implements an interface whose parent is declared in another file;
  php autoloads the whole chain so instanceof against the root interface
  holds. The chain walk stopped at the first parent it had not loaded, and
  AlgorithmManager's Algorithm parameter check refused RSAOAEP.
---
<?php
spl_autoload_register(function ($class) {
	if ($class === 'RootAlgorithm') {
		eval('interface RootAlgorithm { public function name(): string; }');
	} elseif ($class === 'KeyEncryption') {
		eval('interface KeyEncryption extends RootAlgorithm { public function name(): string; }');
	}
});
eval('class RsaOaep implements KeyEncryption { public function name(): string { return "RSA-OAEP"; } }');
$algo = new RsaOaep();
var_dump($algo instanceof RootAlgorithm);
function registerAlgorithm(RootAlgorithm $algorithm): string { return $algorithm->name(); }
echo registerAlgorithm($algo), "\n";
---
bool(true)
RSA-OAEP
