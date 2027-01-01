---
name: class_exists answers php's no for host-only classes
description: >
  The host binds Mail, Database, Time and SharedMemory constructors that php
  has no class for. class_exists('mail') answered true, so Laravel's
  Router::prependGroupController() took a route action named mail for an
  invokable controller class and failed the app's boot; php answers false.
  Expected output is php 8.4's.
---
<?php
foreach (['mail', 'Mail', 'database', 'Database', 'time', 'Time', 'sharedmemory', 'SharedMemory', 'DateTime', 'DateTimeImmutable', 'IntlDateFormatter', 'DOMDocument', 'PDO', 'finfo', 'ZipArchive', 'WeakReference', 'RuntimeException', 'DateInvalidTimeZoneException', 'NoSuchClass'] as $class) {
    echo $class, '=', class_exists($class) ? 'yes' : 'no', "\n";
}
---
mail=no
Mail=no
database=no
Database=no
time=no
Time=no
sharedmemory=no
SharedMemory=no
DateTime=yes
DateTimeImmutable=yes
IntlDateFormatter=yes
DOMDocument=yes
PDO=yes
finfo=yes
ZipArchive=yes
WeakReference=yes
RuntimeException=yes
DateInvalidTimeZoneException=yes
NoSuchClass=no
