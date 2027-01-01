name: token_get_all reports <> as T_IS_NOT_EQUAL
description: >
  PHP's lexer reports the <> operator as T_IS_NOT_EQUAL and keeps its written
  spelling, as php 8.4's token_get_all answers.
---
<?php
foreach (token_get_all("<?php \$a <> \$b;") as $t) {
    echo is_array($t) ? token_name($t[0]) . ' ' . json_encode($t[1]) : json_encode($t), "\n";
}
---
T_OPEN_TAG "<?php "
T_VARIABLE "$a"
T_WHITESPACE " "
T_IS_NOT_EQUAL "<>"
T_WHITESPACE " "
T_VARIABLE "$b"
";"
