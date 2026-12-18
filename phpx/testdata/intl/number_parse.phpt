name: a lenient parse reads the prefix php reads
description: >
  NumberFormatter::parse() reads digits, one decimal marker and a group
  separator before the decimal. php's en_US answers 1.234 for "1.234,56"
  because the comma follows the decimal, and de_DE answers 1234.56 for the
  same text because the period is the group separator. Expected output is
  php 8.4.28's.
---
<?php

foreach (["en_US", "de_DE", "de_AT", "fr_FR", "fr_CH", "xh_ZA"] as $locale) {
    $f = new NumberFormatter($locale, NumberFormatter::DECIMAL);
    echo $locale, " [", var_export($f->parse("1.234,56"), true), "] [", var_export($f->parse("1,234.56"), true), "]\n";
}
---
en_US [1.234] [1234.56]
de_DE [1234.56] [1.234]
de_AT [1234.56] [1.234]
fr_FR [1234.56] [1.234]
fr_CH [1234.56] [1.234]
xh_ZA [1.234] [1234.56]
