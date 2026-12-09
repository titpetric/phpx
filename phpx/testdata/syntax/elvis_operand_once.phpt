name: the shorthand ternary evaluates its left operand once
description: >
  php evaluates `a ?: b` left once and answers that value when it is truthy.
  phpx kept the same node in Cond and Then, so the interpreter evaluated the
  left operand twice and ran every side effect twice: Carbon's
  `subMonthNoOverflow()` subtracted two months, and urlhub's month chart read
  zero where php counted the visit one month ago. Expected output is php
  8.4's.
---
<?php
// The shorthand ternary evaluates its left operand once and reuses the value.
$calls = 0;
function bump()
{
    global $calls;
    $calls++;
    return $calls;
}
echo bump() ?: 'fallback', "\n";
echo 'calls=', $calls, "\n";

class Counter
{
    public $n = 0;

    public function next()
    {
        $this->n++;

        return $this->n;
    }
}

$c = new Counter();
echo $c->next() ?: 'fallback', "\n";
echo 'method calls=', $c->n, "\n";

$calls = 0;
function falsy()
{
    global $calls;
    $calls++;

    return 0;
}
echo falsy() ?: 'fallback', "\n";
echo 'false calls=', $calls, "\n";

$calls = 0;
echo bump() ?: bump(), "\n";
echo 'both calls=', $calls, "\n";

// The value the condition produced is the value the expression answers.
$picked = 'left' ?: 'right';
echo $picked, "\n";
---
1
calls=1
1
method calls=1
fallback
false calls=1
1
both calls=1
left
