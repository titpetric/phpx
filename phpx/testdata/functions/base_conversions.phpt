name: bindec, octdec and hexdec skip non-digit characters
description: >
  php's bindec(), octdec() and hexdec() ignore every character that is not a digit of the base, so `0b11`, `0o10` and `0x1f` convert while stray letters, signs and spaces are skipped and a string with no digit reads zero. Expected output is php 8.4's.
---
<?php
foreach ([
    ['bindec', '0b11'], ['bindec', '1102'], ['bindec', '1 1 0'], ['bindec', 'abc'], ['bindec', ' 11'],
    ['octdec', '0o10'], ['octdec', '0O10'], ['octdec', '078'], ['octdec', '18'], ['octdec', '0x10'],
    ['hexdec', '0x1f'], ['hexdec', '1g1'], ['hexdec', '0b11'],
] as [$f, $v]) {
    echo $f, '(', $v, ') = ', $f($v), "\n";
}
---
bindec(0b11) = 3
bindec(1102) = 6
bindec(1 1 0) = 6
bindec(abc) = 0
bindec( 11) = 3
octdec(0o10) = 8
octdec(0O10) = 8
octdec(078) = 7
octdec(18) = 1
octdec(0x10) = 8
hexdec(0x1f) = 31
hexdec(1g1) = 17
hexdec(0b11) = 2833
