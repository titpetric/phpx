name: token_get_all reports control bytes as T_BAD_CHARACTER
description: >
  A control byte other than horizontal tab, line feed and carriage return, or 0x7f, answers one T_BAD_CHARACTER token carrying that byte rather than a character token, outside a literal. Expected output is php 8.4's, with byte escapes spelled by json_encode.
---
<?php
foreach (["<?php \0", "<?php ?? \0", "<?php \x01", "<?php \x7f"] as $code) {
    foreach (token_get_all($code) as $t) {
        echo is_array($t) ? token_name($t[0]) . ' ' . json_encode($t[1]) . ' ' . $t[2] : json_encode($t), "\n";
    }
    echo "--\n";
}
var_dump(T_BAD_CHARACTER);
---
T_OPEN_TAG "<?php " 1
T_BAD_CHARACTER "\u0000" 1
--
T_OPEN_TAG "<?php " 1
T_COALESCE "??" 1
T_WHITESPACE " " 1
T_BAD_CHARACTER "\u0000" 1
--
T_OPEN_TAG "<?php " 1
T_BAD_CHARACTER "\u0001" 1
--
T_OPEN_TAG "<?php " 1
T_BAD_CHARACTER "" 1
--
int(409)
