<?php
class QuietInner
{
    public function __get(string $name)
    {
        echo "inner __get {$name}\n";
        return 42;
    }
}

class QuietOuter
{
    public $inner;

    public function __construct()
    {
        $this->inner = new QuietInner();
    }

    public function __isset(string $name)
    {
        echo "outer __isset {$name}\n";
        return true;
    }

    public function __get(string $name)
    {
        echo "outer __get {$name}\n";
        return $this->inner->value;
    }
}

$o = new QuietOuter();
var_dump(empty($o->missing));
var_dump(isset($o->missing));
