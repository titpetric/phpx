name: bcmath works over decimal strings at the scale php keeps
description: >
  the bcmath functions take and answer numeric strings of any length, so an
  identifier's digit fold runs past PHP_INT_MAX without losing digits. The
  default scale is bcscale()'s, zero until a script raises it, and an explicit
  third argument overrides it for one call.
---
<?php
echo bcadd("1.0", "2.00"), "\n";
echo bcadd("1.005", "2.00", 2), "\n";
echo bcsub("5", "8"), "\n";
echo bcmul("1.5", "2.5", 2), "\n";
echo bcdiv("7", "3", 4), "\n";
echo bcmod("10.5", "3"), "\n";
echo bcmod("-10", "3"), "\n";
echo bccomp("1.0", "1.00"), " ", bccomp("2", "1"), "\n";
echo bcpow("2", "10"), "\n";
echo bcsqrt("2", 5), "\n";
bcscale(3);
echo bcadd("1.5", "2.25"), "\n";
bcscale(0);
echo bcmul("1.5", "2.25"), "\n";
---
3
3.00
-3
3.75
2.3333
1
-1
0 1
1024
1.41421
3.750
3
