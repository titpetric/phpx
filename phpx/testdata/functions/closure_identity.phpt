---
name: two closures are equal only to themselves
description: >
  php compares two Closure objects by identity, so `==` and `===` are true
  only for the same closure, and `<=>` answers 1 for two distinct ones even
  when both carry the same body. Loose array_search and in_array inherit the
  rule, so an event bus that removes a listener by array_search takes out the
  referenced closure and not the first one that compares equal. Livewire's
  release-token and persistent-middleware dehydrate hooks are removed by a
  temporary listener in the test renderer. A loose match dropped a permanent
  listener each time and akaunting's TabPinTest stopped on the release token.
  The expected output is what php 8.4 printed.
---
<?php
$a = function () { return 1; };
$b = function () { return 1; };
$c = $a;

var_dump($a == $b);
var_dump($a === $b);
var_dump($a == $c);
var_dump($a === $c);
var_dump($a <=> $b);

$listeners = [$a, $b];
var_dump(array_search($b, $listeners));
var_dump(array_search($c, $listeners));
var_dump(in_array($a, [$b]));

$kept = array_values(array_filter($listeners, fn ($l) => $l !== $a));
var_dump(count($kept));
var_dump($kept[0] === $b);
---
bool(false)
bool(false)
bool(true)
bool(true)
int(1)
int(1)
int(0)
bool(false)
int(1)
bool(true)
