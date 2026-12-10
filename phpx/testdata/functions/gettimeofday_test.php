<?php
$t = gettimeofday();
echo implode(',', array_keys($t)), "\n";
var_dump(is_int($t['sec']), is_int($t['usec']));
var_dump($t['usec'] >= 0 && $t['usec'] < 1000000);
var_dump($t['sec'] <= time() + 1);
var_dump(is_float(gettimeofday(true)));
var_dump(abs(gettimeofday(true) - microtime(true)) < 5);
