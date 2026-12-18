name: preg_match takes a leading (*UTF8) verb
description: >
  php's PCRE accepts the option-setting verbs before the pattern, and
  `(*UTF8)` turns UTF-8 mode on for the pattern and the subject. phpdotenv's
  `EntryParser::isValidName()` opens its name pattern with `(*UTF8)` and the
  `\p{Ll}` family, so the fork's engine has to read the verb for the library's
  `.env` parse to reach php's answer. Expected output is php 8.4's.
---
<?php
$name = '~(*UTF8)\A[\p{Ll}\p{Lu}\p{M}\p{N}_.]+\z~';
foreach (['APP_NAME', 'app_name', 'ÄPP_naïve', 'APP-NAME', '', 'a1'] as $n) {
    var_dump(preg_match($name, $n), preg_last_error());
}
var_dump(preg_match('~(*UTF8)\w+~', 'naïve'));
var_dump(preg_match('~(*UTF8)\A[a-z]+\z~', 'abc'));
var_dump(preg_match('~(*UCP)\w+~', 'naïve'));
var_dump(preg_last_error_msg());
---
int(1)
int(0)
int(1)
int(0)
int(1)
int(0)
int(0)
int(0)
int(0)
int(0)
int(1)
int(0)
int(1)
int(1)
int(1)
string(8) "No error"
