name: ReflectionProperty getValue answers an array by value
description: >
  ReflectionProperty::getValue() answers the property by value, as php reads a
  property, for an instance property and a static one: a write to an array it
  returns leaves the object's own array alone. Livewire's
  Utils::getPublicPropertiesDefinedOnSubclass() reads a component's public
  properties through reflection and dehydrates the values it returns in place;
  when the returned array aliases the property, the component keeps the
  dehydrated tuple. Expected output is php 8.4's.
---
<?php
class C {
    public array $a = ['x' => ['v']];
    public static array $s = ['y' => ['w']];
}
$c = new C;
$v = (new ReflectionProperty(C::class, 'a'))->getValue($c);
$v['x'] = 'changed';
echo json_encode($c->a), "\n";

$v = (new ReflectionProperty(C::class, 'a'))->getRawValue($c);
$v['z'] = 1;
echo json_encode($c->a), "\n";

$s = (new ReflectionProperty(C::class, 's'))->getValue();
$s['y'] = 'changed';
echo json_encode(C::$s), "\n";

$d = (new ReflectionProperty(C::class, 'a'))->getDefaultValue();
$d['x'] = 'default';
$c2 = new C;
echo json_encode($c2->a), "\n";
---
{"x":["v"]}
{"x":["v"]}
{"y":["w"]}
{"x":["v"]}
