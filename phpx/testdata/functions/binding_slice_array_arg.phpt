---
name: a binding's Go slice answers as a PHP array when passed straight on
description: >
  str_split() answers a Go slice that a variable takes as a PHP array; passing
  its result straight into another binding, as vsprintf($format, str_split(...))
  does, must reach that binding as the array too. Expected output is php 8.4's.
---
<?php
var_dump(vsprintf('%s-%s', str_split('abcd', 2)));
var_dump(implode('', str_split('abc', 1)));
---
string(5) "ab-cd"
string(3) "abc"
