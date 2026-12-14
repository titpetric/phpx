name: dirname keeps the path as spelled, a URL's double slash included
description: >
  php's dirname walks up the string it is given without normalising it, so the
  double slash after a URL's scheme survives and a prefix of nothing but
  slashes answers the root. PhpSpreadsheet builds a namespace from
  dirname() of a relationship type, so a cleaned path names no namespace and
  every sheet is skipped. The expected section is what php 8.4 printed.
---
<?php
foreach ([
    'http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument',
    'http://a/b/c',
    '//a/b',
    '///a',
    '/a//b',
    'a/b/',
    '/a',
    '/',
    '//',
    'a',
    '',
    'http://x',
] as $path) {
    echo json_encode($path), ' => ', json_encode(dirname($path)), "\n";
}
echo dirname('/a/b/c', 2), "\n";
---
"http:\/\/schemas.openxmlformats.org\/officeDocument\/2006\/relationships\/officeDocument" => "http:\/\/schemas.openxmlformats.org\/officeDocument\/2006\/relationships"
"http:\/\/a\/b\/c" => "http:\/\/a\/b"
"\/\/a\/b" => "\/\/a"
"\/\/\/a" => "\/"
"\/a\/\/b" => "\/a"
"a\/b\/" => "a"
"\/a" => "\/"
"\/" => "\/"
"\/\/" => "\/"
"a" => "."
"" => ""
"http:\/\/x" => "http:"
/a
