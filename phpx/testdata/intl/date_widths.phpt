name: date_widths
description: >
  IntlDateFormatter answers php's date and time widths, the join between them, and a custom ICU pattern. Expected output is php 8.4's intl.
---
<?php

$ts = 1702906789;
foreach (["en_US", "de_DE", "fr_FR"] as $locale) {
    foreach ([[0, -1], [1, -1], [2, -1], [3, -1], [-1, 2], [-1, 3], [2, 2], [3, 3], [1, 1]] as $pair) {
        $d = new IntlDateFormatter($locale, $pair[0], $pair[1], "UTC");
        echo $locale, " ", $pair[0], ",", $pair[1], " => [", $d->format($ts), "]\n";
    }
}
$d = new IntlDateFormatter("en_US", IntlDateFormatter::MEDIUM, IntlDateFormatter::MEDIUM, "UTC", null, "yyyy-MM-dd HH:mm:ss z");
echo "pattern [", $d->format($ts), "]\n";
$d = new IntlDateFormatter("en_US", IntlDateFormatter::MEDIUM, IntlDateFormatter::NONE, "UTC");
echo "getPattern [", $d->getPattern(), "] parse [", var_export($d->parse("Dec 18, 2023"), true), "]\n";
$d = new IntlDateFormatter("de_DE", IntlDateFormatter::MEDIUM, IntlDateFormatter::MEDIUM, "Europe/Berlin");
echo "zone [", $d->format($ts), "]\n";
---
en_US 0,-1 => [Monday, December 18, 2023]
en_US 1,-1 => [December 18, 2023]
en_US 2,-1 => [Dec 18, 2023]
en_US 3,-1 => [12/18/23]
en_US -1,2 => [1:39:49 PM]
en_US -1,3 => [1:39 PM]
en_US 2,2 => [Dec 18, 2023, 1:39:49 PM]
en_US 3,3 => [12/18/23, 1:39 PM]
en_US 1,1 => [December 18, 2023 at 1:39:49 PM UTC]
de_DE 0,-1 => [Montag, 18. Dezember 2023]
de_DE 1,-1 => [18. Dezember 2023]
de_DE 2,-1 => [18.12.2023]
de_DE 3,-1 => [18.12.23]
de_DE -1,2 => [13:39:49]
de_DE -1,3 => [13:39]
de_DE 2,2 => [18.12.2023, 13:39:49]
de_DE 3,3 => [18.12.23, 13:39]
de_DE 1,1 => [18. Dezember 2023 um 13:39:49 UTC]
fr_FR 0,-1 => [lundi 18 décembre 2023]
fr_FR 1,-1 => [18 décembre 2023]
fr_FR 2,-1 => [18 déc. 2023]
fr_FR 3,-1 => [18/12/2023]
fr_FR -1,2 => [13:39:49]
fr_FR -1,3 => [13:39]
fr_FR 2,2 => [18 déc. 2023, 13:39:49]
fr_FR 3,3 => [18/12/2023 13:39]
fr_FR 1,1 => [18 décembre 2023 à 13:39:49 UTC]
pattern [2023-12-18 13:39:49 UTC]
getPattern [MMM d, y] parse [1702857600]
zone [18.12.2023, 14:39:49]
