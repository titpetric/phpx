---
name: php -r runs inline code and passes the words after it as argv
description: >
  php's -r flag runs a program named on the command line with no script file,
  keeping "Standard input code" as $argv[0] and passing the remaining words.
  Expected output is php 8.4's.
---
<?php
$code = 'echo 40 + 2, "\n"; echo $argv[0], "\n"; echo $argv[1], "\n"; echo $argv[2], "\n";';
echo shell_exec(escapeshellarg(PHP_BINARY) . ' -r ' . escapeshellarg($code) . ' -- first second');
---
42
Standard input code
first
second
