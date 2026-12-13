name: DOMImplementation builds the document the HTML5 parser parses into
description: >
  masterminds/html5, behind dompdf, builds its document through
  `new DOMImplementation`, a doctype from `createDocumentType()` and a
  document from `createDocument()`, then sets the document's encoding and
  appends the tree it parses. The serializer walks `childNodes`, reads
  `attributes` and writes each node's `data`. A fragment, a CDATA section and
  a processing instruction answer what saveXML prints for them. The expected
  section is what php 8.4 printed.
---
<?php
$impl = new DOMImplementation();
$dt = $impl->createDocumentType('html');
$doc = $impl->createDocument(null, '', $dt);
$doc->encoding = 'UTF-8';
echo $doc->encoding, "\n";
echo $doc->documentElement === null ? "no root\n" : "root\n";

$html = $doc->createElement('html');
$body = $doc->createElement('body');
$p = $doc->createElement('p');
$p->setAttribute('class', 'x');
$p->appendChild($doc->createTextNode('hello & bye'));
$body->appendChild($p);
$html->appendChild($body);
$doc->appendChild($html);

echo $doc->saveHTML();
echo "children: ", count($doc->childNodes), "\n";
echo "root: ", $doc->documentElement->tagName, "\n";
$map = $p->attributes;
echo "attrs: ", $map->length, " ", $map->item(0)->nodeName, "=", $map->item(0)->value, "\n";
echo "has: ", $p->hasAttributes() ? "yes" : "no", "\n";
$frag = $doc->createDocumentFragment();
echo "frag: ", $frag->nodeName, " ", $frag->nodeType, "\n";
$cdata = $doc->createCDATASection('a<b');
echo $doc->saveXML($cdata), "\n";
$pi = $doc->createProcessingInstruction('xml', 'version="1.0"');
echo $doc->saveXML($pi), "\n";
?>
---
UTF-8
no root
<!DOCTYPE html>
<html><body><p class="x">hello &amp; bye</p></body></html>
children: 2
root: html
attrs: 1 class=x
has: yes
frag: #document-fragment 11
<![CDATA[a<b]]>
<?xml version="1.0"?>
