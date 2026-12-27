name: SimpleXML keeps CDATA sections through parse, DOM import and asXML
description: >
  A parsed CDATA section keeps its bytes and serialises as CDATA rather than
  escaped text, adjacent sections merge only when the combined text can sit
  inside one section, XML line endings normalise, and simplexml_import_dom
  carries a DOM CDATA node across. Expected output is php 8.4's.
---
<?php
$one = simplexml_load_string('<r><![CDATA[a<b&c]]></r>');
echo "one=", (string) $one, " xml=", $one->asXML(), "\n";
$mixed = simplexml_load_string('<r>pre<![CDATA[a<b&c]]>post<!--c--><x><![CDATA[<y>]]></x></r>');
echo "mixed=", (string) $mixed, " xml=", $mixed->asXML(), "\n";
echo "child=", $mixed->x->asXML(), "\n";
$adj = simplexml_load_string('<r><![CDATA[a]]><![CDATA[b]]></r>');
echo "adj=", (string) $adj, " xml=", $adj->asXML(), "\n";
$split = simplexml_load_string('<r><![CDATA[a]]]]><![CDATA[>]]></r>');
echo "split=", (string) $split, " xml=", $split->asXML(), "\n";
$empty = simplexml_load_string('<r><![CDATA[]]></r>');
echo "empty=", json_encode((string) $empty), " xml=", $empty->asXML(), "\n";
$lines = simplexml_load_string("<r><![CDATA[a\r\nb\rc]]></r>");
echo "lines=", bin2hex((string) $lines), " xml=", $lines->asXML(), "\n";
$commented = simplexml_load_string('<r><!-- <![CDATA[no]]> --><x><![CDATA[yes]]></x></r>');
echo "commented=", $commented->x->asXML(), "\n";
$d = new DOMDocument();
$d->loadXML('<r>pre<![CDATA[a<b&c]]><![CDATA[d]]>post</r>');
$c = $d->documentElement->firstChild;
echo "dom=", get_class($c), " ", $c->nodeType, " ", json_encode($c->nodeValue), "\n";
$cdata = $c->nextSibling;
echo "domcdata=", get_class($cdata), " ", $cdata->nodeType, " ", json_encode($cdata->nodeValue), "\n";
echo "text=", json_encode($d->documentElement->textContent), "\n";
$import = simplexml_import_dom($d);
echo "import=", $import->asXML(), "\n";
---
one=a<b&c xml=<?xml version="1.0"?>
<r><![CDATA[a<b&c]]></r>

mixed=prea<b&cpost xml=<?xml version="1.0"?>
<r>pre<![CDATA[a<b&c]]>post<!--c--><x><![CDATA[<y>]]></x></r>

child=<x><![CDATA[<y>]]></x>
adj=ab xml=<?xml version="1.0"?>
<r><![CDATA[ab]]></r>

split=a]]> xml=<?xml version="1.0"?>
<r><![CDATA[a]]]]><![CDATA[>]]></r>

empty="" xml=<?xml version="1.0"?>
<r><![CDATA[]]></r>

lines=610a620a63 xml=<?xml version="1.0"?>
<r><![CDATA[a
b
c]]></r>

commented=<x><![CDATA[yes]]></x>
dom=DOMText 3 "pre"
domcdata=DOMCdataSection 4 "a<b&cd"
text="prea<b&cdpost"
import=<?xml version="1.0"?>
<r>pre<![CDATA[a<b&cd]]>post</r>

