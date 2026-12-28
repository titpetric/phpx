name: json_validate answers php's validation and last error
description: >
  php's json_validate reports whether a string is well-formed json without building a value, records the failure in json_last_error like decode does, and counts the depth parameter as json_decode does. Expected output is php 8.4's.
---
<?php
var_dump(json_validate('{"a":1}'));
var_dump(json_last_error());
var_dump(json_validate('{bad}'));
var_dump(json_last_error(), json_last_error_msg());
var_dump(json_validate(str_repeat('[', 4).str_repeat(']', 4), 4));
var_dump(json_last_error());
var_dump(json_validate('not json', 512, JSON_INVALID_UTF8_IGNORE));
var_dump(json_validate("{\"a\":\"\xff\"}", 512, JSON_INVALID_UTF8_IGNORE));
---
bool(true)
int(0)
bool(false)
int(4)
string(12) "Syntax error"
bool(false)
int(1)
bool(false)
bool(true)
