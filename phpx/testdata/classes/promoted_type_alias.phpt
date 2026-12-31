name: a promoted property carries its resolved type alias
description: >
  php resolves a property's type through the file's namespace and `use`
  imports before comparing it with the parent's. A constructor-promoted property
  kept no resolved type, so an imported alias of the parent's class read as a
  type change and refused the class composition. Expected output is php 8.4's.
---
<?php
namespace Example\Types { class Thing {} }
namespace Example {
    use Example\Types\Thing;
    use Example\Types\Thing as Alias;
    class ParentBox { public ?Thing $item; }
    class ChildBox extends ParentBox {
        public function __construct(public ?Alias $item = null) {}
    }
    $b = new ChildBox(new Thing());
    var_dump($b->item instanceof Thing, isset($b->item));
}
---
bool(true)
bool(true)
