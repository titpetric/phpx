name: iconv string helpers count UTF-8 characters
description: >
  iconv_strlen, iconv_substr, iconv_strpos and iconv_strrpos measure offsets and lengths in characters rather than bytes, with php's negative offset and length forms. Expected output is php 8.4's.
---
<?php
var_dump(iconv_strlen('héllo'));
var_dump(iconv_substr('héllo', 1, 3));
var_dump(iconv_substr('héllo', -2));
var_dump(iconv_substr('héllo', 1, -1));
var_dump(iconv_strpos('héllo', 'l'));
var_dump(iconv_strrpos('héllo', 'l'));
var_dump(iconv_strpos('héllo', 'z'));
---
int(5)
string(4) "éll"
string(2) "lo"
string(4) "éll"
int(2)
int(3)
bool(false)
