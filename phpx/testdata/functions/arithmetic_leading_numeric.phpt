name: arithmetic over a leading-numeric string warns and converts its prefix
description: >
  php emits "A non-numeric value encountered" for each string operand carrying
  trailing junk after a number, converts that numeric prefix keeping int and
  float, and stays silent for a clean numeric string with surrounding spaces
  or for a refused operand. Expected output is php 8.4's.
---
<?php
set_error_handler(function (int $errno, string $message): bool {
    echo "W($errno): $message\n";
    return true;
});
function t(string $label, callable $fn): void {
    try {
        echo $label, " => ";
        var_dump($fn());
    } catch (Throwable $e) {
        echo $label, " => ", get_class($e), ": ", $e->getMessage(), "\n";
    }
}
t('prefix + int', fn() => "2x" + 1);
t('int + prefix', fn() => 1 + "2x");
t('two prefixes', fn() => "2x" + "3y");
t('prefix * float', fn() => "2.5x" * 2);
t('prefix mod', fn() => "7x" % 4);
t('prefix pow', fn() => 2 ** "3x");
t('prefix compound', function () { $s = "2x"; $s += 1; return $s; });
t('unary plus', fn() => +"2x");
t('space prefix', fn() => " 2 x" + 1);
t('clean suffix space', fn() => "2 " + 1);
t('clean leading space', fn() => " 2" + 1);
t('exponent', fn() => "1e2" + 1);
t('all junk', fn() => "x" + 1);
---
prefix + int => W(2): A non-numeric value encountered
int(3)
int + prefix => W(2): A non-numeric value encountered
int(3)
two prefixes => W(2): A non-numeric value encountered
W(2): A non-numeric value encountered
int(5)
prefix * float => W(2): A non-numeric value encountered
float(5)
prefix mod => W(2): A non-numeric value encountered
int(3)
prefix pow => W(2): A non-numeric value encountered
int(8)
prefix compound => W(2): A non-numeric value encountered
int(3)
unary plus => W(2): A non-numeric value encountered
int(2)
space prefix => W(2): A non-numeric value encountered
int(3)
clean suffix space => int(3)
clean leading space => int(3)
exponent => float(101)
all junk => all junk => TypeError: Unsupported operand types: string + int
