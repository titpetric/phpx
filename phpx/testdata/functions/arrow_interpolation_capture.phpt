name: arrow functions capture variables read in interpolated strings
description: >
  An arrow function's capture list names every variable its body reads, and a
  variable inside a double-quoted or heredoc interpolation is one of them. A
  variable read only through `"{$ns}{$file}"`, `"$a[$key]"` or a heredoc part
  is captured by value; a parameter is not captured twice. Expected output is
  php 8.4's.
---
<?php
function label(string $ns, string $file) {
    return fn ($name) => "{$ns}{$file}:{$name}";
}
$f = label("App\\", "Discount");
echo $f("class"), "\n";

$prefix = "order";
$key = "id";
$row = ["id" => 42];
$simple = fn ($suffix) => "$prefix-$suffix";
echo $simple("x"), "\n";
$sub = fn () => "$row[$key]";
echo $sub(), "\n";

$multi = "line";
$doc = fn ($v) => <<<TXT
{$multi}: {$v}
TXT;
echo $doc("one"), "\n";

$outer = "out";
$nested = fn ($in) => fn () => "{$outer}/{$in}";
echo $nested("in")(), "\n";
---
App\Discount:class
order-x
42
line: one
out/in
