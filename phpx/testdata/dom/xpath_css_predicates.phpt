name: XPath answers CSS selector axes and predicates
description: >
  Symfony CssSelector turns a stylesheet rule into descendant-or-self axes,
  class predicates through contains(concat(' ', normalize-space(@class), ' ')),
  not(name() = 'style') and position() = last(); Laravel's Markdown mailer and
  CssToInlineStyles issue them. Expected output is php 8.4's.
---
<?php
$html = '<html><body><a class="button button-primary" href="#">Go</a><p class="panel-item">one</p><p class="panel-item">two</p><style>x</style></body></html>';
$doc = new DOMDocument();
@$doc->loadHTML($html);
$xp = new DOMXPath($doc);
echo $xp->query("descendant-or-self::body")->length, "\n";
echo $xp->query("descendant-or-self::*[@class and contains(concat(' ', normalize-space(@class), ' '), ' button-primary ')]")->length, "\n";
echo $xp->query("descendant-or-self::*[not(name() = 'html') and not(name() = 'style')]")->length, "\n";
echo $xp->query("descendant-or-self::body/descendant-or-self::*/a")->length, "\n";
echo $xp->query("descendant-or-self::*[@class and contains(concat(' ', normalize-space(@class), ' '), ' panel-item ')]/descendant-or-self::*/p[position() = last()]")->length, "\n";
---
1
1
4
1
0
