name: an invalid timezone raises DateInvalidTimeZoneException
description: >
  php 8.3's date exception classes are declared and DateTimeZone::__construct()
  raises DateInvalidTimeZoneException for a name it does not know. The fork
  raised a plain Error and declared none of the classes, so a catch for the
  exception did not run. Expected output is php 8.4's.
---
<?php
var_dump(class_exists('DateInvalidTimeZoneException'));
var_dump(class_exists('DateMalformedStringException'));
var_dump(is_subclass_of('DateInvalidTimeZoneException', 'DateException'));
try { new DateTimeZone('Not/AZone'); } catch (DateInvalidTimeZoneException $e) { echo get_class($e), ": ", $e->getMessage(), "\n"; }
try { new DateTimeImmutable('not a date'); } catch (DateMalformedStringException $e) { echo "caught ", get_class($e), "\n"; }
---
bool(true)
bool(true)
bool(true)
DateInvalidTimeZoneException: DateTimeZone::__construct(): Unknown or bad timezone (Not/AZone)
caught DateMalformedStringException
