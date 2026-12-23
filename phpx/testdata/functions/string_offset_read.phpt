name: string offset reads follow php
description: >
  A string read with a non-numeric string, array or object key raises the
  TypeError php raises; an integer-spelling string and a float, bool or null
  cast follow php with the cast warning; out-of-range offsets warn and answer
  empty; isset(), empty() and ?? read quietly; and unset() refuses string
  offsets. Expected output is php 8.4's.
---
<?php
set_error_handler(function (int $errno, string $message): bool {
    echo "W($errno): $message\n";
    return true;
});
function t(string $label, callable $fn): void {
    try {
        $r = $fn();
        echo $label, " => ";
        var_dump($r);
    } catch (Throwable $e) {
        echo $label, " => ", get_class($e), ": ", $e->getMessage(), "\n";
    }
}
$s = "abc";
t('read x', fn() => $s["x"]);
t('read 1.5', fn() => $s["1.5"]);
t('read 01', fn() => $s["01"]);
t('read -1', fn() => $s["-1"]);
t('read float', fn() => $s[1.9]);
t('read true', fn() => $s[true]);
t('read false', fn() => $s[false]);
t('read null', fn() => $s[null]);
t('read array', fn() => $s[[]]);
t('read object', fn() => $s[new stdClass]);
t('read 3', fn() => $s[3]);
t('read -4', fn() => $s[-4]);
t('isset x', fn() => isset($s["x"]));
t('empty x', fn() => empty($s["x"]));
t('coalesce x', fn() => $s["x"] ?? "d");
t('isset nested', fn() => isset($s["x"]["y"]));
t('unset 1', function () use ($s) { unset($s[1]); return $s; });
t('unset x', function () use ($s) { unset($s["x"]); return $s; });
---
read x => TypeError: Cannot access offset of type string on string
read 1.5 => TypeError: Cannot access offset of type string on string
read 01 => string(1) "b"
read -1 => string(1) "c"
W(2): String offset cast occurred
read float => string(1) "b"
W(2): String offset cast occurred
read true => string(1) "b"
W(2): String offset cast occurred
read false => string(1) "a"
W(2): String offset cast occurred
read null => string(1) "a"
read array => TypeError: Cannot access offset of type array on string
read object => TypeError: Cannot access offset of type stdClass on string
W(2): Uninitialized string offset 3
read 3 => string(0) ""
W(2): Uninitialized string offset -4
read -4 => string(0) ""
isset x => bool(false)
empty x => bool(true)
coalesce x => string(1) "d"
isset nested => bool(false)
unset 1 => Error: Cannot unset string offsets
unset x => Error: Cannot unset string offsets
