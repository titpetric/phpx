---
name: imagefilledpolygon, imagepolygon and imagesetthickness draw as php does
description: >
  A polygon is filled under the even-odd scanline rule, outlined at the
  current thickness, and imagesetpixel paints one pixel; imagecolorat reads
  the colours back. Expected output is php 8.4's.
---
<?php
$im = imagecreatetruecolor(20, 20);
$c = imagecolorallocate($im, 255, 0, 0);
var_dump(imagesetthickness($im, 2));
var_dump(imagefilledpolygon($im, [2, 2, 15, 2, 15, 15, 2, 15], $c));
$p = imagecolorat($im, 10, 10);
$idx = imagecolorsforindex($im, $p);
echo $idx['red'], ",", $idx['green'], ",", $idx['blue'], "\n";
var_dump(imagepolygon($im, [2, 2, 15, 2, 15, 15], imagecolorallocate($im, 0, 0, 255)));
var_dump(imagesetpixel($im, 0, 0, $c));
echo dechex(imagecolorat($im, 0, 0)), "\n";
---
bool(true)
bool(true)
255,0,0
bool(true)
bool(true)
ff0000
