name: an output buffer callback transforms its contents
description: >
  PHP's ob_start($callback) passes the level's text to the callback when the
  level is flushed or closed, and writes the callback's return instead. The fork
  accepted and ignored a callback, so Laravel's TestResponse::streamedContent()
  and tar-streaming exporters read an empty body. Expected output is php 8.4's.
---
<?php
$out = '';
ob_start(function (string $buffer) use (&$out): string { $out .= $buffer; return ''; });
echo "hello";
ob_end_clean();
var_dump($out);
ob_start(function (string $buffer): string { return strtoupper($buffer); });
echo "abc";
echo ob_get_clean(), "\n";
---
string(5) "hello"
abc
