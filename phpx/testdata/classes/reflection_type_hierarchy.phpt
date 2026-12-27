name: Reflection type objects form php's class hierarchy
description: >
  php's reflection type objects share ReflectionType as their base:
  ReflectionNamedType, ReflectionUnionType and ReflectionIntersectionType all
  answer instanceof ReflectionType, and a union or intersection reports its
  parts through getTypes(). Filament's action resolution checks instanceof
  ReflectionType on a method's return type; without the base class it treated
  every action method as unresolvable and Livewire threw PropertyNotFoundException.
  Expected output is php 8.4's.
---
<?php
class Types {
    public ?string $name = null;
    public string|int $id = 0;
    public function named(): ?string { return null; }
    public function union(): string|int { return 1; }
    public function dnf(): (Countable&Iterator)|null { return null; }
    public function inter(): Countable&Iterator { throw new Exception(); }
}
$r = new ReflectionClass(Types::class);
foreach (['named', 'union', 'dnf', 'inter'] as $method) {
    $t = $r->getMethod($method)->getReturnType();
    echo $method, ': ', get_class($t), ' is ReflectionType=', $t instanceof ReflectionType ? 'yes' : 'no',
        ' null=', $t->allowsNull() ? 'yes' : 'no', ' type=', (string) $t, "\n";
    if (method_exists($t, 'getTypes')) {
        foreach ($t->getTypes() as $part) {
            echo '  part: ', get_class($part), ' ', (string) $part, "\n";
        }
    }
}
$p = $r->getProperty('name')->getType();
echo 'property: ', get_class($p), ' named=', $p instanceof ReflectionNamedType ? 'yes' : 'no', ' type=', (string) $p, "\n";
$p2 = $r->getProperty('id')->getType();
echo 'id: ', get_class($p2), ' union=', $p2 instanceof ReflectionUnionType ? 'yes' : 'no', ' type=', (string) $p2, "\n";
---
named: ReflectionNamedType is ReflectionType=yes null=yes type=?string
union: ReflectionUnionType is ReflectionType=yes null=no type=string|int
  part: ReflectionNamedType string
  part: ReflectionNamedType int
dnf: ReflectionUnionType is ReflectionType=yes null=yes type=(Countable&Iterator)|null
  part: ReflectionIntersectionType Countable&Iterator
  part: ReflectionNamedType null
inter: ReflectionIntersectionType is ReflectionType=yes null=no type=Countable&Iterator
  part: ReflectionNamedType Countable
  part: ReflectionNamedType Iterator
property: ReflectionNamedType named=yes type=?string
id: ReflectionUnionType union=yes type=string|int
