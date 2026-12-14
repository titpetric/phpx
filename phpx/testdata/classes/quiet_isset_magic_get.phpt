name: isset() on a nested read calls __get when the class has no __isset
description: >
  A property with no declared slot and no __isset answers false to isset()
  when it is the whole argument, but a read the expression continues from
  needs its value: isset($app->store['view']['paths']) calls __get('store')
  and reads the array behind it. Laravel's view finder writes exactly this
  over the container, where $app->config is Container::__get and the config
  repository is an ArrayAccess; skipping __get dropped the app's view
  overrides and rendered the vendor template. The expected section is what
  php 8.4 printed.
---
<?php
class Store implements ArrayAccess
{
    private $items = ['view' => ['paths' => ['a']]];
    public function __get($name) { return $this->items[$name]; }
    public function offsetExists($k): bool { return isset($this->items[$k]); }
    public function offsetGet($k): mixed { return $this->items[$k]; }
    public function offsetSet($k, $v): void { $this->items[$k] = $v; }
    public function offsetUnset($k): void { unset($this->items[$k]); }
}
class App
{
    private $store;
    public function __construct() { $this->store = new Store(); }
    public function __get($name) { return $this->$name; }
}
$app = new App();
var_dump(isset($app->store));
var_dump(isset($app->store['view']));
var_dump(isset($app->store['view']['paths']));
var_dump(isset($app->store['view']['paths']['a']));
var_dump(isset($app->store['view']['missing']));
$store = $app->store;
var_dump(isset($store['view']['paths']));
---
bool(false)
bool(true)
bool(true)
bool(false)
bool(false)
bool(true)
