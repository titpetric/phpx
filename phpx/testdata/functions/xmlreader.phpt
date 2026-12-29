name: XMLReader walks a document and expands an element, including a zip entry
description: >
  OpenSpout reads every xlsx workbook part through a subclass of XMLReader:
  it opens a `zip://archive#entry` URI, walks start and end element tags,
  seeks the next sibling by name, reads attributes and expands each cell as a
  DOMElement. The binding answers php's node types, names, values and the
  self-closing element it reports with no end tag. Expected output is php
  8.4's.

---
<?php
$file = "xmlreader-fixture.xml";
file_put_contents($file, '<?xml version="1.0"?><root xmlns:x="urn:x" a="1"><x:item id="i1">alpha</x:item><item id="i2"><v>42</v></item><empty/></root>');
class ProbeReader extends XMLReader {
    public function read(): bool { return parent::read(); }
}
$r = new ProbeReader();
var_dump($r->open($file));
var_dump(ProbeReader::ELEMENT, ProbeReader::END_ELEMENT, ProbeReader::NONE);
while ($r->read()) {
    if ($r->nodeType === XMLReader::ELEMENT) {
        echo "start ", $r->name, " local=", $r->localName, " attrs=", $r->attributeCount, " a=", var_export($r->getAttribute("a"), true), "\n";
        if ($r->localName === "item") {
            $node = $r->expand();
            var_dump($node instanceof DOMElement, $node->getAttribute("id"), trim($node->nodeValue));
        }
        if ($r->localName === "empty") {
            var_dump($r->isEmptyElement);
        }
    } elseif ($r->nodeType === XMLReader::END_ELEMENT) {
        echo "end ", $r->name, "\n";
    } elseif ($r->nodeType === XMLReader::TEXT) {
        echo "text ", trim($r->value), "\n";
    }
}
$r->close();
$r->open($file);
var_dump($r->next("item"));
echo $r->getAttribute("id"), "\n";
var_dump($r->next("item"));
echo $r->getAttribute("id"), "\n";
var_dump($r->next("item"));
var_dump($r->nodeType);
$r->close();
$r->open($file);
$r->next("root");
var_dump($r->read());
ob_start();
echo $r->readString();
$s = ob_get_clean();
var_dump(trim($s));
$r->close();
$zipPath = "xmlreader-fixture.zip";
@unlink($zipPath);
$zip = new ZipArchive();
var_dump($zip->open($zipPath, ZipArchive::CREATE | ZipArchive::OVERWRITE));
var_dump($zip->addFromString("part.xml", "<part><v>zip text</v></part>"));
var_dump($zip->close());
$r4 = new XMLReader();
var_dump($r4->open("zip://" . realpath($zipPath) . "#part.xml"));
var_dump($r4->read());
var_dump($r4->name, $r4->localName);
var_dump($r4->read());
var_dump($r4->getAttribute("missing"));
var_dump($r4->readString());
var_dump($r4->close());
unlink($file);
unlink($zipPath);

---
bool(true)
int(1)
int(15)
int(0)
start root local=root attrs=2 a='1'
start x:item local=item attrs=1 a=NULL
bool(true)
string(2) "i1"
string(5) "alpha"
text alpha
end x:item
start item local=item attrs=1 a=NULL
bool(true)
string(2) "i2"
string(2) "42"
start v local=v attrs=0 a=NULL
text 42
end v
end item
start empty local=empty attrs=0 a=NULL
bool(true)
end root
bool(false)

bool(false)

bool(false)
int(0)
bool(true)
string(5) "alpha"
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
string(4) "part"
string(4) "part"
bool(true)
NULL
string(8) "zip text"
bool(true)
