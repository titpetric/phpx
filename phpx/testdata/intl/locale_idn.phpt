name: locale_idn
description: >
  Locale, the IDN functions, Normalizer and php's intl error codes answer what php's intl answers, and extension_loaded('intl') is true. Expected output is php 8.4's intl.
---
<?php

var_dump(class_exists("NumberFormatter"), class_exists("Collator"), class_exists("IntlDateFormatter"), class_exists("Normalizer"), class_exists("Locale"));
var_dump(extension_loaded("intl"), extension_loaded("apcu"));
echo "default [", Locale::getDefault(), "]\n";
echo "canonical [", Locale::canonicalize("en_us"), "] [", Locale::canonicalize("de_DE.UTF-8"), "]\n";
echo "parts ", Locale::getPrimaryLanguage("zh_Hans_CN"), " ", Locale::getScript("zh_Hans_CN"), " ", Locale::getRegion("zh_Hans_CN"), "\n";
echo "display ", Locale::getDisplayName("en_US"), " | ", Locale::getDisplayLanguage("fr_FR"), " | ", Locale::getDisplayRegion("fr_FR"), "\n";
echo "accept [", Locale::acceptFromHttp("de-DE,de;q=0.9,en;q=0.8"), "]\n";
echo "idn [", idn_to_ascii("münchen.de"), "] [", idn_to_utf8("xn--mnchen-3ya.de"), "] [", idn_to_ascii("Bücher.DE"), "]\n";
echo "nfd [", bin2hex(Normalizer::normalize("caf\u{00e9}", Normalizer::NFD)), "] nfc [", bin2hex(Normalizer::normalize("cafe\u{0301}", Normalizer::NFC)), "]\n";
var_dump(Normalizer::isNormalized("café", Normalizer::NFC), Normalizer::isNormalized("cafe\u{0301}", Normalizer::NFC));
echo "err ", intl_is_failure(0) ? "y" : "n", intl_is_failure(1) ? "y" : "n", " ", intl_error_name(1), "\n";
echo "version [", INTL_ICU_VERSION, "]\n";
---
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(false)
default [en_US_POSIX]
canonical [en_US] [de_DE]
parts zh Hans CN
display English (United States) | French | France
accept [de_DE]
idn [xn--mnchen-3ya.de] [münchen.de] [xn--bcher-kva.de]
nfd [63616665cc81] nfc [636166c3a9]
bool(true)
bool(false)
err ny U_ILLEGAL_ARGUMENT_ERROR
version [76.1]
