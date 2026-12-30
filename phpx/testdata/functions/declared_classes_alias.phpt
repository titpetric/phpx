name: class_alias appends the alias to get_declared_classes
description: >
  A class alias is recorded under its lowercase spelling when class_alias()
  runs, and the declared classes list only grows at its end, so a caller that
  snapshots the list before and after class_alias() reads the alias as the
  tail. Expected output is php 8.4's.
---
<?php
class BaseClass {}
class OtherClass {}
$before = get_declared_classes();
class_alias('BaseClass', 'ZAliasClass');
$afterAlias = get_declared_classes();
class_alias('OtherClass', 'AAliasClass');
$afterSecond = get_declared_classes();
echo implode(',', array_slice($afterAlias, count($before))), "\n";
echo implode(',', array_slice($afterSecond, count($afterAlias))), "\n";
var_dump(class_exists('ZAliasClass'), in_array('zaliasclass', $afterAlias, true));
---
zaliasclass
aaliasclass
bool(true)
bool(true)
