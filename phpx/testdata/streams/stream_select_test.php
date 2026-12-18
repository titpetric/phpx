<?php
$p = proc_open(['sh', '-c', "sleep 0.5; printf bye"], [0 => ['pipe', 'r'], 1 => ['pipe', 'w'], 2 => ['pipe', 'w']], $pipes);

$w = [$pipes[0]];
$r = $e = [];
$n = stream_select($r, $w, $e, 0, 0);
var_dump($n, count($w));

$r = [$pipes[1]];
$w = $e = [];
$n = stream_select($r, $w, $e, 0, 100000);
var_dump($n, count($r));

usleep(600000);

$r = [$pipes[1]];
$w = $e = [];
$n = stream_select($r, $w, $e, 1);
var_dump($n, count($r), stream_get_contents($pipes[1]));

$r = [$pipes[1]];
$w = $e = [];
$n = stream_select($r, $w, $e, 1);
var_dump($n, count($r));

proc_close($p);
?>
