name: a class_alias name in a typed parameter
description: >
  class_alias() gives a declared class a second name, and php accepts an
  instance of the original wherever a parameter names the alias. hoa/compiler
  does exactly this: it aliases Hoa\Compiler\Llk\Rule\Rule to
  Hoa\Compiler\Llk\Rule and types Parser::_parse() with the short name, so
  akaunting's search-string compiler refused every rule until the parameter
  check resolved the alias to the declaration. The expected output is what
  php prints for this source.
---
<?php

class Rule
{
    public function name()
    {
        return 'rule';
    }
}

class Concatenation extends Rule
{
}

var_dump(class_alias('Rule', 'LegacyRule'));

function describe(LegacyRule $rule)
{
    return get_class($rule);
}

echo describe(new Concatenation()), "\n";
echo (new Concatenation())->name(), "\n";
?>
---
bool(true)
Concatenation
rule
