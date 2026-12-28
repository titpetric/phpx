name: a hand-built DOM exposes a live childNodes list and php's node hierarchy
description: >
  A DOMDocument a caller builds with createElement, createTextNode and
  appendChild answers a DOMNodeList from childNodes, updates nodeValue and
  textContent after the append, and classes the nodes so `instanceof
  DOMCharacterData` and `instanceof DOMNode` hold. dompdf's HTML5 serialiser
  reads a style element through those checks.
---
<?php
$doc = new DOMDocument('1.0', 'UTF-8');
$style = $doc->createElement('style');
$text = $doc->createTextNode('body { color: #0055aa; }');
$style->appendChild($text);
$doc->appendChild($style);
var_dump(get_class($style->childNodes));
var_dump($style->childNodes->length, count($style->childNodes));
var_dump($style->childNodes->item(0) === $text);
var_dump($style->nodeValue, $style->textContent);
var_dump($text instanceof DOMCharacterData, $text instanceof DOMNode, $style instanceof DOMNode);
echo $doc->saveHTML($style), "\n";
foreach ($style->childNodes as $child) {
    echo get_class($child), ":", $child->data, "\n";
}
$p = $doc->createElement('p', 'hello');
var_dump($p->nodeValue, $p->childNodes->length);
---
string(11) "DOMNodeList"
int(1)
int(1)
bool(true)
string(24) "body { color: #0055aa; }"
string(24) "body { color: #0055aa; }"
bool(true)
bool(true)
bool(true)
<style>body { color: #0055aa; }</style>
DOMText:body { color: #0055aa; }
string(5) "hello"
int(1)
