---
name: DateTimeZone::getTransitions answers php's transition table
description: >
  dragonmantank/cron-expression asks DateTimeZone::getTransitions() for the
  DST change around a scheduled hour; the method was absent, so Pelican's
  timezone schedule tests failed. Expected output is php 8.4's.
---
<?php
foreach ([['UTC', 0, 86400 * 400], ['Europe/Ljubljana', 1704067200, 1720000000], ['America/New_York', 1704067200, 1720000000]] as [$name, $a, $b]) {
    $z = new DateTimeZone($name);
    $t = $z->getTransitions($a, $b);
    echo $name, ' ', count($t), "\n";
    foreach (array_slice($t, 0, 3) as $row) {
        echo $row['ts'], '|', $row['time'], '|', $row['offset'], '|', $row['isdst'] ? 'dst' : 'std', '|', $row['abbr'], "\n";
    }
}
---
UTC 1
0|1970-01-01T00:00:00+00:00|0|std|UTC
Europe/Ljubljana 2
1704067200|2024-01-01T00:00:00+00:00|3600|std|CET
1711846800|2024-03-31T01:00:00+00:00|7200|dst|CEST
America/New_York 2
1704067200|2024-01-01T00:00:00+00:00|-18000|std|EST
1710054000|2024-03-10T07:00:00+00:00|-14400|dst|EDT
