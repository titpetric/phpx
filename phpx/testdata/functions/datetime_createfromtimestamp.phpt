name: createFromTimestamp() answers the moment in UTC
description: >
  DateTimeImmutable::createFromTimestamp() and DateTime::createFromTimestamp()
  answer the moment a Unix timestamp names, read in UTC, as php 8.4 does.
---
<?php
$d = DateTimeImmutable::createFromTimestamp(0);
var_dump($d->format('Y-m-d H:i:s'), $d->getTimestamp());
$d2 = DateTime::createFromTimestamp(1700000000);
var_dump($d2->format('Y-m-d H:i:s'), $d2->getTimestamp());
var_dump(get_class($d), get_class($d2));
---
string(19) "1970-01-01 00:00:00"
int(0)
string(19) "2023-11-14 22:13:20"
int(1700000000)
string(17) "DateTimeImmutable"
string(8) "DateTime"
