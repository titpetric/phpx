name: Dom HTMLDocument parses markup and exposes attributes through the iterator
description: >
  Symfony's HtmlSanitizer NativeParser builds a PHP 8.4 Dom\HTMLDocument from
  a string and walks the body's attributes through the node's getIterator().
  The binding answers that entry point with the DOM tree, whose element
  attributes iterate and whose childNodes answer the text and element nodes.
  Expected output is php 8.4's.

---
<?php
$doc = \Dom\HTMLDocument::createFromString('<!DOCTYPE html><body><p class="lead" data-x="1">Hello <b>world</b></p></body>', 0, 'UTF-8');
$body = $doc->getElementsByTagName('body')->item(0);
var_dump(strtolower($body->nodeName), $body->hasChildNodes());
$p = $doc->getElementsByTagName('p')->item(0);
$attrs = [];
foreach ($p->attributes->getIterator() as $attr) {
    $attrs[] = $attr->name . '=' . $attr->value;
}
sort($attrs);
echo implode(',', $attrs), "\n";
echo trim($p->textContent), "\n";
$children = [];
foreach ($p->childNodes as $child) {
    $children[] = strtolower($child->nodeName);
}
echo implode(',', $children), "\n";

---
string(4) "body"
bool(true)
class=lead,data-x=1
Hello world
#text,b
