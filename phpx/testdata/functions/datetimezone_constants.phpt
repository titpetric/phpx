name: DateTimeZone answers its group constants
description: >
  DateTimeZone's group constants name the zone groups listIdentifiers() takes
  and ALL_WITH_BC names every group. Expected output is php 8.4's.
---
<?php
var_dump(DateTimeZone::AFRICA, DateTimeZone::AMERICA, DateTimeZone::ASIA);
var_dump(DateTimeZone::UTC, DateTimeZone::ALL, DateTimeZone::ALL_WITH_BC);
var_dump(DateTimeZone::PER_COUNTRY);
---
int(1)
int(2)
int(16)
int(1024)
int(2047)
int(4095)
int(4096)
