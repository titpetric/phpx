name: mkdir reports a refusal through the error handler and fileperms reads the mode
description: >
  mkdir answers false and raises the warning php raises when the path cannot
  be made, and a user error handler sees it with the errno php passes. A
  directory that was made answers its permission bits through fileperms.
---
<?php
umask(022);
$base = 'phpx-fixture-file';
file_put_contents($base, 'x');
$seen = null;
set_error_handler(function (int $errno, string $message) use (&$seen): bool {
    $seen = $errno . ':' . $message;
    return true;
});
var_dump(mkdir($base . '/sub'));
restore_error_handler();
echo $seen, "\n";
unlink($base);

$dir = 'phpx-fixture-dir';
mkdir($dir, 0777, true);
echo substr(sprintf('%o', fileperms($dir)), -4), "\n";
rmdir($dir);
---
bool(false)
2:mkdir(): Not a directory
0755
