name: hash_hkdf and hash_pbkdf2 derive keys like php
description: >
  hash_hkdf expands a key with optional info and salt, and hash_pbkdf2 derives one over a salt and iteration count, answering hex or raw bytes with php's length argument. Expected output is php 8.4's.
---
<?php
var_dump(bin2hex(hash_hkdf('sha256', 'key', 16, 'info', 'salt')));
var_dump(bin2hex(hash_hkdf('sha256', 'key')));
var_dump(bin2hex(hash_pbkdf2('sha256', 'password', 'salt', 2, 16)));
var_dump(strlen(hash_pbkdf2('sha256', 'password', 'salt', 2)));
var_dump(bin2hex(hash_pbkdf2('sha256', 'password', 'salt', 2, 16, true)));
---
string(32) "9ca0d662557439e3b83365f2da4626d3"
string(64) "80c724c4a65d79568fc3606753c192adcc24bc263286767d4410269d8093c372"
string(32) "61653464306339356166366234366433"
int(64)
string(32) "ae4d0c95af6b46d32d0adff928f06dd0"
