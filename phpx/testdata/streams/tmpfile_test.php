<?php
// tmpfile() names the path it opened in stream_get_meta_data(); the file is a
// plain r+b handle on disk, and fstat() reads what it holds. A fixture runtime
// is rooted in its tree, so is_file() cannot see the temp path there; the
// five-app suite settles that check against php.
$h = tmpfile();
$m = stream_get_meta_data($h);
var_dump($m['uri'] !== '');
var_dump($m['mode'], $m['wrapper_type'], $m['stream_type'], $m['seekable']);
fwrite($h, 'hello');
var_dump(fstat($h)['size']);
fclose($h);

// A read that reaches the end raises php's end-of-file flag, so a loop that
// writes chunks until eof() terminates.
$h = tmpfile();
fwrite($h, 'abc');
rewind($h);
var_dump(strlen(fread($h, 8192)), feof($h));
var_dump(fread($h, 8192), feof($h));
fclose($h);

// php://output counts the bytes written, and a buffer captures them.
ob_start();
$out = fopen('php://output', 'w');
fwrite($out, 'abc');
var_dump(ftell($out));
fclose($out);
$written = ob_get_contents();
ob_end_clean();
var_dump($written);
