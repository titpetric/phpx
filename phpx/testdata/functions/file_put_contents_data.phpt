name: file_put_contents accepts a readable stream or an array of values
description: >
  file_put_contents() copies the remaining bytes of a readable stream, joins
  an array's values in order, and accepts an object with __toString(). A
  write-only stream fails under @ and leaves the file empty, as php 8.4 does.
  Expected output is php 8.4's.
---
<?php
$src = "fpc-src.txt";
$dst = "fpc-dst.txt";
@unlink($src);
@unlink($dst);

file_put_contents($src, "abcdef");
$in = fopen($src, "r");
fread($in, 2);
var_dump(file_put_contents($dst, $in));
var_dump(file_get_contents($dst));
var_dump(is_resource($in));
var_dump(fread($in, 10));
var_dump(fclose($in));

var_dump(file_put_contents($dst, ["x", 1, "y"], FILE_APPEND));
var_dump(file_get_contents($dst));

$mem = fopen("php://memory", "r+");
fwrite($mem, "memory-bytes");
rewind($mem);
fread($mem, 7);
var_dump(file_put_contents($dst, $mem));
var_dump(file_get_contents($dst));
fclose($mem);

class Body { public function __toString(): string { return "object-body"; } }
var_dump(file_put_contents($dst, new Body()));
var_dump(file_get_contents($dst));

$out = fopen($dst, "r");
var_dump(@file_put_contents($dst, $out));
var_dump(file_get_contents($dst));
fclose($out);

@unlink($src);
@unlink($dst);
---
int(4)
string(4) "cdef"
bool(true)
string(0) ""
bool(true)
int(3)
string(7) "cdefx1y"
int(5)
string(5) "bytes"
int(11)
string(11) "object-body"
int(0)
string(0) ""
