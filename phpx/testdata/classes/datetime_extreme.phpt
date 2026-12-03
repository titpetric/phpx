name: DateTime keeps the day php's 64-bit timestamp edges name
description: >
  php keeps a date's calendar fields beside its timestamp, so a year outside
  the range Go's time.Time can read still formats the day the script wrote.
  The first representable midnight is -292277022657-01-28; PHP_INT_MIN seconds
  falls on the day before, at 08:29:52, and the day before that wraps when a
  string names it. A run of five digits is read as HHMM and a one-digit year,
  which is how 99999-06-15 reads as 2009-06-15, and the same reading with a
  time after it refuses the string.
---
<?php
$utc = new DateTimeZone('UTC');
$base = new DateTimeImmutable('2026-06-15 13:45:00', $utc);
echo $base->setDate(-292277022657, 1, 28)->format('Y-m-d H:i:s'), "\n";
echo $base->setDate(10000, 1, 1)->format('Y-m-d'), "\n";
$min = new DateTimeImmutable('@' . PHP_INT_MIN);
echo $min->format('Y-m-d H:i:s'), " ", $min->format('U'), "\n";
echo (new DateTimeImmutable('-292277022657-01-28 00:00:00', $utc))->getTimestamp(), "\n";
echo (new DateTimeImmutable('-292277022657-01-28 00:00:00', $utc))->modify('+1 day')->format('Y-m-d'), "\n";
try {
    new DateTimeImmutable('10000-01-01 00:00:00', $utc);
} catch (Exception $e) {
    echo get_class($e), "\n";
}
echo (new DateTimeImmutable('99999-06-15', $utc))->format('Y-m-d'), "\n";
---
-292277022657-01-28 13:45:00
10000-01-01
-292277022657-01-27 08:29:52 -9223372036854775808
-9223372036854720000
-292277022657-01-29
DateMalformedStringException
2009-06-15
