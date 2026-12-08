name: floatval() reads a value as a float
description: >
  A numeric string keeps its numeric prefix, an array casts to 1 when it holds
  anything and 0 when it does not, and a bool is 1 or 0. Expected output is php
  8.4's.
---
<?php
var_dump(floatval('12abc'), floatval([1, 2]), floatval([]), floatval(true), floatval('1.5e3'), floatval('-3.25'));
---
float(12)
float(1)
float(0)
float(1)
float(1500)
float(-3.25)
