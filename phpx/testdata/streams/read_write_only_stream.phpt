name: stream reads on a write-only handle answer php's empty string and false
description: >
  stream_get_contents() on a write-only stream such as STDOUT in a child
  process warns and answers the empty string under @, and fread() answers
  false, as php 8.4 does; neither is fatal. Expected output is php 8.4's.
---
<?php
var_dump(@stream_get_contents(STDOUT));
var_dump(@fread(STDOUT, 4));
---
string(0) ""
bool(false)
