---
name: imagefilledellipse and getimagesizefromstring answer php
description: >
  EpesiCRM's MailLogoPlate draws rounded plate corners with
  imagefilledellipse() and reads the PNG back with getimagesizefromstring();
  both were undefined. Expected output is php 8.4's.
---
<?php
$im = imagecreatetruecolor(20, 10);
$bg = imagecolorallocate($im, 0, 0, 0);
$c = imagecolorallocate($im, 255, 0, 0);
imagefilledrectangle($im, 0, 0, 19, 9, $bg);
imagefilledellipse($im, 10, 5, 8, 8, $c);
ob_start();
imagepng($im);
$png = (string) ob_get_clean();
$info = getimagesizefromstring($png);
echo $info[0], 'x', $info[1], ' type=', $info[2], "\n";
echo imagecolorat($im, 10, 5) === $c ? 'center' : 'other', "\n";
var_dump(getimagesizefromstring('not an image'));
---
20x10 type=3
center
bool(false)
