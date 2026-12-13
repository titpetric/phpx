name: a stream is a resource with an id, and a closed one says so
description: >
  Resource id #n in a string, the id in an integer context, gettype and
  get_debug_type before and after fclose, is_resource false once closed,
  get_resource_type Unknown. The ids are normalised: a runtime numbers every
  handle it opened, so the first one a fixture sees depends on the fixtures
  the matrix ran before it. Expected output is php 8.4's.
runner:
  flatstack: false
---
<?php
ob_start();
$h = fopen('php://memory', 'w+'); $g = fopen('php://memory', 'r');
$a = get_resource_id($h); $b = get_resource_id($g);
echo (string) $h, '|', (int) $h, '|', "$g", '|', $a, '|', intval($g), "\n";
var_dump(gettype($h), get_debug_type($h), is_resource($h), get_resource_type($h));
fclose($h); var_dump(gettype($h), is_resource($h), get_debug_type($h), get_resource_type($h), preg_replace('/#\d+/', '#N', (string) $h));
$out = ob_get_clean();
$out = str_replace('|' . $a . '|', '|N|', $out);
$out = str_replace('|' . $b . "\n", "|N\n", $out);
echo preg_replace('/#\d+/', '#N', $out);
?>
---
Resource id #N|N|Resource id #N|N|N
string(8) "resource"
string(17) "resource (stream)"
bool(true)
string(6) "stream"
string(17) "resource (closed)"
bool(false)
string(17) "resource (closed)"
string(7) "Unknown"
string(14) "Resource id #N"
