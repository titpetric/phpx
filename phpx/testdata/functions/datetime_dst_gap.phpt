name: a wall clock in a daylight-saving gap moves forward as php moves it
description: >
  php reads a local time inside a spring-forward gap with the pre-transition
  offset, so 02:43 in America/New_York on 2026-03-08 becomes 03:43 EDT. Go picks
  the other offset for that zone and gave 01:43 EST. Expected output is php
  8.4's.
---
<?php
foreach ([['2026-03-08 02:43:24','America/New_York'],['2026-03-29 02:30:00','Europe/Berlin'],['2026-11-01 01:30:00','America/New_York'],['2026-10-25 02:30:00','Europe/Berlin']] as [$s,$z]) {
  $d = new DateTimeImmutable($s, new DateTimeZone($z));
  echo "$z $s => ", $d->format('Y-m-d H:i:s P T'), "\n";
}
---
America/New_York 2026-03-08 02:43:24 => 2026-03-08 03:43:24 -04:00 EDT
Europe/Berlin 2026-03-29 02:30:00 => 2026-03-29 03:30:00 +02:00 CEST
America/New_York 2026-11-01 01:30:00 => 2026-11-01 01:30:00 -04:00 EDT
Europe/Berlin 2026-10-25 02:30:00 => 2026-10-25 02:30:00 +01:00 CET
