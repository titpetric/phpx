name: a reference a returned frame leaves in an array collapses to a value
description: >
  A by-reference setter like Laravel's Arr::set() walks a nested array with
  "$array = &$array[$key]" and returns. php collapses the reference each element
  held once the local name goes away, so a copy of the array no longer writes
  through the element. The fork kept the cell, so Livewire's property reflection
  and dehydrate handed a component's mountedActionsData array out by alias and
  wrote the dehydrated tuple back into the component. Expected output is php
  8.4's. The bytecode engine declines a program with a reference outside
  `foreach`, so its column skips.
runner:
  flatstack: false
---
<?php
function setPath(&$array, string $key, $value) {
    $parts = explode('.', $key);
    $last = array_pop($parts);
    foreach ($parts as $part) {
        if (!isset($array[$part]) || !is_array($array[$part])) {
            $array[$part] = [];
        }
        $array = &$array[$part];
    }
    $array[$last] = $value;
}

class Component {
    public array $mountedActionsData = [];
}

$c = new Component;
setPath($c->mountedActionsData, '0.type', 'transfer');
setPath($c->mountedActionsData, '0.posted_at', '2026-12-21');

$data = $c->mountedActionsData;
$data[0]['type'] = ['transfer', ['s' => 'enm']];
echo json_encode($c->mountedActionsData), "\n";

$data[0] = ['replaced'];
echo json_encode($c->mountedActionsData), "\n";

$x = 1;
$arr = [];
$arr[0] = &$x;
unset($x);
$copy = $arr;
$copy[0] = 5;
echo json_encode($arr), "\n";

$y = 1;
$holder = [];
$holder[0] = &$y;
$holder[1] = &$y;
$copy = $holder;
$copy[0] = 9;
echo json_encode($holder), "\n";
---
[{"type":"transfer","posted_at":"2026-12-21"}]
[{"type":"transfer","posted_at":"2026-12-21"}]
[1]
[9,9]
