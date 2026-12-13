name: a reference to a static property aliases the class's slot
description: >
  `$d =& self::$_defaults` makes the local another name for the static
  property: a write through either name is seen through the other, and
  isset() answers for the property. Dompdf's CSS Style builds its whole
  defaults table this way, so the alias is what lets an application's PDF
  path reach the renderer. A later write to the static property is seen
  through the local too. Upstream binds the value and loses the alias; the
  expected section is what php 8.4 printed.
runner:
  flatstack: false
---
<?php
class Defaults {
    protected static $_defaults = null;
    public static function build() {
        if (!isset(self::$_defaults)) {
            $d =& self::$_defaults;
            $d["size"] = "auto";
            $d["font"] = "serif";
        }
    }
    public static function has($k) { return isset(self::$_defaults[$k]); }
    public static function get($k) { return self::$_defaults[$k] ?? "missing"; }
    public static function set($k, $v) { self::$_defaults[$k] = $v; }
}
Defaults::build();
echo Defaults::has("size") ? "size set\n" : "size missing\n";
echo Defaults::get("size"), " ", Defaults::get("font"), "\n";
Defaults::set("size", "A4");
echo Defaults::get("size"), "\n";

class Counter {
    public static $n = 0;
    public static function bind() {
        $c =& self::$n;
        $c += 2;
        return $c;
    }
}
echo Counter::bind(), " ", Counter::$n, "\n";
Counter::$n = 9;
echo Counter::bind(), " ", Counter::$n, "\n";
?>
---
size set
auto serif
A4
2 2
11 11
