name: simplexml_import_dom imports a DOM document or element
description: >
  simplexml_import_dom() reads a DOMDocument's document element or a
       DOMElement into a SimpleXMLElement, so child, attribute, count, xpath and
       asXML answer as php's do. A text, comment or empty-document node answers
       null with php's warning, and a scalar, null or non-DOM object raises the
       TypeError php raises. Expected output is php 8.4's.
---
<?php
set_error_handler(function (int $errno, string $message): bool {
    echo "H($errno,$message)\n";
    return true;
});
$doc = new DOMDocument();
$doc->loadXML('<root a="1"><item id="2">two</item><item id="3"><sub>s</sub></item></root>');
$s = simplexml_import_dom($doc);
echo get_class($s), " ", $s->getName(), " count=", count($s), " item=", (string)$s->item[0], " id=", $s->item[0]["id"], "\n";
echo $s->asXML();
$e = simplexml_import_dom($doc->documentElement);
echo get_class($e), " ", $e->getName(), " first=", (string)$e->item[0], " " . $e->item[1]->getName(), "=", (string)$e->item[1]->sub, "\n";
echo "xpath=", count($e->xpath('//item[@id=3]')), " attr=", $e->attributes()->asXML(), "\n";
var_dump(simplexml_import_dom($doc->createTextNode("x")));
var_dump(simplexml_import_dom($doc->createComment("c")));
var_dump(simplexml_import_dom(new DOMDocument()));
try { simplexml_import_dom("nope"); } catch (TypeError $ex) { echo "TypeError: ", $ex->getMessage(), "\n"; }
try { simplexml_import_dom(null); } catch (TypeError $ex) { echo "TypeError: ", $ex->getMessage(), "\n"; }
try { simplexml_import_dom(new stdClass()); } catch (TypeError $ex) { echo "TypeError: ", $ex->getMessage(), "\n"; }
$built = new DOMDocument();
$root = $built->createElement("built");
$root->setAttribute("k", "v");
$built->appendChild($root);
$b = simplexml_import_dom($built);
echo get_class($b), " ", $b->getName(), " k=", $b["k"], "\n";

---
SimpleXMLElement root count=2 item=two id=2
<?xml version="1.0"?>
<root a="1"><item id="2">two</item><item id="3"><sub>s</sub></item></root>
SimpleXMLElement root first=two item=s
xpath=1 attr= a="1"
H(2,simplexml_import_dom(): Invalid Nodetype to import)
NULL
H(2,simplexml_import_dom(): Invalid Nodetype to import)
NULL
H(2,simplexml_import_dom(): Invalid Nodetype to import)
NULL
TypeError: simplexml_import_dom(): Argument #1 ($node) must be of type object, string given
TypeError: simplexml_import_dom(): Argument #1 ($node) must be of type object, null given
TypeError: simplexml_import_dom(): Argument #1 ($node) must be a valid XML node
SimpleXMLElement built k=v
