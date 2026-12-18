name: A numeric string reaches an int parameter
description: >
  php's coercive mode converts a numeric string to a declared int, on a host
  method as on a builtin. simshaun/recurr's `DateUtil` passes
  `$dt->format('Y')`, a string, to `DateTime::setDate()`, and akaunting's
  recurring-invoice command stopped at the fork's refusal. A string that is
  not numeric still answers php's TypeError, which the fork keeps without the
  parameter name. php defines the expected output.
---
<?php

$d = new DateTime('2026-05-04');
$d->setDate('2027', '1', '2');
echo $d->format('Y-m-d'), "\n";

echo str_repeat('x', '3'), "\n";
?>
---
2027-01-02
xxx
