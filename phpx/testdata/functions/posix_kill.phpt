---
name: posix_kill probes a process id with signal 0
description: >
  posix_kill() sends a signal to a process id, with 0 probing whether it
  exists, and answers false when the kernel refuses it. Expected output is
  php 8.4's.
---
<?php
var_dump(posix_kill(getmypid(), 0));
var_dump(posix_kill(2147483647, 0));
---
bool(true)
bool(false)
