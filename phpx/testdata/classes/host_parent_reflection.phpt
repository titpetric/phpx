name: reflection sees a host parent's methods on a script subclass
description: >
  A script class extending a host class such as DateTime inherits the host's
  methods, so ReflectionMethod finds one on the subclass and names the host class
  as its declaring class. The description walked script declarations alone and
  reported the method missing, which Carbon's default-method check reads.
  Expected output is php 8.4's.
---
<?php
class MyDate extends DateTime {}
$d = new MyDate('2024-01-01 00:00:00', new DateTimeZone('UTC'));
echo $d->getOffset(), "\n";
$r = new ReflectionMethod(MyDate::class, 'getOffset');
echo $r->getName(), " ", $r->getDeclaringClass()->getName(), "\n";
echo $r->isPublic() ? "public\n" : "hidden\n";
---
0
getOffset DateTime
public
