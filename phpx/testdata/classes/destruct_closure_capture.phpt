name: a destructor object held by a closure capture stays alive
description: >
  A PHP closure captures its `use` variables in an environment the runtime
  keeps beside the callable. The destructor's reachability walk must follow
  those captures: an instance held only by a closure stays alive while the
  closure does, and is destroyed when the closure goes. Laravel's HTTP client
  holds its faked response promise, and the PSR-7 stream body inside it, only
  in a stub closure; without the walk the stream's destructor ran early and
  the next read threw "Stream is detached". Expected output is php 8.4's.
---
<?php
class D {
    public string $name;
    public function __construct(string $name) { $this->name = $name; echo "new {$name}\n"; }
    public function __destruct() { echo "destroy {$this->name}\n"; }
}

$d = new D('held');
$f = function () use ($d) {
    return $d->name;
};
$d = null;
echo "before: ", $f(), "\n";
unset($f);
echo "after unset\n";
---
new held
before: held
destroy held
after unset
