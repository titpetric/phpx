name: array_column reads the public properties of an object row
description: >
  a row that is an object answers array_column the way `$row->$column` reads
  it: a public property is projected, an array property keeps its shape, and
  a declared private property is out of reach, so that row is skipped.
---
<?php
final class Row
{
    public function __construct(
        public string $id,
        public array $levels,
        private string $secret = 'hidden',
    ) {}
}
$rows = [new Row('ad.codi_postal', ['LEXICAL_ONLY']), new Row('other', [])];
var_dump(array_column($rows, 'id'));
var_dump(array_column($rows, 'levels'));
var_dump(array_column($rows, 'secret'));
---
array(2) {
  [0]=>
  string(14) "ad.codi_postal"
  [1]=>
  string(5) "other"
}
array(2) {
  [0]=>
  array(1) {
    [0]=>
    string(12) "LEXICAL_ONLY"
  }
  [1]=>
  array(0) {
  }
}
array(0) {
}
