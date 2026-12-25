name: a temporary method receiver is destroyed when the call returns
description: >
  A method called on a temporary object, `make()->touch()`, drops that object
  when the call returns and runs its __destruct before the next statement.
  php runs it there; a receiver held in a variable or property stays alive.
  Expected output is php 8.4's.
---
<?php
class D {
    public $n;
    function __construct($n) { $this->n = $n; }
    function __destruct() { echo "drop ", $this->n, "\n"; }
    function touch($label) { echo "touch ", $label, "\n"; return $this; }
}
class Factory {
    static function make($n) { return new D($n); }
}
function make($n) { return new D($n); }

make("call")->touch("a");
echo "after call\n";
(new D("new"))->touch("b");
echo "after new\n";
Factory::make("static")->touch("c");
echo "after static\n";
$held = new D("held");
$held->touch("d");
echo "after held\n";
unset($held);
echo "end\n";
---
touch a
drop call
after call
touch b
drop new
after new
touch c
drop static
after static
touch d
after held
drop held
end
