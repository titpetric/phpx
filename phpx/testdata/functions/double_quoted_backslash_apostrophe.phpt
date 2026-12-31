name: a double-quoted string keeps the backslash before an apostrophe
description: >
  php's double-quoted string escapes only its own quote, so `"escape '\\'"`
  keeps the backslash and `"a\'b"` keeps it too, while a single-quoted string
  unescapes `\'` to an apostrophe. The lexer unescaped an apostrophe in a
  double-quoted string as well, so Laravel's SQLite grammar lost the escape
  character in `escape '\'` and SQLite rejected the query. Expected output is
  php 8.4's.
---
<?php
$a = "escape '\\' ";
$b = "a\'b";
$c = 'a\'b';
var_dump($a, strlen($a), $b, strlen($b), $c, strlen($c));
---
string(11) "escape '\' "
int(11)
string(4) "a\'b"
int(4)
string(3) "a'b"
int(3)
