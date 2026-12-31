name: ini_get reports the query argument separators
description: >
  Symfony's HeaderUtils::parseQuery() reads arg_separator.input and splits a
  query on its first character; ini_get answered false, so the separator became
  empty and explode() raised ValueError. Expected output is php 8.4's.
---
<?php
var_dump(ini_get('arg_separator.input'), ini_get('arg_separator.output'));
---
string(1) "&"
string(1) "&"
