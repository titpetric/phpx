name: ReflectionClass reads its constants as ReflectionClassConstant entries
description: >
  ReflectionClass::getReflectionConstants() answers each constant as a
  ReflectionClassConstant with its name, declaring class, visibility,
  modifiers and value, and the filter keeps the constants of matching
  visibility. Expected output is php 8.4's.
---
<?php
class RC {
    public const A = 1;
    protected const B = [2, 3];
    private const C = 'three';
}
$r = new ReflectionClass(RC::class);
var_dump(count($r->getConstants()), $r->hasConstant('A'), $r->getConstant('C'));
foreach ($r->getReflectionConstants() as $c) {
    echo get_class($c), ' ', $c->name, ' ', $c->class, ' ', $c->isPublic() ? 'public' : ($c->isProtected() ? 'protected' : 'private'), ' ', $c->getModifiers(), ' ', json_encode($c->getValue()), "\n";
}
$pub = $r->getReflectionConstants(ReflectionClassConstant::IS_PUBLIC);
var_dump(count($pub), $pub[0]->getName(), $pub[0]->getDeclaringClass()->getName());
$prot = $r->getReflectionConstants(ReflectionClassConstant::IS_PROTECTED);
var_dump(count($prot), $prot[0]->getName());
---
int(3)
bool(true)
string(5) "three"
ReflectionClassConstant A RC public 1 1
ReflectionClassConstant B RC protected 2 [2,3]
ReflectionClassConstant C RC private 4 "three"
int(1)
string(1) "A"
string(2) "RC"
int(1)
string(1) "B"
