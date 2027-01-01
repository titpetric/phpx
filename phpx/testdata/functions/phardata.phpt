---
name: PharData builds, reads, iterates and extracts tar archives
description: >
  EpeSiCRM's migration cleanup archives removed files with addFile() and counts
  the entries through RecursiveIteratorIterator, then its Roundcube installer
  unpacks a release tar. PharData writes tar and tar.gz, lists top-level
  entries with directory nodes, answers count() with every stored entry,
  extracts with extractTo() and refuses an existing target unless overwrite is
  set. The bytecode engine declines the fixture: offset assignment on a host
  ArrayAccess class has no compiler rule. Expected output is php 8.4's.
runner:
  flatstack: false
---
<?php
$base = "phardata-" . bin2hex(random_bytes(4));
@mkdir($base, 0777, true);
$tar = $base . "/archive.tar";
$src = $base . "/src.txt";
file_put_contents($src, "hello phar");
$a = new PharData($tar);
$a->addFile($src, "nested/payload.txt");
$a->addFromString("plain.txt", "line one\nline two\n");
$a->addEmptyDir("empty");
unset($a);

$v = new PharData($tar);
echo $v->getPath() !== "" ? "path ok" : "path missing", "\n";
$n = 0;
foreach (new RecursiveIteratorIterator($v) as $unused) { $n++; }
echo $n, "\n";
var_dump(count($v));
foreach ($v as $key => $file) {
    echo basename($key), "|", $file->getFilename(), "|", (int) $file->isDir(), "\n";
}
$v->extractTo($base . "/out");
var_dump(file_get_contents($base . "/out/nested/payload.txt"));
var_dump(file_get_contents($base . "/out/plain.txt"));
var_dump($v["plain.txt"]->getContent());
$v["extra.txt"] = "added";
try { $v->extractTo($base . "/out"); } catch (PharException $e) { echo "exists refused\n"; }
$v->extractTo($base . "/out", null, true);
var_dump(file_get_contents($base . "/out/extra.txt"));
var_dump(extension_loaded('phar'));
@unlink($tar); @unlink($src);
@unlink($base . "/out/nested/payload.txt"); @unlink($base . "/out/plain.txt"); @unlink($base . "/out/extra.txt");
@rmdir($base . "/out/nested"); @rmdir($base . "/out/empty"); @rmdir($base . "/out"); @rmdir($base);

---
path ok
2
int(3)
empty|empty|1
nested|nested|1
plain.txt|plain.txt|0
string(10) "hello phar"
string(18) "line one
line two
"
string(18) "line one
line two
"
exists refused
string(5) "added"
bool(true)
