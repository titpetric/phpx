name: token_get_all keeps the binary string prefix in php's tokens
description: >
  A binary-prefixed single- or double-quoted string without interpolation is one T_CONSTANT_ENCAPSED_STRING including the prefix, a heredoc's T_START_HEREDOC carries it, and an interpolated binary string opens with a character token holding prefix and quote together, as php 8.4's lexer answers.
---
<?php
$samples = [
    "<?php b'foo';",
    "<?php B\"foo\";",
    "<?php b\"foo\$bar\";",
    "<?php b<<<'STR'\nx\nSTR;\n",
    "<?php B<<<\"STR\"\nx\nSTR;\n",
];
foreach ($samples as $code) {
    foreach (token_get_all($code) as $t) {
        echo is_array($t) ? token_name($t[0]) . ' ' . json_encode($t[1]) : json_encode($t), "\n";
    }
    echo "--\n";
}
---
T_OPEN_TAG "<?php "
T_CONSTANT_ENCAPSED_STRING "b'foo'"
";"
--
T_OPEN_TAG "<?php "
T_CONSTANT_ENCAPSED_STRING "B\"foo\""
";"
--
T_OPEN_TAG "<?php "
"b\""
T_ENCAPSED_AND_WHITESPACE "foo"
T_VARIABLE "$bar"
"\""
";"
--
T_OPEN_TAG "<?php "
T_START_HEREDOC "b<<<'STR'\n"
T_ENCAPSED_AND_WHITESPACE "x\n"
T_END_HEREDOC "STR"
";"
T_WHITESPACE "\n"
--
T_OPEN_TAG "<?php "
T_START_HEREDOC "B<<<\"STR\"\n"
T_ENCAPSED_AND_WHITESPACE "x\n"
T_END_HEREDOC "STR"
";"
T_WHITESPACE "\n"
--
