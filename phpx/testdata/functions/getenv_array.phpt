name: getenv with no argument answers the script environment as an array
description: >
  php's getenv() returns an associative array of the script environment when
  called with no argument, and one variable's value or false with a name. The
  array unions with $_ENV as a php array does, and a name the environment does
  not hold answers false. Expected output is php 8.4's.
---
<?php
$all = getenv();
var_dump(is_array($all));
var_dump(isset($all['PATH']));
var_dump($all['PATH'] === getenv('PATH'));
var_dump(getenv('PHPX_SURELY_NOT_SET_XYZ') === false);
$name = 'PHPX_TEST_GETENV';
var_dump(getenv($name));
$union = $_ENV + getenv();
var_dump(isset($union['PATH']));
---
bool(true)
bool(true)
bool(true)
bool(true)
bool(false)
bool(true)
