<?php
// A filter appended to a stream runs on every write or read through the same
// handle. php's built-ins cover case folding, rot13 and base64, and the base64
// encoder buffers until the stream closes or the filter is removed.
$h = fopen('php://memory', 'w+b');
$f = stream_filter_append($h, 'string.toupper', STREAM_FILTER_WRITE);
var_dump(is_resource($f), get_resource_type($f));
var_dump(fwrite($h, "hello filter\n"));
rewind($h);
var_dump(stream_get_contents($h));
fclose($h);

$h = fopen('php://memory', 'w+b');
fwrite($h, "hello\nworld\n");
rewind($h);
stream_filter_append($h, 'string.toupper', STREAM_FILTER_READ);
var_dump(fgets($h));
var_dump(fread($h, 5));
var_dump(fread($h, 5));
var_dump(feof($h));
fclose($h);

$h = fopen('php://memory', 'w+b');
fwrite($h, "abcdefghij");
rewind($h);
stream_filter_append($h, 'convert.base64-encode', STREAM_FILTER_READ, ['line-length' => 8, 'line-break-chars' => "|"]);
var_dump(fread($h, 100));
var_dump(feof($h));
fclose($h);

$h = fopen('php://memory', 'w+b');
$f = stream_filter_append($h, 'convert.base64-encode', STREAM_FILTER_WRITE, ['line-length' => 8, 'line-break-chars' => "|"]);
fwrite($h, "abcdefghijklmnop");
var_dump(stream_filter_remove($f));
rewind($h);
var_dump(stream_get_contents($h));
fclose($h);
