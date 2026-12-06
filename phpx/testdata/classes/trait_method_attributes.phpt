name: a trait method keeps the attributes it was declared with
description: >
  A class takes a trait's method flattened, and php's ReflectionMethod reports
  the composing class as getDeclaringClass() while getAttributes() answers the
  attributes written on the method in the trait. ReflectionClass::getMethods()
  lists the same attribute. Expected output is what php 8.4 printed.
runner:
  flatstack: false
---
<?php
#[Attribute(Attribute::TARGET_METHOD)]
class Mark
{
    public $method;
    public function __construct() {}
}

trait T
{
    #[Mark]
    public function realPrimaryKey(): string { return 'x'; }
}

class P { use T; }

$m = new ReflectionMethod('P', 'realPrimaryKey');
echo $m->getDeclaringClass()->getName(), "\n";
echo count($m->getAttributes(Mark::class, ReflectionAttribute::IS_INSTANCEOF)), "\n";
foreach ((new ReflectionObject(new P))->getMethods() as $method) {
    if ($method->getName() !== 'realPrimaryKey') { continue; }
    echo count($method->getAttributes(Mark::class, ReflectionAttribute::IS_INSTANCEOF)), "\n";
}
---
P
1
1
