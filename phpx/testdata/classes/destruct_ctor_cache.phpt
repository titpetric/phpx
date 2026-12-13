name: an instance built in a constructor survives a drop another name makes
description: >
  The constructor's return is a flush root before the instance is tracked, so
  the reachability walk caches the object as holding no tracked instance under
  it. The key is the object's version, which the constructor leaves final, and
  a later walk took the cached empty set for an answer: the instance was
  destroyed while a root still held it. Dropping one of two names for it is
  what schedules the walk. The object now stays alive until the program ends,
  as php keeps it. The expected section is what php 8.4 printed.
---
<?php
class W { public function __destruct() { echo "W gone\n"; } }
class K {
    public $v = 'ok';
    public function __construct() { $tmp = new W; $tmp = null; }
    public function __destruct() { $this->v = 'gone'; }
}
$k = new K;
$alias = $k;
$alias = null;
echo "after drop ", $k->v, "\n";
$k->v = 'still';
$alias = $k;
$alias = null;
echo "after second ", $k->v, "\n";
?>
---
W gone
after drop ok
after second still
