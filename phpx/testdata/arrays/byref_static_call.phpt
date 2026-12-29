name: a by-value array passed through a static or method call splits before a by-ref write
description: >
  Laravel's Arr::except($array) calls static::forget($array, $keys), whose
  parameter is by reference and unsets from the array. The by-value parameter
  must take a copy-on-write handle at the call, so the unset reaches the
  callee's local array and leaves the caller's array intact. Expected output
  is php 8.4's.

runner:
  flatstack: false
---
<?php
class Helper {
    public static function forget(&$array, $key)
    {
        unset($array[$key]);
    }
    public static function except($array, $key)
    {
        static::forget($array, $key);
        return $array;
    }
    public function instanceExcept($array, $key)
    {
        $this->forgetInstance($array, $key);
        return $array;
    }
    public function forgetInstance(&$array, $key)
    {
        unset($array[$key]);
    }
}
$w = ['a' => 1, 'query' => new stdClass, 'b' => 2];
$e = Helper::except($w, 'query');
var_dump(array_key_exists('query', $w), array_key_exists('query', $e), count($w), count($e));
$v = ['a' => 1, 'query' => new stdClass, 'b' => 2];
$h = new Helper();
$f = $h->instanceExcept($v, 'query');
var_dump(array_key_exists('query', $v), array_key_exists('query', $f), count($v), count($f));

---
bool(true)
bool(false)
int(3)
int(2)
bool(true)
bool(false)
int(3)
int(2)
