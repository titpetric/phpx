name: ??= on an ArrayAccess object stores through offsetSet
description: >
  php reads `$object[$k] ??= $v` through offsetExists and offsetGet, and calls
  offsetSet only when the key is missing or reads null; the call order is
  pinned by a class that logs each operation. An object that already holds a
  non-null value is left alone. Expected output is what php 8.4 printed.
runner:
  flatstack: false
---
<?php
class Log implements ArrayAccess {
    public array $d = [];
    public array $log = [];
    public function offsetExists($k): bool { $this->log[] = "exists($k)"; return array_key_exists($k, $this->d); }
    public function offsetGet($k): mixed { $this->log[] = "get($k)"; return $this->d[$k] ?? null; }
    public function offsetSet($k, $v): void { $this->log[] = "set($k)"; $this->d[$k] = $v; }
    public function offsetUnset($k): void { $this->log[] = "unset($k)"; unset($this->d[$k]); }
}
$o = new Log;
$o->d = ['pre' => ['v' => 1], 'nil' => null];
$o['pre'] ??= ['v' => 2];
$o['nil'] ??= ['v' => 3];
$o['miss'] ??= ['v' => 4];
echo json_encode($o->d), "\n";
echo implode(" ", $o->log), "\n";
$ao = new ArrayObject();
$ao['k'] = 'set';
echo $ao['k'] ??= 'other', "\n";
echo $ao['new'] ??= 'other', "\n";
echo json_encode($ao->getArrayCopy()), "\n";
---
{"pre":{"v":1},"nil":{"v":3},"miss":{"v":4}}
exists(pre) get(pre) exists(nil) get(nil) set(nil) exists(miss) set(miss)
set
other
{"k":"set","new":"other"}
