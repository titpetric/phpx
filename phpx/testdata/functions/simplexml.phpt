name: SimpleXML reads a document the way php's extension does
description: >
  The reader PhpSpreadsheet loads an XLSX with parses each part with
  simplexml_load_string and walks it with child and attribute access,
  children(), attributes(), xpath() and the string cast. The class is a script
  class, so instanceof, a typed parameter, count() and foreach answer as php's
  do; the text, attribute and numeric casts follow php's. The expected section
  is what php 8.4 printed. The bytecode engine marks the property reads of an
  isset() argument, so its column asks __isset before __get as the
  interpreter's quiet mode does.
---
<?php
$xml = simplexml_load_string('<?xml version="1.0"?><root a="1"><item id="2">two</item><item id="3">three</item><empty/></root>');
var_dump($xml instanceof SimpleXMLElement);
echo (string) $xml->item, "\n";
echo $xml->item[1]['id'], "\n";
echo count($xml->item), " ", count($xml->attributes()), "\n";
foreach ($xml->item as $i) {
    echo $i['id'], "=", (string) $i, "\n";
}
var_dump(isset($xml->item), isset($xml->missing), isset($xml->empty));
var_dump(empty($xml->missing), empty($xml->item));
echo $xml->attributes()['a'], "\n";
echo $xml->item[0]->attributes()['id'], "\n";
$ns = simplexml_load_string('<r xmlns="urn:test"><x k="1"/><x k="2"/></r>');
$ns->registerXPathNamespace('t', 'urn:test');
$found = $ns->xpath('t:x[@k=2]');
echo count($found), " ", (string) $found[0]['k'], "\n";
echo count($ns->children('urn:test')), " ", $ns->getName(), "\n";
echo $xml->item->getName(), " ", $xml->item->attributes()->getName(), "\n";
function takes(SimpleXMLElement $e): string
{
    return (string) $e;
}
echo takes($xml->item[0]), "\n";
$v = simplexml_load_string('<r><v>7</v><v>8</v></r>');
echo (int) $v->v, " ", (int) $v->v[1], " ", (float) $v->v, "\n";
$c = simplexml_load_string('<r><a><x/><y/></a><b/><b><z/></b></r>');
echo count($c), " ", count($c->a), " ", count($c->a->children()), " ", count($c->b), " ", count($c->a->x), " ", count($c->missing), "\n";
---
bool(true)
two
3
2 1
2=two
3=three
bool(true)
bool(false)
bool(true)
bool(true)
bool(false)
1
2
1 2
2 r
item id
two
7 8 7
3 1 2 2 1 0
