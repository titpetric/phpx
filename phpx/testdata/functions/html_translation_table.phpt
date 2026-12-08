name: get_html_translation_table() lists the escape table
description: >
  get_html_translation_table() answers the characters htmlspecialchars()
  escapes, and HTML_ENTITIES adds every named entity the encoder knows.
  Expected output is php 8.4's.
---
<?php
var_dump(get_html_translation_table(HTML_SPECIALCHARS));
var_dump(get_html_translation_table(HTML_SPECIALCHARS, ENT_NOQUOTES));
$t = get_html_translation_table(HTML_ENTITIES);
var_dump($t["\u{20ac}"], $t["\u{00e1}"]);
---
array(5) {
  ["""]=>
  string(6) "&quot;"
  ["&"]=>
  string(5) "&amp;"
  ["'"]=>
  string(6) "&#039;"
  ["<"]=>
  string(4) "&lt;"
  [">"]=>
  string(4) "&gt;"
}
array(3) {
  ["&"]=>
  string(5) "&amp;"
  ["<"]=>
  string(4) "&lt;"
  [">"]=>
  string(4) "&gt;"
}
string(6) "&euro;"
string(8) "&aacute;"
