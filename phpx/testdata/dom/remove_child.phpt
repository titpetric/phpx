---
name: removeChild detaches the document element and answers php's null
description: >
  php's DOMDocument extends DOMNode, so a caller drops the document element
  before it serialises the doctype alone; tijsverkoyen/css-to-inline-styles
  does exactly that for every mail render, and Laravel's mail renderer calls
  it. The removed node answers itself, documentElement answers null, and
  saveHTML keeps the doctype line. The expected section is what php printed.
---
<?php
$doc = new DOMDocument;
$doc->loadHTML('<!DOCTYPE html><html><body><p>hi</p></body></html>');
$html = $doc->documentElement;
echo "element: ", $html->nodeName, "\n";
echo "serialised: ", json_encode($doc->saveHTML($html)), "\n";
echo "removed: ", $doc->removeChild($html)->nodeName, "\n";
echo "root: ", var_export($doc->documentElement, true), "\n";
echo "document: ", json_encode($doc->saveHTML()), "\n";
---
element: html
serialised: "<html><body><p>hi<\/p><\/body><\/html>"
removed: html
root: NULL
document: "<!DOCTYPE html>\n\n"
