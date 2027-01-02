---
name: PHP 8.4's Dom\HTMLDocument has a Dom\XPath query object
description: >
  The Dom namespace carries XPath beside HTMLDocument, and Dom\XPath accepts
  the parsed HTML5 document. Expected output is php 8.4's.
---
<?php
var_dump(class_exists('Dom\XPath'));
$doc = Dom\HTMLDocument::createFromString('<!DOCTYPE html><html><body><p>one</p></body></html>', 0, 'UTF-8');
$x = new Dom\XPath($doc);
var_dump(is_object($x));
---
bool(true)
bool(true)
