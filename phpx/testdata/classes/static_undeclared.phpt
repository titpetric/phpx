name: a static property must be declared, and one may not be unset
description: >
  php resolves a static name against the class that runs the reference and
  its chain. A name no declaration carries raises "Access to undeclared static
  property", on a read and on a write alike, and `unset()` of a static
  property raises "Attempt to unset static property" whatever the class
  declares. A declared property still reads and writes across the chain, and
  an inherited name writes the declaring class's storage. The expected section
  is what `php` printed.
---
<?php
class A { public static $x = 1; }
class P { public static $p = 'p'; }
class C extends P {}
try { echo A::$missing, "\n"; } catch (Error $e) { echo get_class($e), ': ', $e->getMessage(), "\n"; }
try { A::$missing = 1; } catch (Error $e) { echo get_class($e), ': ', $e->getMessage(), "\n"; }
try { $v = C::$missing; } catch (Error $e) { echo get_class($e), ': ', $e->getMessage(), "\n"; }
try { unset(A::$x); } catch (Error $e) { echo get_class($e), ': ', $e->getMessage(), "\n"; }
try { unset(P::$p); } catch (Error $e) { echo get_class($e), ': ', $e->getMessage(), "\n"; }
C::$p = 'q'; echo P::$p, "\n";
echo A::$x, "\n";
---
Error: Access to undeclared static property A::$missing
Error: Access to undeclared static property A::$missing
Error: Access to undeclared static property C::$missing
Error: Attempt to unset static property A::$x
Error: Attempt to unset static property P::$p
q
1
