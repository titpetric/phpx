name: an element serialises its attributes in document order
description: >
  php keeps the order an attribute was set or the source spelled it in, and
  writes that order back in saveXML and saveHTML; setting an existing
  attribute again keeps its place. The fork sorted the names, so a signature
  or a rendered tag came out in a different order from php's. Expected output
  is what php 8.4 printed.
runner:
  flatstack: false
---
<?php
$doc = new DOMDocument;
$e = $doc->createElement('input');
$e->setAttribute('type', 'text');
$e->setAttribute('name', 'q');
$e->setAttribute('value', 'x');
$doc->appendChild($e);
echo $doc->saveXML($e), "\n";

$e->setAttribute('value', 'y');
echo $doc->saveXML($e), "\n";

$h = new DOMDocument;
$h->loadHTML('<div id="a" class="b" title="c">t</div>', LIBXML_HTML_NODEFDTD);
echo $h->saveHTML($h->getElementsByTagName('div')->item(0)), "\n";
foreach ($h->getElementsByTagName('div')->item(0)->attributes as $attr) {
	echo $attr->name, "\n";
}
---
<input type="text" name="q" value="x"/>
<input type="text" name="q" value="y"/>
<div id="a" class="b" title="c">t</div>
id
class
title
