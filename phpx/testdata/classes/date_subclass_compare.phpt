name: two dates of a script subclass order by the moment they name
description: >
  php's comparison operators order two instances of a class that extends a host
  date class by the moment the host value names, not by their property tables.
  Carbon's iteration compares its own DateTime subclasses, and phpx ordered the
  property tables, so two equal moments from distinct objects read unequal and
  sort() left the list in creation order. Expected output is php 8.4's.
---
<?php
class D extends DateTimeImmutable {}

$a = new D('2024-01-01 00:00:00');
$b = new D('2024-02-01 00:00:00');
$c = new D('2024-01-01 00:00:00');

var_dump($a < $b, $a > $b, $a == $b, $a == $c, $a <=> $b, $a <=> $c);

$list = [$b, $a, $c];
sort($list);
foreach ($list as $d) {
    echo $d->format('Y-m-d'), "\n";
}

$p = new DateTimeImmutable('2024-01-15 00:00:00');
var_dump($a < $p, $p < $b);
---
bool(true)
bool(false)
bool(false)
bool(true)
int(-1)
int(0)
2024-01-01
2024-01-01
2024-02-01
bool(true)
bool(true)
