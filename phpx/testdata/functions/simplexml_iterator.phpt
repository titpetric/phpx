name: SimpleXML iterates, counts and writes elements the way php does
description: >
  SimpleXMLElement implements Iterator, Countable, ArrayAccess and
       Stringable: an element counts and iterates its children, a named set
       counts and iterates its matched nodes, and an attribute set its
       attributes. SimpleXMLIterator keeps the subclass through current(),
       getChildren() and children(), keys elements by name, and hasChildren()
       reads the current element. asXML() adds php's XML declaration and
       trailing newline on the document element, and saveXML() answers the
       element. Expected output is php 8.4's.
---
<?php
$xml = simplexml_load_string('<?xml version="1.0"?><root a="1"><item id="2">two</item><item id="3"><sub>s</sub></item><e/></root>');
echo "root count=", count($xml), "\n";
foreach ($xml as $k => $v) { echo "root ", $k, "=", (string)$v, " name=", $v->getName(), "\n"; }
echo "child count=", count($xml->item), "\n";
foreach ($xml->item as $k => $v) { echo "prop ", $k, "=", (string)$v, " name=", $v->getName(), "\n"; }
echo "off count=", count($xml->item[1]), " children=", count($xml->item[1]->children()), "\n";
foreach ($xml->item[1] as $k => $v) { echo "off ", $k, "=", (string)$v, "\n"; }
foreach ($xml->children() as $k => $v) { echo "children ", $k, "=", (string)$v, "\n"; }
foreach ($xml->attributes() as $k => $v) { echo "attr ", $k, "=", (string)$v, "\n"; }
echo "asXML root: ", $xml->asXML(), "\n";
echo "asXML item: ", $xml->item[0]->asXML(), "\n";
echo "asXML attr: ", $xml->attributes()->asXML(), "\n";
echo "saveXML: ", $xml->item[1]->saveXML(), "\n";
$it = new SimpleXMLIterator('<r x="5"><b id="1">one</b><c>two<d id="7">deep</d><e>E</e></c><b id="2">three</b></r>');
var_dump($it instanceof SimpleXMLElement, $it instanceof SimpleXMLIterator);
$it->rewind();
while ($it->valid()) {
    echo "it key=", $it->key(), " cur=", (string)$it->current(), " name=", $it->current()->getName(), " cls=", get_class($it->current()), " has=", var_export($it->hasChildren(), true), "\n";
    if ($it->hasChildren()) {
        $ch = $it->getChildren();
        echo "  kids name=", $ch->getName(), " count=", count($ch), " cls=", get_class($ch), "\n";
        foreach ($ch as $kk => $vv) { echo "   ", $kk, "=", (string)$vv, "\n"; }
    }
    $it->next();
}
var_dump($it->valid());

---
root count=3
root item=two name=item
root item= name=item
root e= name=e
child count=2
prop item=two name=item
prop item= name=item
off count=1 children=1
off sub=s
children item=two
children item=
children e=
attr a=1
asXML root: <?xml version="1.0"?>
<root a="1"><item id="2">two</item><item id="3"><sub>s</sub></item><e/></root>

asXML item: <item id="2">two</item>
asXML attr:  a="1"
saveXML: <item id="3"><sub>s</sub></item>
bool(true)
bool(true)
it key=b cur=one name=b cls=SimpleXMLIterator has=false
it key=c cur=two name=c cls=SimpleXMLIterator has=true
  kids name=c count=2 cls=SimpleXMLIterator
   d=deep
   e=E
it key=b cur=three name=b cls=SimpleXMLIterator has=false
bool(false)
