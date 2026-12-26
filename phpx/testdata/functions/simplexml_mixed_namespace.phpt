name: SimpleXML asXML keeps mixed content order and namespace declarations
description: >
  SimpleXMLElement::asXML() and saveXML() write an element's direct text,
  comments and children in the order the document spelled them, escape text
  and attribute values as libxml does, and re-emit its namespace declarations
  and prefixes on the element that declared them. xpath() resolves a prefix
  the document declared, while an unprefixed step matches only no-namespace
  elements. Expected output is php 8.4's.
---
<?php
$xml = simplexml_load_string('<root>lead<item id="1">one</item>mid<item id="2">two</item>tail</root>');
echo "text=", (string) $xml, "\n";
echo "asxml=", $xml->asXML(), "\n";
echo "child=", $xml->item[0]->asXML(), "\n";
echo "save=", $xml->item[1]->saveXML(), "\n";
$esc = simplexml_load_string('<r a="&quot;&amp;&lt;&gt;">&amp; &lt; &gt; "q" \'p\'</r>');
echo "esc=", $esc->asXML(), "\n";
$ns = simplexml_load_string('<r xmlns="urn:test" xmlns:p="urn:p"><x p:k="1">v</x><p:y>w</p:y><mid xmlns:q="urn:q"><q:z/></mid></r>');
echo "ns=", $ns->asXML(), "\n";
echo "nsx=", $ns->x->asXML(), "\n";
echo "nsp=", $ns->children("urn:p")->y->asXML(), "\n";
echo "nsattr=", $ns->x->attributes("urn:p")->asXML(), "\n";
echo "nsa=", $ns->x->attributes("urn:p")['k'], "\n";
echo "nsdeclx=", count($ns->xpath('//p:y')), "\n";
echo "default=", count($ns->xpath('//x')), "\n";
$cm = simplexml_load_string('<r><a>t1<!--c-->t2</a></r>');
echo "comment=", $cm->asXML(), "\n";
---
text=leadmidtail
asxml=<?xml version="1.0"?>
<root>lead<item id="1">one</item>mid<item id="2">two</item>tail</root>

child=<item id="1">one</item>
save=<item id="2">two</item>
esc=<?xml version="1.0"?>
<r a="&quot;&amp;&lt;&gt;">&amp; &lt; &gt; "q" 'p'</r>

ns=<?xml version="1.0"?>
<r xmlns="urn:test" xmlns:p="urn:p"><x p:k="1">v</x><p:y>w</p:y><mid xmlns:q="urn:q"><q:z/></mid></r>

nsx=<x p:k="1">v</x>
nsp=<p:y>w</p:y>
nsattr= p:k="1"
nsa=1
nsdeclx=1
default=0
comment=<?xml version="1.0"?>
<r><a>t1<!--c-->t2</a></r>

