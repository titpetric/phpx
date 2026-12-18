name: number_currency
description: >
  NumberFormatter answers the same currency string php's ICU does for the locales the consumer apps carry: the symbol's side and spacing, the grouping, and the code's fraction digits. Expected output is php 8.4's intl.
---
<?php

foreach (["en_US", "de_DE", "fr_FR", "fr_CH", "en_IN", "xh_ZA", "en_GB"] as $locale) {
    $f = new NumberFormatter($locale, NumberFormatter::CURRENCY);
    echo $locale, " usd [", $f->formatCurrency(1234.5, "USD"), "] eur [", $f->formatCurrency(1234.5, "EUR"), "]\n";
    $d = new NumberFormatter($locale, NumberFormatter::DECIMAL);
    echo $locale, " dec [", $d->format(1234567.891), "] neg [", $f->formatCurrency(-1234.5, "USD"), "]\n";
}
$f = new NumberFormatter("en_US", NumberFormatter::CURRENCY);
echo "parse [", var_export($f->parse("$1,234.50"), true), "]\n";
echo "jpy [", $f->formatCurrency(1234.5, "JPY"), "]\n";
---
en_US usd [$1,234.50] eur [€1,234.50]
en_US dec [1,234,567.891] neg [-$1,234.50]
de_DE usd [1.234,50 $] eur [1.234,50 €]
de_DE dec [1.234.567,891] neg [-1.234,50 $]
fr_FR usd [1 234,50 $US] eur [1 234,50 €]
fr_FR dec [1 234 567,891] neg [-1 234,50 $US]
fr_CH usd [1 234.50 $US] eur [1 234.50 €]
fr_CH dec [1 234 567,891] neg [-1 234.50 $US]
en_IN usd [$1,234.50] eur [€1,234.50]
en_IN dec [12,34,567.891] neg [-$1,234.50]
xh_ZA usd [$1 234.50] eur [€1 234.50]
xh_ZA dec [1 234 567.891] neg [-$1 234.50]
en_GB usd [US$1,234.50] eur [€1,234.50]
en_GB dec [1,234,567.891] neg [-US$1,234.50]
parse [1234.5]
jpy [¥1,234]
