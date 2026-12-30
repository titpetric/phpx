name: RegexIterator filters iterator values by pattern
description: >
  RegexIterator filters an iterator by its pattern, answering matches for MATCH, GET_MATCH, ALL_MATCHES and SPLIT modes, matching keys under USE_KEY, accepting non-matches under INVERT_MATCH, and honouring PREG_OFFSET_CAPTURE and Stringable values such as SplFileInfo. Expected output is php 8.4's.
---
<?php
$it = new RegexIterator(new ArrayIterator(['alpha', 'beta', 'abacus', 'gamma']), '/^a/');
foreach ($it as $k => $v) { echo $k, '=>', $v, "\n"; }
$it = new RegexIterator(new ArrayIterator(['alpha', 'beta', 'abacus', 'gamma']), '/^a/', RegexIterator::GET_MATCH);
foreach ($it as $k => $v) { echo $k, '=>', json_encode($v), "\n"; }
$it = new RegexIterator(new ArrayIterator(['alpha', 'abacus']), '/^(a)(b)/', RegexIterator::ALL_MATCHES);
foreach ($it as $k => $v) { echo $k, '=>', json_encode($v), "\n"; }
$it = new RegexIterator(new ArrayIterator(['alpha', 'beta', 'gamma']), '/a/', RegexIterator::SPLIT);
foreach ($it as $k => $v) { echo $k, '=>', json_encode($v), "\n"; }
$it = new RegexIterator(new ArrayIterator(['a1' => 'alpha', 'b2' => 'beta', 'x3' => 'abacus']), '/^(a|b)\d$/', RegexIterator::MATCH, RegexIterator::USE_KEY);
foreach ($it as $k => $v) { echo $k, '=>', $v, "\n"; }
$it = new RegexIterator(new ArrayIterator(['alpha', 'beta', 'abacus']), '/a/', RegexIterator::MATCH, RegexIterator::INVERT_MATCH);
foreach ($it as $k => $v) { echo $k, '=>', $v, "\n"; }
$it = new RegexIterator(new ArrayIterator(['alpha']), '/^(a)/', RegexIterator::GET_MATCH, 0, PREG_OFFSET_CAPTURE);
foreach ($it as $k => $v) { echo $k, '=>', json_encode($v), "\n"; }
$it = new RegexIterator(new ArrayIterator([new SplFileInfo('a.php'), new SplFileInfo('b.txt'), new SplFileInfo('c.php')]), '/\.php$/');
foreach ($it as $file) { echo $file->getFilename(), "\n"; }
$it = new RegexIterator(new ArrayIterator(['x']), '/x/', RegexIterator::GET_MATCH);
echo $it->getRegex(), ' ', $it->getMode(), ' ', $it->getFlags(), ' ', $it->getPregFlags(), "\n";
$it->setMode(RegexIterator::MATCH);
echo $it->getMode(), "\n";
---
0=>alpha
2=>abacus
0=>["a"]
2=>["a"]
1=>[["ab"],["a"],["b"]]
0=>["","lph",""]
1=>["bet",""]
2=>["g","mm",""]
a1=>alpha
b2=>beta
0=>[["a",0],["a",0]]
a.php
c.php
/x/ 1 0 0
0
