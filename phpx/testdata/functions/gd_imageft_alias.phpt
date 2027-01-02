---
name: imageftbbox and imagefttext are the aliases of imagettfbbox and imagettftext
description: >
  PHP keeps imageftbbox() and imagefttext() as aliases of imagettfbbox() and
  imagettftext(); Intervention Image's GD font processor calls the older name.
  Expected output is php 8.4's.
---
<?php
var_dump(function_exists('imageftbbox'), function_exists('imagefttext'));
var_dump(@imageftbbox(20, 0, '/nonexistent/font.ttf', 'Hi'));
---
bool(true)
bool(true)
bool(false)
