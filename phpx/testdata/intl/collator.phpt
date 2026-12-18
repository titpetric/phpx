name: collator
description: >
  Collator compares and sorts through Go's CLDR tables, which agree with php's ICU for the cases below, including the numeric attribute. Expected output is php 8.4's intl.
---
<?php

$c = new Collator("en_US");
foreach ([["a", "b"], ["b", "a"], ["a", "a"], ["ä", "a"], ["Z", "a"]] as $p) {
    echo "cmp ", $p[0], " ", $p[1], " => ", $c->compare($p[0], $p[1]), "\n";
}
$c->setAttribute(Collator::NUMERIC_COLLATION, Collator::ON);
echo "numeric a2 a10 => ", $c->compare("a2", "a10"), "\n";
$arr = ["banana", "apple", "Cherry"];
$c->sort($arr);
echo "sort ", implode(",", $arr), "\n";
$arr = ["b" => "banana", "a" => "apple", "c" => "Cherry"];
$c->asort($arr);
foreach ($arr as $k => $v) {
    echo $k, "=", $v, " ";
}
echo "\n";
---
cmp a b => -1
cmp b a => 1
cmp a a => 0
cmp ä a => 1
cmp Z a => 1
numeric a2 a10 => -1
sort apple,banana,Cherry
a=apple b=banana c=Cherry 
