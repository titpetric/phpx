name: an attribute nowdoc skips its apostrophes
description: >
  The attribute scanner balances brackets over a `#[ ... ]` group, and an
  apostrophe in a nowdoc body read as an opening quote that ran to the end of
  the file. A heredoc or nowdoc body is now stepped over as text. Expected
  output is php 8.4's.
---
<?php
class Description { public function __construct(public string $text) {} }
#[Description(<<<'TEXT'
    The company's money over a period
    TEXT)]
class Y {}
var_dump(class_exists('Y'));
---
bool(true)
