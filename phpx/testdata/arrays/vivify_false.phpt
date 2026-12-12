name: a container auto-vivified from false
description: >
  An offset assignment takes null or false as an empty array and builds the
  path below it, so `$report->chart['bar']` on a property holding false leaves
  the property an array. PHP 8.1 deprecated the false conversion but kept it,
  so the script runs and prints the array; the deprecation is not on stdout.
  The path is walked through a property, a variable and a false element of an
  array, and null does the same with no deprecation. akaunting's report
  classes declare `$chart = false` and then set the formatter by this path.
  The expected output is what php prints for this source.
---
<?php

class Report
{
    public $chart = false;
}

$report = new Report();
$report->chart['bar']['yaxis']['labels']['formatter'] = 'money';
var_dump($report->chart);

$a = false;
$a['x']['y'] = 1;
var_dump($a);

$b = ['tax' => false];
$b['tax']['withheld'] = 2;
var_dump($b);

$c = null;
$c['a'] = 3;
var_dump($c);
?>
---
array(1) {
  ["bar"]=>
  array(1) {
    ["yaxis"]=>
    array(1) {
      ["labels"]=>
      array(1) {
        ["formatter"]=>
        string(5) "money"
      }
    }
  }
}
array(1) {
  ["x"]=>
  array(1) {
    ["y"]=>
    int(1)
  }
}
array(1) {
  ["tax"]=>
  array(1) {
    ["withheld"]=>
    int(2)
  }
}
array(1) {
  ["a"]=>
  int(3)
}
