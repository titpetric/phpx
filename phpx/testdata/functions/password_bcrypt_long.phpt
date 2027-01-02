---
name: bcrypt keeps the first 72 bytes and refuses a null byte
description: >
  PHP's password_hash and password_verify use the first 72 bytes of a bcrypt
  password, so a longer password hashes and verifies as its 72-byte prefix,
  while a password with a null byte raises ValueError on hash and verifies
  false against any hash. Expected output is php 8.4's.
---
<?php
$p72 = str_repeat('a', 72);
$p100 = str_repeat('a', 100);
$h = password_hash($p100, PASSWORD_BCRYPT, ['cost'=>4]);
var_dump(password_verify($p72, $h), password_verify($p100, $h));
var_dump(strlen($h));
try { password_hash("a\0b", PASSWORD_BCRYPT, ['cost'=>4]); } catch (Throwable $e) { echo get_class($e), ": ", $e->getMessage(), "\n"; }
var_dump(password_verify("a\0b", $h));
---
bool(true)
bool(true)
int(60)
ValueError: Bcrypt password must not contain null character
bool(false)
