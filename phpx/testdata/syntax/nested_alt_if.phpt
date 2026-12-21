name: a nested alternative-syntax if does not take the enclosing else
description: >
  In php's colon syntax an inner `if (...) : ... endif;` closes at its own
  endif, so the else after it belongs to the outer if. The parser matched any
  else after an inner block to the inner if, so the outer else vanished and a
  Blade template whose @if branch contains another @if and an @else rendered
  neither branch. Blade compiles @if, @else and @endif to this form; akaunting's
  table actions view rendered empty, leaving the pending-users page without its
  invite-link action. Expected output is php 8.4's.
---
<?php
$flag = false;

if ($flag):
    ?>T<?php if (true): ?>inner<?php endif; ?>
<?php else: ?>
    <div>outer else</div>
<?php endif;
if ($flag):
    if (true): echo "A"; endif;
else:
    echo "B\n";
endif;
---
    <div>outer else</div>
B
