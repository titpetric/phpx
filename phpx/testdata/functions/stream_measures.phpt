name: stream_is_local, fgetc and fpassthru read php's stream surface
description: >
  stream_is_local separates local wrappers from remote and data URLs, fgetc reads one byte at a time and answers false at the end, and fpassthru copies what remains to the output and answers the byte count. Expected output is php 8.4's.
---
<?php
var_dump(stream_is_local('/tmp/example.txt'));
var_dump(stream_is_local('file:///tmp/example.txt'));
var_dump(stream_is_local('http://example.com/example.txt'));
var_dump(stream_is_local('php://memory'));
var_dump(stream_is_local('data:text/plain,hello'));
$h = fopen('php://memory', 'w+b');
fwrite($h, "abc\ndef");
rewind($h);
var_dump(fgetc($h), fgetc($h));
ob_start();
var_dump(fpassthru($h));
$rest = ob_get_clean();
var_dump($rest);
---
bool(true)
bool(true)
bool(false)
bool(true)
bool(false)
string(1) "a"
string(1) "b"
string(12) "c
defint(5)
"
