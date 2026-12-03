name: a Go slice and an array literal compare identical
description: >
  a binding answers a list as a Go slice, while an array literal builds the
  interpreter's own array, and php sees one array either way. Strict equality
  walks both as arrays, so array_values() of a list matches the list, nested
  values included, and serialize() writes the same bytes for both shapes.
---
<?php
$values = array_values(['LEXICAL_ONLY']);
$literal = ['LEXICAL_ONLY'];
var_dump($values === $literal);
var_dump([$values] === [$literal]);
var_dump(serialize([$values]) === serialize([$literal]));
$copy = ['LEXICAL_ONLY'];
var_dump(array_values($copy) === $copy);
---
bool(true)
bool(true)
bool(true)
bool(true)
