name: GD image decoding, alpha colours, copies and palette conversion
description: >
  The GD surface Intervention Image and Endroid QR Code reach for decodes an
  image from a string, allocates alpha colours, copies pixels, toggles
  interlacing, converts between true colour and palette handles and maps
  image types to MIME names. extension_loaded() answers gd, xmlreader and zip.
  Expected output is php 8.4's.
---
<?php
var_dump(extension_loaded('gd'), extension_loaded('xmlreader'), extension_loaded('zip'));
$info = gd_info();
var_dump(isset($info['GD Version']), $info['JPEG Support'], $info['PNG Support'], $info['GIF Read Support'], $info['GIF Create Support']);
$mime = [];
foreach ([1, 2, 3, 6, 17, 18, 19, 99] as $t) { $mime[$t] = image_type_to_mime_type($t); }
echo json_encode($mime), "\n";

$im = imagecreatetruecolor(4, 4);
var_dump(imagealphablending($im, false), imagesavealpha($im, true), imageistruecolor($im));
$red = imagecolorallocate($im, 255, 0, 0);
var_dump($red, imagecolortransparent($im));
var_dump(imagecolortransparent($im, $red));
var_dump(imagefill($im, 0, 0, $red), imagecolorat($im, 2, 2));
var_dump(imageinterlace($im), imageinterlace($im, true));

$alpha = imagecolorallocatealpha($im, 0, 255, 0, 64);
$rgba = imagecolorsforindex($im, $alpha);
var_dump($alpha, $rgba['red'], $rgba['green'], $rgba['blue'], $rgba['alpha']);

$other = imagecreatetruecolor(4, 4);
$blue = imagecolorallocate($other, 0, 0, 255);
imagefill($other, 0, 0, $blue);
var_dump(imagecopy($im, $other, 0, 0, 0, 0, 2, 2), imagecolorat($im, 1, 1), imagecolorat($im, 3, 3));

ob_start();
var_dump(imagejpeg($im, null, 90));
$bytes = ob_get_clean();
$decoded = imagecreatefromstring($bytes);
var_dump(is_object($decoded), imagesx($decoded), imagesy($decoded), imageistruecolor($decoded));
var_dump(@imagecreatefromstring("not an image"));

var_dump(imagetruecolortopalette($im, false, 4), imageistruecolor($im));
var_dump(imagepalettetotruecolor($im), imageistruecolor($im));
---
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
{"1":"image\/gif","2":"image\/jpeg","3":"image\/png","6":"image\/bmp","17":"image\/vnd.microsoft.icon","18":"image\/webp","19":"image\/avif","99":"application\/octet-stream"}
bool(true)
bool(true)
bool(true)
int(16711680)
int(-1)
int(16711680)
bool(true)
int(16711680)
bool(false)
bool(true)
int(1073807104)
int(0)
int(255)
int(0)
int(64)
bool(true)
int(255)
int(16711680)
bool(true)
int(4)
int(4)
bool(true)
bool(false)
bool(true)
bool(false)
bool(true)
bool(true)
