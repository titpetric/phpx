name: a callable array reaches an inaccessible static method through __callStatic, and reflection reaches it directly
description: >
  php treats an accessible method as callable; a protected or private static
  method is callable as the class's __callStatic when it declares one, which
  is how Laravel's PruneCommand runs `$model::isPrunable()` on Model's
  protected method. ReflectionMethod::invoke reaches a member whatever its
  visibility and does not go through __callStatic.
---
<?php
class A {
    protected function inst() { return "inst"; }
    protected static function stat() { return "stat"; }
    public static function __callStatic($m, $a) { return "__callStatic:$m"; }
}
var_dump(is_callable(['A', 'inst']));
echo call_user_func(['A', 'inst']), "\n";
var_dump(is_callable(['A', 'stat']));
echo call_user_func(['A', 'stat']), "\n";

class B {
    protected static function booted() { return "booted"; }
    private function hidden() { return "hidden"; }
}
echo (new ReflectionMethod('B', 'booted'))->invoke(null), "\n";
$b = new B();
echo (new ReflectionMethod('B', 'hidden'))->invoke($b), "\n";
---
bool(true)
__callStatic:inst
bool(true)
__callStatic:stat
booted
hidden
