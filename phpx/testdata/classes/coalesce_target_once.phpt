name: ??= reads an array element's key once
description: >
  A `??=` used as a value, such as `$s .= '{' . ($levels[++$level] ??= ...)`,
  evaluated the target once to read it and again to write it, so the key's
  side effect ran twice. php evaluates the base and key once. league/csv's
  pretty printer relies on it, and 505 of its JSON comparisons failed.
  Expected output is php 8.4's.
---
<?php
class Levels {
    private array $l = [];
    public function run(): array {
        $level = 1;
        $s = '';
        $s .= '{' . ($this->l[++$level] ??= " I$level");
        $s .= '{' . ($this->l[++$level] ??= " J$level");
        return [$level, $s];
    }
}
[$level, $s] = (new Levels)->run();
echo $level, '|', $s, "\n";

$n = 0;
$list = [];
$list[$n++] ??= 'a';
echo $n, '|', $list[0], "\n";
---
3|{ I2{ J3
1|a
