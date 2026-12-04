name: gc_status answers php 8.3's twelve keys
description: >
  php 8.3 added the three collector times, the application time and the buffer
  size to gc_status(). phpunit 13.4's telemetry reads all twelve through a
  constructor typed float, so a shorter array fails the suite before its first
  test. Expected output is php 8.4's.
---
<?php
$s = gc_status();
echo implode(',', array_keys($s)), "\n";
foreach ($s as $k => $v) {
    echo $k, ':', gettype($v), "\n";
}
echo is_int($s['threshold']) ? "threshold-int\n" : "threshold-not-int\n";
---
running,protected,full,runs,collected,threshold,buffer_size,roots,application_time,collector_time,destructor_time,free_time
running:boolean
protected:boolean
full:boolean
runs:integer
collected:integer
threshold:integer
buffer_size:integer
roots:integer
application_time:double
collector_time:double
destructor_time:double
free_time:double
threshold-int
