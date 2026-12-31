name: DOMElement removeAttribute drops an attribute and keeps the output clean
description: >
  InvoiceShelf's PDF sanitizer removes style, src, href and on* attributes
  from the allowed elements it keeps; DOMElement::removeAttribute() was
  missing, so the sanitizer errored on any allowed tag carrying a stripped
  attribute. Expected output is php 8.4's.
---
<?php
$doc = new DOMDocument;
@$doc->loadHTML('<p style="color:red" id="a">hi <b onclick="x">bold</b></p>');
$p = $doc->getElementsByTagName('p')->item(0);
$p->removeAttribute('style');
$p->removeAttribute('missing');
$b = $doc->getElementsByTagName('b')->item(0);
$b->removeAttribute('onclick');
echo $doc->saveHTML($p), "\n";
---
<p id="a">hi <b>bold</b></p>
