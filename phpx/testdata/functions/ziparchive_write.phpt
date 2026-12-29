name: ZipArchive writes the archive OpenSpout adds its workbook files to
description: >
  OpenSpout builds an xlsx by opening a ZipArchive with CREATE and OVERWRITE,
  adding the workbook's files with addFile() or addFromString(), naming each
  entry's compression method, and closing. The handle creates the archive,
  reports filename as php's absolute path, stores or deflates an entry as set,
  adds directories with a trailing slash, and lets an open archive rename and
  delete entries before close(). Expected output is php 8.4's.

---
<?php
$path = "ziparchive-write-fixture.zip";
$src = "ziparchive-write-source.txt";
@unlink($path);
file_put_contents($src, "source bytes");
$z = new ZipArchive();
var_dump($z->open($path, ZipArchive::CREATE | ZipArchive::OVERWRITE));
var_dump(basename($z->filename) === $path);
var_dump($z->addFromString("a.txt", "hello"));
var_dump($z->addFromString("big.txt", str_repeat("abcdefghij", 1000)));
var_dump($z->addEmptyDir("empty"));
var_dump($z->addFile($src, "src/copy.txt"));
var_dump($z->setCompressionName("big.txt", ZipArchive::CM_DEFAULT));
var_dump($z->setCompressionName("a.txt", ZipArchive::CM_STORE));
var_dump($z->setCompressionName("src/copy.txt", ZipArchive::CM_STORE));
var_dump($z->setCompressionName("missing.txt", ZipArchive::CM_STORE));
var_dump($z->locateName("a.txt"), $z->locateName("empty/"), $z->locateName("missing"));
var_dump($z->numFiles);
var_dump($z->close());

$r = new ZipArchive();
var_dump($r->open($path));
var_dump($r->numFiles);
for ($i = 0; $i < $r->numFiles; $i++) {
    $s = $r->statIndex($i);
    echo $s["name"], " ", $s["size"], " ", $s["comp_method"], "\n";
}
var_dump($r->getFromName("a.txt"));
var_dump($r->getFromName("src/copy.txt"));
var_dump(strlen($r->getFromName("big.txt")));
var_dump($r->renameName("a.txt", "renamed.txt"));
var_dump($r->deleteName("empty/"));
var_dump($r->close());

$r2 = new ZipArchive();
var_dump($r2->open($path));
for ($i = 0; $i < $r2->numFiles; $i++) {
    $s = $r2->statIndex($i);
    echo $s["name"], " ", $s["size"], " ", $s["comp_method"], "\n";
}
var_dump($r2->getFromName("renamed.txt"), $r2->getFromName("a.txt"), $r2->getFromName("empty/"));
var_dump($r2->close());
var_dump($z->open($path, ZipArchive::CREATE | ZipArchive::EXCL));
var_dump($z->open($path . ".missing"));
unlink($path);
unlink($src);

---
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(false)
int(0)
int(2)
bool(false)
int(4)
bool(true)
bool(true)
int(4)
a.txt 5 0
big.txt 10000 8
empty/ 0 0
src/copy.txt 12 0
string(5) "hello"
string(12) "source bytes"
int(10000)
bool(true)
bool(true)
bool(true)
bool(true)
renamed.txt 5 0
big.txt 10000 8
src/copy.txt 12 0
string(5) "hello"
bool(false)
bool(false)
bool(true)
int(10)
int(9)
