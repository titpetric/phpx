name: a document answers hasChildNodes and documentURI
description: >
  hasChildNodes() answers false for an empty document and true once it holds a
  tree, and an element answers whether it holds a child. documentURI reads NULL
  until a caller names the file, as php's property does. Expected output is php
  8.4's.
---
<?php
$d = new DOMDocument();
var_dump($d->hasChildNodes());
var_dump($d->documentURI);
$d->loadHTML('<p>x</p>');
var_dump($d->hasChildNodes());
$p = $d->getElementsByTagName('p')->item(0);
var_dump($p->hasChildNodes());
$d->documentURI = 'x.xml';
var_dump($d->documentURI);
---
bool(false)
NULL
bool(true)
bool(true)
string(5) "x.xml"
