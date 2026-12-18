name: number_styles
description: >
  NumberFormatter renders php's decimal, percent, scientific, spellout and ordinal styles with php's rounding: the shortest decimal spelling is rounded half-even, so 2.675 to two places is 2.68. Expected output is php 8.4's intl.
---
<?php

$f = new NumberFormatter("en_US", NumberFormatter::DECIMAL);
foreach ([1234567.891, 1234567.0, 0.5, -1234.5678, 0, 1.005, 2.675] as $v) {
    echo "dec $v => [", $f->format($v), "]\n";
}
$f->setAttribute(NumberFormatter::MAX_FRACTION_DIGITS, 2);
foreach ([1.005, 2.675, -0.125] as $v) {
    echo "d2 $v => [", $f->format($v), "]\n";
}
$f->setAttribute(NumberFormatter::FRACTION_DIGITS, 4);
echo "frac4 [", $f->format(1234.5), "]\n";
$f->setAttribute(NumberFormatter::GROUPING_USED, 0);
echo "nogroup [", $f->format(1234567.891), "]\n";
$p = new NumberFormatter("en_US", NumberFormatter::PERCENT);
foreach ([0.25, 25, 0.1234] as $v) {
    echo "pct $v => [", $p->format($v), "]\n";
}
$s = new NumberFormatter("en_US", NumberFormatter::SPELLOUT);
foreach ([0, 42, 1234, 1000001] as $v) {
    echo "spell $v => [", $s->format($v), "]\n";
}
$o = new NumberFormatter("en_US", NumberFormatter::ORDINAL);
foreach ([1, 2, 3, 4, 11, 12, 13, 21, 112] as $v) {
    echo "ord $v => [", $o->format($v), "]\n";
}
$sc = new NumberFormatter("en_US", NumberFormatter::SCIENTIFIC);
foreach ([1234.5, 0.00123, 1000] as $v) {
    echo "sci $v => [", $sc->format($v), "]\n";
}
echo "parse [", var_export($f->parse("1234.567"), true), "]\n";
echo "create [", (NumberFormatter::create("de_DE", NumberFormatter::DECIMAL))->format(1234.5), "]\n";
echo "locale [", $f->getLocale(), "]\n";
---
dec 1234567.891 => [1,234,567.891]
dec 1234567 => [1,234,567]
dec 0.5 => [0.5]
dec -1234.5678 => [-1,234.568]
dec 0 => [0]
dec 1.005 => [1.005]
dec 2.675 => [2.675]
d2 1.005 => [1]
d2 2.675 => [2.68]
d2 -0.125 => [-0.12]
frac4 [1,234.5000]
nogroup [1234567.8910]
pct 0.25 => [25%]
pct 25 => [2,500%]
pct 0.1234 => [12%]
spell 0 => [zero]
spell 42 => [forty-two]
spell 1234 => [one thousand two hundred thirty-four]
spell 1000001 => [one million one]
ord 1 => [1st]
ord 2 => [2nd]
ord 3 => [3rd]
ord 4 => [4th]
ord 11 => [11th]
ord 12 => [12th]
ord 13 => [13th]
ord 21 => [21st]
ord 112 => [112th]
sci 1234.5 => [1.2345E3]
sci 0.00123 => [1.23E-3]
sci 1000 => [1E3]
parse [1234.567]
create [1.234,5]
locale [en_US]
