---
name: flock and fopen c and x modes follow php
description: >
  EpeSiCRM's migration wizard holds a cross-process lock with fopen(c+) and
  flock(LOCK_EX | LOCK_NB), writes the owner label into the lock file and
  probes it from a second handle with LOCK_SH | LOCK_NB. Opening an existing
  file with c or c+ keeps its bytes, x+ refuses an existing path, and a
  second exclusive lock on the same path fails until the holder unlocks.
  Expected output is php 8.4's.
---
<?php
$path = "flock-" . bin2hex(random_bytes(4)) . ".lock";
@unlink($path);
$c = fopen($path, "c");
fwrite($c, "held");
fclose($c);
var_dump(file_get_contents($path));

$h = fopen($path, "c+");
var_dump(ftruncate($h, 0));
var_dump(fwrite($h, "owner"));
fflush($h);
var_dump(file_get_contents($path));
var_dump(flock($h, LOCK_EX | LOCK_NB));

$probe = fopen($path, "c+");
var_dump(flock($probe, LOCK_SH | LOCK_NB));
fclose($probe);
var_dump(file_get_contents($path));

var_dump(flock($h, LOCK_UN));
$probe = fopen($path, "r");
var_dump(flock($probe, LOCK_SH | LOCK_NB));
var_dump(flock($probe, LOCK_UN));
fclose($probe);
fclose($h);

var_dump(@fopen($path, "x+"));
@unlink($path);

---
string(4) "held"
bool(true)
int(5)
string(5) "owner"
bool(true)
bool(false)
string(5) "owner"
bool(true)
bool(true)
bool(true)
bool(false)
