name: DOMXPath attribute existence predicates select elements
description: >
  `//*[@id]`, `//a[@href]` and `not(@id)` select the elements php 8.4 selects,
  in document order. Expected output is php 8.4's.
runner:
  flatstack: false
---
<?php
$doc = new DOMDocument();
$doc->loadHTML('<html><body><div id="a"><a id="b" href="/x">link</a></div><span class="c"></span></body></html>');
$xp = new DOMXPath($doc);
echo "ids=" . $xp->query('//*[@id]')->length . "\n";
foreach ($xp->query('//*[@id]') as $el) {
    echo $el->tagName . ':' . $el->getAttribute('id') . "\n";
}
echo "href=" . $xp->query('//a[@href]')->length . "\n";
echo "not=" . $xp->query('//*[not(@id)]')->length . "\n";
---
ids=2
div:a
a:b
href=1
not=3
