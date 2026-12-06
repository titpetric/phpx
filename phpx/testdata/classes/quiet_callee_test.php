<?php
// php's isset() and empty() quiet the reads written in their argument alone.
// Code the argument reaches runs the ordinary way: a property hook's getter
// here reads another property through __get, never __isset.
class QuietHook
{
    public $trace = [];

    public string $value {
        get { return $this->read(); }
    }

    public function __isset(string $name)
    {
        $this->trace[] = "isset:$name";
        return false;
    }

    public function __get(string $name)
    {
        $this->trace[] = "get:$name";
        return "G:$name";
    }

    private function read()
    {
        return $this->inner;
    }
}

$c = new QuietHook();
var_dump(isset($c->value));
echo implode(',', $c->trace), "\n";
