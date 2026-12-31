name: IntlChar predicates classify characters as php does
description: >
  Filament's lcfirst_preserving_acronyms() calls IntlChar::isUUppercase() on
  the second character of a label, and the class was absent. The character
  predicates and case helpers answer over Unicode tables with php's types and
  null returns. Expected output is php 8.4's.
---
<?php
$cases = [
  ['isUUppercase','A'],['isUUppercase','a'],['isUUppercase','Ä'],['isUUppercase','1'],['isUUppercase',''],
  ['isULowercase','a'],['isUAlphabetic','x'],['isUWhiteSpace',' '],['isalpha','x'],['isalpha','1'],
  ['isalnum','1'],['isdigit','7'],['isxdigit','f'],['isspace',"\t"],['isblank',' '],['iscntrl',"\n"],
  ['isgraph','!'],['isprint',' '],['ispunct','!'],['istitle','ǅ'],['isdefined','A'],
];
foreach ($cases as [$m,$v]) {
  $out = IntlChar::$m($v);
  echo $m, '(', json_encode($v), ') = ', $out === null ? 'null' : ($out ? 'true' : 'false'), "\n";
}
echo IntlChar::ord('A'), ' ', IntlChar::chr(65), ' ', IntlChar::tolower('A'), ' ', IntlChar::toupper('a'), ' ', IntlChar::foldCase('A'), "\n";
echo IntlChar::digit('7'), ' ', IntlChar::digit('a') === false ? 'false' : 'other', ' ', IntlChar::forDigit(10, 16), ' ', IntlChar::forDigit(9, 10), "\n";
---
isUUppercase("A") = true
isUUppercase("a") = false
isUUppercase("\u00c4") = true
isUUppercase("1") = false
isUUppercase("") = null
isULowercase("a") = true
isUAlphabetic("x") = true
isUWhiteSpace(" ") = true
isalpha("x") = true
isalpha("1") = false
isalnum("1") = true
isdigit("7") = true
isxdigit("f") = true
isspace("\t") = true
isblank(" ") = true
iscntrl("\n") = true
isgraph("!") = true
isprint(" ") = true
ispunct("!") = true
istitle("\u01c5") = true
isdefined("A") = true
65 A a A a
7 false 97 57
