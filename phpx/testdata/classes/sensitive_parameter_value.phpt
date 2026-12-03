name: SensitiveParameterValue holds the value a parameter attribute redacted
description: >
  A function whose parameter carries the SensitiveParameter attribute hands
  its caller a SensitiveParameterValue, and getValue reads the argument back.
  The class exists for the parameter redaction the attribute asks for; the
  value it wraps is what the function received.
---
<?php
$v = new SensitiveParameterValue("secret");
var_dump($v->getValue());
var_dump($v instanceof SensitiveParameterValue);
var_dump(get_class($v));
echo (new ReflectionClass($v))->getName(), "\n";
---
string(6) "secret"
bool(true)
string(23) "SensitiveParameterValue"
SensitiveParameterValue
