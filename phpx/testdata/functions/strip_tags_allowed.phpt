name: strip_tags keeps the allowed tags and drops the rest
description: >
  php's strip_tags($string, $allowed_tags) keeps the named tags with their
  attributes, matches them case-insensitively, and removes comments, other
  tags and malformed markup; the second argument takes a tag string or an
  array. The fork stripped every tag regardless of the allowed list, so
  InvoiceShelf's PdfHtmlSanitizer lost its line breaks. Expected output is
  php 8.4's.
---
<?php
$allowed = '<br><p><b>';
$cases = [
    'a <b class="x">B</b> c',
    'a <B>B</B>',
    'a <br/> b',
    'a <!-- c --> b',
    'a <img src="x"> b',
    'a <notclosed',
    'a <x> b',
];
foreach ($cases as $s) {
    echo json_encode(strip_tags($s, $allowed)), "\n";
}
var_dump(strip_tags('a <b>x</b> <i>y</i>', ['b']));
---
"a <b class=\"x\">B<\/b> c"
"a <B>B<\/B>"
"a <br\/> b"
"a  b"
"a  b"
"a "
"a  b"
string(12) "a <b>x</b> y"
