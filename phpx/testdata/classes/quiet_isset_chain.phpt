name: isset() reads a property on a method result, not a true
description: >
  isset($o->selection, $o->selection->attributes()->sqref) asks the magic
  accessor for the selection object of the second argument too. The quiet
  mode answers true for a property that is the whole argument, and this
  property is not: the method call it hands to attributes() needs the object.
  SimpleXML readers write the pattern; the expected section is what php 8.4
  printed.
---
<?php
class Selection
{
    public function attributes()
    {
        return new Attrs();
    }
}
class Attrs
{
    public function __get($name)
    {
        return $name === 'sqref' ? 'A1' : null;
    }
    public function __isset($name)
    {
        return $name === 'sqref';
    }
}
class Sheet
{
    public function __get($name)
    {
        return $name === 'selection' ? new Selection() : null;
    }
    public function __isset($name)
    {
        return $name === 'selection';
    }
}
$sheet = new Sheet();
var_dump(isset($sheet->selection, $sheet->selection->attributes()->sqref));
var_dump(isset($sheet->selection, $sheet->selection->attributes()->missing));
---
bool(true)
bool(false)
