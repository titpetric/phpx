<?php
class PrivateA
{
    private function who(): string
    {
        return "A::who (private)\n";
    }

    public function callWho(): string
    {
        return $this->who();
    }
}

class PrivateB extends PrivateA
{
    public function who(): string
    {
        return "B::who (public)\n";
    }
}

$b = new PrivateB();
echo $b->callWho();
echo $b->who();
