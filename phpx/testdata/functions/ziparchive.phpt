name: ZipArchive reads a zip PhpSpreadsheet opens beside its writer
description: >
  PhpSpreadsheet's writer streams a workbook through ZipStream's deflate
  calls, and its reader and image path open the same file with ZipArchive.
  The class answers php's shapes: open() is true or an ER_* code,
  locateName() an index or false, statIndex() the eight-key array, and
  numFiles and name the public properties. The expected section is what php
  8.4 printed, and the archive is built with pack, gzdeflate and crc32 so the
  fixture carries no binary.

---
<?php
$data = "hello zip";
$comp = gzdeflate($data);
$name = "greeting.txt";
$crc = crc32($data);
$local = "PK\x03\x04" . pack('vvvvvVVVvv', 20, 0, 8, 0, 0x21, $crc, strlen($comp), strlen($data), strlen($name), 0) . $name . $comp;
$central = "PK\x01\x02" . pack('vvvvvvVVVvvvvvVV', 20, 20, 0, 8, 0, 0x21, $crc, strlen($comp), strlen($data), strlen($name), 0, 0, 0, 0, 0, 0) . $name;
$eocd = "PK\x05\x06" . pack('vvvvVVv', 0, 0, 1, 1, strlen($central), strlen($local), 0);
$file = "ziparchive-fixture.zip";
file_put_contents($file, $local . $central . $eocd);

$z = new ZipArchive();
var_dump($z->open($file));
var_dump($z->numFiles);
var_dump($z->getNameIndex(0));
var_dump($z->locateName("greeting.txt"));
var_dump($z->locateName("missing.txt"));
var_dump($z->getFromName("greeting.txt"));
$stat = $z->statIndex(0);
var_dump(array_keys($stat));
var_dump($stat["size"], $stat["comp_method"], $stat["crc"] === crc32("hello zip"));
var_dump($z->close());
var_dump($z->open("ziparchive-missing.zip"));
unlink($file);

---
bool(true)
int(1)
string(12) "greeting.txt"
int(0)
bool(false)
string(9) "hello zip"
array(8) {
  [0]=>
  string(4) "name"
  [1]=>
  string(5) "index"
  [2]=>
  string(3) "crc"
  [3]=>
  string(4) "size"
  [4]=>
  string(5) "mtime"
  [5]=>
  string(9) "comp_size"
  [6]=>
  string(11) "comp_method"
  [7]=>
  string(17) "encryption_method"
}
int(9)
int(8)
bool(true)
bool(true)
int(9)
