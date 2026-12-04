name: a pattern closes at its first unescaped delimiter and carries known modifiers
description: >
  php reads the closing delimiter as the first unescaped one, so "//x//i" is
  an empty body with the modifiers "x//i" and does not compile; an unknown
  modifier, a missing delimiter, an alphanumeric delimiter and an empty pattern
  all answer false. php skips every ASCII whitespace before the opening
  delimiter, but only a space, a newline or a carriage return between the
  closing delimiter and the modifiers, so a tab there answers false. The
  Mention extension relies on an invalid pattern answering false. Expected
  output is php 8.4's.
---
<?php
var_dump(@preg_match('//x//i', ''));
var_dump(@preg_match('/a/b/', 'a/b'));
var_dump(preg_match('#a/b#', 'a/b'));
var_dump(preg_match('/a\/b/', 'a/b'));
var_dump(@preg_match('', ''));
var_dump(@preg_match('abc', 'abc'));
var_dump(preg_match('//', 'x'));
var_dump(@preg_match(' /foo/ ', 'foo'));
var_dump(@preg_match(" /foo/i ", 'FOO'));
var_dump(@preg_match('/foo/ i', 'FOO'));
var_dump(@preg_match("/foo/i m", 'FOO'));
var_dump(@preg_match("\t/foo/", 'foo'));
var_dump(@preg_match("\n/foo/\n", 'foo'));
var_dump(@preg_match("/foo/\ti", 'FOO'));
var_dump(@preg_match("/foo/i\t", 'FOO'));
var_dump(@preg_match("/foo/ \t", 'foo'));
---
bool(false)
bool(false)
int(1)
int(1)
bool(false)
bool(false)
int(1)
int(1)
int(1)
int(1)
int(1)
int(1)
int(1)
bool(false)
bool(false)
bool(false)
