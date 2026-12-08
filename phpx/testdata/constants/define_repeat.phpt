name: define() refuses a second definition
description: >
  define() answers false for a name that already holds a value and leaves the
  first value in place, as php does; a new name answers true. Expected output
  is php 8.4's.
---
<?php
define('PHPX_REPEAT', 1);
var_dump(@define('PHPX_REPEAT', 2));
var_dump(PHPX_REPEAT);
var_dump(define('PHPX_NEW', 3));
var_dump(PHPX_NEW);
---
bool(false)
int(1)
bool(true)
int(3)
