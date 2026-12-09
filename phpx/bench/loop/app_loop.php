<?php
function step(int $a, int $b): int
{
	return $a + $b;
}

class Acc
{
	public int $n = 0;
	public string $tag = "x";
	public float $f = 1.5;
}

$acc = new Acc();
$t = 0;
for ($i = 0; $i < 300000; $i++) {
	$t = $t + $i;
	$t = step($t, 1);
	if (($i % 2) == 0) {
		$t = $t + 1;
	}
	$acc->n = $acc->n + 1;
}
echo $t, " ", $acc->n, "\n";
