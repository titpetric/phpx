name: fwrite() stops at its length
description: >
  fwrite() and fputs() take an optional length and write at most that many
  bytes. A null length writes the whole string and a length of zero or less
  writes nothing. Expected output is php 8.4's.
---
<?php
$f = fopen('php://temp', 'w+');
var_dump(fwrite($f, 'abcdef', 3));
rewind($f);
var_dump(fread($f, 100));
var_dump(fwrite($f, 'xyz', 0));
var_dump(fwrite($f, 'q', null));
rewind($f);
var_dump(fread($f, 100));
var_dump(fputs($f, '12345', 2));
rewind($f);
var_dump(fread($f, 100));
---
int(3)
string(3) "abc"
int(0)
int(1)
string(4) "abcq"
int(2)
string(6) "abcq12"
