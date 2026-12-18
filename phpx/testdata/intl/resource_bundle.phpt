name: ResourceBundle reads php's locale list
description: >
  A consumer membership-tests a locale against ResourceBundle::getLocales(""),
  and reads a bundle's count and lookup failure. The list is php 8.4.28's, so
  the membership answers and the length agree. Expected output is php's.
---
<?php

$locales = ResourceBundle::getLocales('');
var_dump(in_array('en_US', $locales, true));
var_dump(in_array('de_DE', $locales, true));
var_dump(in_array('xx_YY', $locales, true));
var_dump(count($locales) > 800);
$b = ResourceBundle::create('en_US', null);
var_dump($b->count());
var_dump($b->get('Languages'));
var_dump($b->getErrorCode(), $b->getErrorMessage());
---
bool(true)
bool(true)
bool(false)
bool(true)
int(0)
NULL
int(2)
string(66) "Cannot load resource element 'Languages': U_MISSING_RESOURCE_ERROR"
