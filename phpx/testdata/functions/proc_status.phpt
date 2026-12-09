name: proc_get_status() sees the child end
description: >
  proc_get_status() answers running false once the child exits and reports its
  exit code, so a poll loop ends. proc_close() answers the same code. Expected
  output is php 8.4's.
---
<?php
$p = proc_open(['sh', '-c', 'exit 3'], [1 => ['pipe', 'w']], $pipes);
$n = 0;
do {
    usleep(10000);
    $s = proc_get_status($p);
} while ($s['running'] && $n++ < 200);
var_dump($s['running'], $s['exitcode']);
var_dump(proc_close($p));
---
bool(false)
int(3)
int(3)
