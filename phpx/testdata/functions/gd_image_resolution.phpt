---
name: GdImage resolution and GD encoders writing to a stream
description: >
  Koel's ImageWriter probes Intervention Image's GD driver, which expects a
  GdImage object, reads and sets its resolution with imageresolution(), and
  encodes a JPEG or PNG into a php://temp stream. Expected output is php 8.4's.
---
<?php
$im = imagecreatetruecolor(2, 2);
var_dump(get_class($im), $im instanceof GdImage);
var_dump(imageresolution($im));
var_dump(imageresolution($im, 150));
var_dump(imageresolution($im));
$red = imagecolorallocate($im, 255, 0, 0);
imagefilledrectangle($im, 0, 0, 1, 1, $red);
$jpeg = fopen('php://temp', 'r+');
var_dump(imagejpeg($im, $jpeg, 80));
$png = fopen('php://temp', 'r+');
var_dump(imagepng($im, $png));
var_dump(stream_get_contents($jpeg, offset: 0) !== '', stream_get_contents($png, offset: 0) !== '');

---
string(7) "GdImage"
bool(true)
array(2) {
  [0]=>
  int(96)
  [1]=>
  int(96)
}
bool(true)
array(2) {
  [0]=>
  int(150)
  [1]=>
  int(150)
}
bool(true)
bool(true)
bool(true)
bool(true)
