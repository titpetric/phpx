name: a date constructor reads a DateTimeZone subclass as its zone
description: >
  A script class extending DateTimeZone, as Carbon's CarbonTimeZone does,
  passed to new DateTimeImmutable(), new DateTime() or createFromFormat() sets
  the date's zone. The constructor reads the host DateTimeZone behind the
  script object; reading the script object alone left the zone UTC and shifted
  the wall clock, so Carbon's now('America/New_York') under a test-now kept UTC.
  Expected output is php 8.4's.
---
<?php

class MyZone extends DateTimeZone {
    public function __construct(string $name) {
        parent::__construct($name);
    }
}

$z = new MyZone('America/New_York');
$d = new DateTimeImmutable('2024-01-30 19:00:00', $z);
echo $d->format('Y-m-d H:i:s T'), " ", $d->getTimezone()->getName(), " ", $d->getTimestamp(), "\n";

$m = new DateTime('2024-01-30 19:00:00', $z);
echo $m->format('Y-m-d H:i:s T'), " ", $m->getTimezone()->getName(), " ", $m->getTimestamp(), "\n";

$f = DateTimeImmutable::createFromFormat('Y-m-d H:i:s', '2024-01-30 19:00:00', $z);
echo $f->format('Y-m-d H:i:s T'), " ", $f->getTimezone()->getName(), " ", $f->getTimestamp(), "\n";
---
2024-01-30 19:00:00 EST America/New_York 1706659200
2024-01-30 19:00:00 EST America/New_York 1706659200
2024-01-30 19:00:00 EST America/New_York 1706659200
