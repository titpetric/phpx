name: binary-prefixed strings and heredocs parse to php's values
description: >
  php's `b'x'`, `B"x"`, `b"a$x"`, `b<<<EOT` and `b<<<'RAW'` forms parse, since the binary prefix changes no value, and interpolate only under double quotes or heredoc. Expected output is php 8.4's.
---
<?php
$x = 'X';
var_dump(b'foo', B"bar", b'a{$x}b', B"a$x b");
echo b'x' . B"y", "\n";
echo b<<<EOT
hello $x
EOT;
echo "\n";
echo B<<<EOT
raw {$x}
EOT;
echo "\n";
echo b<<<'RAW'
raw $x
RAW;
echo "\n";
---
string(3) "foo"
string(3) "bar"
string(6) "a{$x}b"
string(4) "aX b"
xy
hello X
raw X
raw $x
