---
name: RecursiveCallbackFilterIterator filters a recursive tree
description: >
  EpeSiCRM's migration inventory walks its data areas with a
  RecursiveCallbackFilterIterator over RecursiveDirectoryIterator to skip
  scratch folders, and reads both leaves and self-first directories.
  Expected output is php 8.4's.
---
<?php
$base = "rcfi-" . bin2hex(random_bytes(4));
mkdir($base . "/data/cache", 0777, true);
mkdir($base . "/data/logs", 0777, true);
mkdir($base . "/data/keep/sub", 0777, true);
file_put_contents($base . "/data/a.txt", "a");
file_put_contents($base . "/data/keep/b.txt", "b");
file_put_contents($base . "/data/keep/sub/c.txt", "c");
file_put_contents($base . "/data/cache/x.txt", "x");
file_put_contents($base . "/data/logs/y.txt", "y");
$root = $base . "/data";
$filter = new RecursiveCallbackFilterIterator(
    new RecursiveDirectoryIterator($root, FilesystemIterator::SKIP_DOTS),
    static fn ($current): bool => ! ($current->isDir() && in_array($current->getFilename(), ["cache", "logs"], true))
);
$names = [];
foreach (new RecursiveIteratorIterator($filter, RecursiveIteratorIterator::LEAVES_ONLY, RecursiveIteratorIterator::CATCH_GET_CHILD) as $file) {
    if ($file->isFile()) {
        $names[] = substr($file->getPathname(), strlen($root) + 1);
    }
}
sort($names);
echo implode(",", $names), "\n";
foreach (new RecursiveIteratorIterator($filter, RecursiveIteratorIterator::SELF_FIRST) as $entry) {
    if ($entry->isDir()) {
        echo "dir ", substr($entry->getPathname(), strlen($root) + 1), "\n";
    }
}
foreach (["a.txt", "keep/b.txt", "keep/sub/c.txt", "cache/x.txt", "logs/y.txt"] as $f) {
    @unlink($root . "/" . $f);
}
@rmdir($root . "/keep/sub");
@rmdir($root . "/keep");
@rmdir($root . "/cache");
@rmdir($root . "/logs");
@rmdir($root);
@rmdir($base);

---
a.txt,keep/b.txt,keep/sub/c.txt
dir keep
dir keep/sub
