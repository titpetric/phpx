---
name: IntlDateFormatter formats and parses the Persian and Hijri calendars
description: >
  EpeSiCRM's CalendarDateConverter builds IntlDateFormatter with the
  @calendar= keyword for persian, islamic-umalqura and islamic-civil, sets
  leniency off, formats a timestamp and parses a calendar date writing the
  consumed length to its by-reference offset. The conversions follow ICU's
  tables, including the Umm al-Qura month lengths and the Jalali leap years.
  The bytecode engine declines the fixture: it passes the by-reference parse
  offset by value. Expected output is php 8.4's.
runner:
  flatstack: false
---
<?php
$fmt = new IntlDateFormatter('en_US@calendar=persian', IntlDateFormatter::NONE, IntlDateFormatter::NONE, 'UTC', IntlDateFormatter::TRADITIONAL, 'yyyy-MM-dd');
$fmt->setLenient(false);
echo $fmt->format((new DateTimeImmutable('2024-03-20', new DateTimeZone('UTC')))->getTimestamp()), "\n";
$pos = 0;
$ts = $fmt->parse('1403-01-01', $pos);
echo gmdate('Y-m-d', $ts), " pos=", $pos, "\n";
var_dump($fmt->parse('1400-12-30', $pos));
$um = new IntlDateFormatter('en_US@calendar=islamic-umalqura', IntlDateFormatter::NONE, IntlDateFormatter::NONE, 'UTC', IntlDateFormatter::TRADITIONAL, 'yyyy-MM-dd');
echo $um->format((new DateTimeImmutable('2024-03-11', new DateTimeZone('UTC')))->getTimestamp()), "\n";
$civil = new IntlDateFormatter('en_US@calendar=islamic-civil', IntlDateFormatter::NONE, IntlDateFormatter::NONE, 'UTC', IntlDateFormatter::TRADITIONAL, 'yyyy-MM-dd');
echo $civil->format((new DateTimeImmutable('1000-01-01', new DateTimeZone('UTC')))->getTimestamp()), "\n";
echo $civil->format((new DateTimeImmutable('9999-12-31', new DateTimeZone('UTC')))->getTimestamp()), "\n";
$pos = 0;
echo gmdate('Y-m-d', $civil->parse('9666-04-02', $pos)), " pos=", $pos, "\n";
var_dump($fmt->isLenient());

---
1403-01-01
2024-03-20 pos=10
bool(false)
1445-09-01
0390-01-15
9666-04-02
9999-12-31 pos=10
bool(false)
