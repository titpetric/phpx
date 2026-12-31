name: NumberFormatter text attributes set the currency code
description: >
  Laravel's Number::currency() sets NumberFormatter::CURRENCY_CODE through
  setTextAttribute() and then formats; the method was missing and the currency
  code did not reach format(). Expected output is php 8.4's.
---
<?php
$f = new NumberFormatter('en_US', NumberFormatter::CURRENCY);
var_dump($f->setTextAttribute(NumberFormatter::CURRENCY_CODE, 'EUR'));
echo $f->format(1234.5), "\n";
var_dump($f->getTextAttribute(NumberFormatter::CURRENCY_CODE));
var_dump($f->getTextAttribute(NumberFormatter::NEGATIVE_PREFIX));
---
bool(true)
€1,234.50
string(3) "EUR"
string(4) "-€"
