name: string offset writes follow php
description: >
  A string offset write takes an integer or an integer-spelling string, pads
  past the end with spaces, refuses an empty replacement and a non-numeric or
  array key with php's TypeError or Error, warns on a negative offset before
  the string and on a value longer than one byte, and refuses append, compound
  assignment, increment and references. The flatstack engine does not write
  string offsets back to their base, so the fixture skips it. Expected output
  is php 8.4's.
runner:
  flatstack: false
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
t('write 1', function () { $s = "abc"; $s[1] = "Z"; return $s; });
t('write "1"', function () { $s = "abc"; $s["1"] = "Z"; return $s; });
t('write "01"', function () { $s = "abc"; $s["01"] = "Z"; return $s; });
t('write " 1"', function () { $s = "abc"; $s[" 1"] = "Z"; return $s; });
t('write x', function () { $s = "abc"; $s["x"] = "Z"; return $s; });
t('write array', function () { $s = "abc"; $s[[]] = "Z"; return $s; });
t('write float', function () { $s = "abc"; $s[1.9] = "Z"; return $s; });
t('write null', function () { $s = "abc"; $s[null] = "Z"; return $s; });
t('write -1', function () { $s = "abc"; $s[-1] = "Z"; return $s; });
t('write -4', function () { $s = "abc"; $r = ($s[-4] = "Z"); return [$s, $r]; });
t('write past end', function () { $s = "ab"; $s[4] = "Z"; return $s; });
t('write empty', function () { $s = "abc"; $s[1] = ""; return $s; });
t('write two chars', function () { $s = "abc"; $r = ($s[1] = "XY"); return [$s, $r]; });
t('write int', function () { $s = "abc"; $s[1] = 0; return $s; });
t('append', function () { $s = "abc"; $s[] = "Z"; return $s; });
t('cat', function () { $s = "abc"; $s[1] .= "Z"; return $s; });
t('cat x', function () { $s = "abc"; $s["x"] .= "Z"; return $s; });
t('inc', function () { $s = "abc"; $s[1]++; return $s; });
t('inc x', function () { $s = "abc"; $s["x"]++; return $s; });
t('ref 1', function () { $s = "abc"; $r =& $s[1]; return $s; });
t('ref x', function () { $s = "abc"; $r =& $s["x"]; return $s; });
t('ref store', function () { $s = "abc"; $x = "Z"; $s[1] =& $x; return $s; });
t('nested write', function () { $a = ["abc"]; $a[0][1] = "Z"; return $a; });
t('assign expr', function () { $s = "abc"; $r = ($s[1] = "Z"); return [$s, $r]; });
---
write 1 => string(3) "aZc"
write "1" => string(3) "aZc"
write "01" => string(3) "aZc"
write " 1" => string(3) "aZc"
write x => TypeError: Cannot access offset of type string on string
write array => TypeError: Cannot access offset of type array on string
W(2): String offset cast occurred
write float => string(3) "aZc"
W(2): String offset cast occurred
write null => string(3) "Zbc"
write -1 => string(3) "abZ"
W(2): Illegal string offset -4
write -4 => array(2) {
  [0]=>
  string(3) "abc"
  [1]=>
  NULL
}
write past end => string(5) "ab  Z"
write empty => Error: Cannot assign an empty string to a string offset
W(2): Only the first byte will be assigned to the string offset
write two chars => array(2) {
  [0]=>
  string(3) "aXc"
  [1]=>
  string(1) "X"
}
write int => string(3) "a0c"
append => Error: [] operator not supported for strings
cat => Error: Cannot use assign-op operators with string offsets
cat x => TypeError: Cannot access offset of type string on string
inc => Error: Cannot increment/decrement string offsets
inc x => TypeError: Cannot access offset of type string on string
ref 1 => Error: Cannot create references to/from string offsets
ref x => TypeError: Cannot access offset of type string on string
ref store => Error: Cannot create references to/from string offsets
nested write => array(1) {
  [0]=>
  string(3) "aZc"
}
assign expr => array(2) {
  [0]=>
  string(3) "aZc"
  [1]=>
  string(1) "Z"
}
