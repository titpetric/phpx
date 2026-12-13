name: a resource is identical only to itself
description: >
  php's === over two resource handles answers true only for the same handle,
  even when the Go value behind each is the same empty stream. Two
  `fopen('php://memory')` results and two stream contexts are not identical;
  a second variable holding one handle is. `==` and `!=` over handles compare
  the same way. Before this check the fallback deep-compared the Go values, so
  two distinct empty streams read identical. The expected section is what php
  8.4 printed.
---
<?php
$a = fopen('php://memory', 'r');
$b = fopen('php://memory', 'r');
$c = $a;
var_dump($a === $b);
var_dump($a === $a);
var_dump($a === $c);
var_dump($a != $b);
$ctx1 = stream_context_create();
$ctx2 = stream_context_create();
var_dump($ctx1 === $ctx2, $ctx1 === $ctx1);
$s = 'x';
var_dump($a === $s);
?>
---
bool(false)
bool(true)
bool(true)
bool(true)
bool(false)
bool(true)
bool(false)
