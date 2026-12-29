<?php
class ReflectionException extends Exception {}

class ReflectionAttribute {
    const IS_INSTANCEOF = 2;
    private $name;
    private $args;
    private $file;
    private $class;
    public function __construct($name, $args, $file, $class) {
        $this->name = $name;
        $this->args = $args;
        $this->file = $file;
        $this->class = $class;
    }
    public function getName() { return $this->name; }
    public function getArguments() { return __phpx_attribute_args($this->file, $this->class, $this->args); }
    public function newInstance() { $n = $this->name; return new $n(...$this->getArguments()); }
    public function getTarget() { return 1; }
    public function isRepeated() { return false; }
}

function __phpx_attr_match($pair, $name, $flags) {
    return $name === null || strcasecmp(ltrim($name, '\\'), $pair[0]) === 0
        || ((($flags & 2) !== 0) && is_a($pair[0], ltrim($name, '\\'), true));
}

function __phpx_attributes_of($file, $key, $class, $name, $flags) {
    $out = [];
    if (!is_string($file)) { return $out; }
    foreach (__phpx_attributes($file, $key) as $pair) {
        if (__phpx_attr_match($pair, $name, $flags)) { $out[] = new ReflectionAttribute($pair[0], $pair[1], $file, $class); }
    }
    return $out;
}

function __phpx_param_attributes_of($file, $key, $position, $class, $name, $flags) {
    $out = [];
    if (!is_string($file)) { return $out; }
    foreach (__phpx_param_attributes($file, $key, $position) as $pair) {
        if (__phpx_attr_match($pair, $name, $flags)) { $out[] = new ReflectionAttribute($pair[0], $pair[1], $file, $class); }
    }
    return $out;
}

abstract class ReflectionType {
    abstract public function allowsNull();
    abstract public function __toString();
}

function __phpx_type_split($type, $sep) {
    $out = [];
    $depth = 0;
    $cur = '';
    $len = strlen($type);
    for ($i = 0; $i < $len; $i++) {
        $ch = $type[$i];
        if ($ch === '(') { $depth++; }
        elseif ($ch === ')') { $depth--; }
        if ($ch === $sep && $depth === 0) {
            $out[] = $cur;
            $cur = '';
            continue;
        }
        $cur .= $ch;
    }
    $out[] = $cur;
    return $out;
}

function __phpx_type_member($type) {
    $type = trim($type);
    if (strlen($type) >= 2 && $type[0] === '(' && $type[strlen($type) - 1] === ')') {
        return substr($type, 1, -1);
    }
    return $type;
}

class ReflectionNamedType extends ReflectionType {
    private $type;
    public function __construct($type) { $this->type = $type; }
    public function getName() { return ltrim($this->type, '?'); }
    public function allowsNull() {
        return $this->type[0] === '?' || $this->type === 'mixed' || $this->type === 'null'
            || stripos('|' . $this->type . '|', '|null|') !== false;
    }
    public function isBuiltin() {
        return in_array(strtolower(ltrim($this->type, '?')), ['int', 'float', 'string', 'bool', 'array', 'mixed',
            'void', 'null', 'callable', 'iterable', 'object', 'never', 'false', 'true'], true);
    }
    public function __toString() { return $this->type; }
}
class ReflectionIntersectionType extends ReflectionType {
    private $types;
    public function __construct($type) {
        $this->types = [];
        foreach (__phpx_type_split((string) $type, '&') as $member) {
            $t = trim(__phpx_type_member($member));
            if ($t !== '') { $this->types[] = new ReflectionNamedType($t); }
        }
    }
    public function getTypes() { return $this->types; }
    public function allowsNull() { return false; }
    public function __toString() {
        $out = [];
        foreach ($this->types as $t) { $out[] = (string) $t; }
        return implode('&', $out);
    }
}
class ReflectionUnionType extends ReflectionType {
    private $types;
    public function __construct($type) {
        $this->types = [];
        foreach (__phpx_type_split(ltrim((string) $type, '?'), '|') as $member) {
            $t = trim(__phpx_type_member($member));
            if ($t === '') { continue; }
            if (count(__phpx_type_split($t, '&')) > 1) {
                $this->types[] = new ReflectionIntersectionType($t);
            } else {
                $this->types[] = new ReflectionNamedType($t);
            }
        }
    }
    public function getTypes() { return $this->types; }
    public function allowsNull() {
        foreach ($this->types as $t) {
            if ($t instanceof ReflectionNamedType && strtolower($t->getName()) === 'null') { return true; }
        }
        return false;
    }
    public function __toString() {
        $out = [];
        foreach ($this->types as $t) {
            $out[] = $t instanceof ReflectionIntersectionType ? '(' . $t . ')' : (string) $t;
        }
        return implode('|', $out);
    }
}
function __phpx_type($type) {
    if ($type === null) { return null; }
    $type = (string) $type;
    $clean = ltrim($type, '?');
    if (count(__phpx_type_split($clean, '|')) > 1) { return new ReflectionUnionType($type); }
    if (count(__phpx_type_split(__phpx_type_member($clean), '&')) > 1) {
        return new ReflectionIntersectionType($clean);
    }
    return new ReflectionNamedType($type);
}

class ReflectionParameter {
    public string $name = '';
    private $info;
    private $owner;
    public function __construct($info, $owner = null) {
        // The bindings pass a parameter's description and the owner to report.
        // php's own form names a function or a method and one of its
        // parameters, by name or by position: new ReflectionParameter(['Repo',
        // 'find'], 'id'), or a closure, or a function's name.
        if (!is_array($info) || !isset($info['name'])) {
            $found = self::lookup($info, $owner);
            $info = $found->info;
            $owner = $found->owner;
        }
        $this->info = $info;
        $this->owner = $owner;
        $this->name = $info['name'];
    }
    private static function lookup($function, $parameter) {
        if (is_array($function) && count($function) === 2) {
            $r = new ReflectionMethod($function[0], $function[1]);
        } elseif (is_object($function)) {
            $r = new ReflectionFunction($function);
        } elseif (is_string($function) && strpos($function, '::') === false) {
            $r = new ReflectionFunction($function);
        } else {
            throw new ReflectionException('The parameter specified by its name could not be found');
        }
        foreach ($r->getParameters() as $p) {
            if (is_int($parameter) ? $p->getPosition() === $parameter : strtolower($p->getName()) === strtolower((string) $parameter)) {
                return $p;
            }
        }
        throw new ReflectionException('The parameter specified by its name could not be found');
    }
    public function getName() { return $this->name; }
    public function getPosition() { return $this->info['position']; }
    public function hasType() { return $this->info['type'] !== null; }
    public function getType() { return __phpx_type($this->info['type']); }
    public function allowsNull() { $t = __phpx_type($this->info['type']); return $t === null || $t->allowsNull(); }
    public function isOptional() { return $this->info['hasDefault'] || $this->info['variadic']; }
    public function isDefaultValueAvailable() { return $this->info['hasDefault']; }
    public function getDefaultValue() {
        return __phpx_param_default($this->owner[0], $this->owner[1], $this->info['position']);
    }
    public function getClosureThis() { return null; }
    public function getClosureScopeClass() { return null; }
    public function getDeclaringClass() { return $this->owner[1] === '' ? null : new ReflectionClass($this->owner[0]); }
    public function isVariadic() { return $this->info['variadic']; }
    public function isPassedByReference() { return $this->info['byRef']; }
    public function isPromoted() { return $this->info['promoted']; }
    public function getAttributes($name = null, $flags = 0) {
        $file = $this->owner[3] ?? null;
        $key = $this->owner[0] === '' ? ($this->owner[4] ?? '') : $this->owner[0] . '::' . $this->owner[1];
        return __phpx_param_attributes_of($file, $key, $this->info['position'], $this->owner[0], $name, $flags);
    }
    public function getDeclaringFunction() { return $this->owner[1] === '' ? new ReflectionFunction($this->owner[2]) : new ReflectionMethod($this->owner[0], $this->owner[1]); }
}

abstract class ReflectionFunctionAbstract {
    public string $name = '';
    protected $info;
    public function getName() { return $this->name; }
    public function getShortName() { $p = strrpos($this->name, '\\'); return $p === false ? $this->name : substr($this->name, $p + 1); }
    public function getParameters() {
        $out = [];
        foreach ($this->info['params'] as $p) { $out[] = new ReflectionParameter($p, $this->owner()); }
        return $out;
    }
    public function getNumberOfParameters() { return count($this->info['params']); }
    public function getNumberOfRequiredParameters() {
        $n = 0;
        foreach ($this->info['params'] as $p) { if (!$p['hasDefault'] && !$p['variadic']) { $n++; } }
        return $n;
    }
    public function hasReturnType() { return $this->info['returnType'] !== null; }
    public function hasTentativeReturnType() { return false; }
    public function getTentativeReturnType() { return null; }
    public function getReturnType() { return __phpx_type($this->info['returnType']); }
    public function getDocComment() { return false; }
    public function getAttributes($name = null, $flags = 0) { return []; }
    public function getFileName() { return $this->info['file']; }
    public function getStartLine() { return 0; }
    public function getEndLine() { return 0; }
    public function isDeprecated() { return false; }
    public function getExtension() { return null; }
    public function getExtensionName() { return false; }
    public function getStaticVariables() { return []; }
    public function isVariadic() { foreach ($this->info['params'] as $p) { if ($p['variadic']) { return true; } } return false; }
    public function isInternal() { return false; }
    public function isUserDefined() { return true; }
    public function isGenerator() { return false; }
    public function returnsReference() { return false; }
    abstract protected function owner();
}

class ReflectionMethod extends ReflectionFunctionAbstract {
    const IS_STATIC = 16;
    const IS_PUBLIC = 1;
    const IS_PROTECTED = 2;
    const IS_PRIVATE = 4;
    const IS_ABSTRACT = 64;
    const IS_FINAL = 32;
    public string $class = '';
    // The class the reflection was made for; a static invoke binds late static
    // binding to it, as php does, while $class keeps the declaring class.
    private string $reflect = '';
    public function __construct($objectOrMethod, ?string $method = null) {
        if ($method === null && is_string($objectOrMethod) && strpos($objectOrMethod, '::') !== false) {
            [$objectOrMethod, $method] = explode('::', $objectOrMethod, 2);
        }
        $cls = __phpx_class_info($objectOrMethod);
        if ($cls === false) {
            throw new ReflectionException('Class "' . (is_object($objectOrMethod) ? get_class($objectOrMethod) : $objectOrMethod) . '" does not exist');
        }
        $this->reflect = $cls['name'];
        foreach ($cls['methods'] as $name => $m) {
            if (strtolower($name) === strtolower($method)) {
                $this->info = $m;
                $this->name = $m['name'];
                $this->class = $m['class'];
                return;
            }
        }
        throw new ReflectionException('Method ' . $cls['name'] . '::' . $method . '() does not exist');
    }
    protected function attrClass() { return $this->info['attrClass'] ?? $this->class; }
    protected function owner() { return [$this->attrClass(), $this->name, '', $this->info['file']]; }
    public function getDocComment() { return is_string($this->info['file']) ? __phpx_doc($this->info['file'], $this->attrClass() . '::' . $this->name) : false; }
    public function getAttributes($name = null, $flags = 0) { return __phpx_attributes_of($this->info['file'], $this->attrClass() . '::' . $this->name, $this->class, $name, $flags); }
    public function isPublic() { return $this->info['visibility'] === 'public'; }
    public function isProtected() { return $this->info['visibility'] === 'protected'; }
    public function isPrivate() { return $this->info['visibility'] === 'private'; }
    public function isStatic() { return $this->info['static']; }
    public function isAbstract() { return $this->info['abstract']; }
    public function isFinal() { return false; }
    public function isConstructor() { return strtolower($this->name) === '__construct'; }
    public function isDestructor() { return strtolower($this->name) === '__destruct'; }
    public function getDeclaringClass() { return new ReflectionClass($this->class); }
    public function setAccessible($accessible) {}
    public function getModifiers() {
        $m = $this->info['visibility'] === 'public' ? 1 : ($this->info['visibility'] === 'protected' ? 2 : 4);
        return $m | ($this->info['static'] ? 16 : 0) | ($this->info['abstract'] ? 64 : 0);
    }
    public function invoke($object = null, ...$args) { return $this->invokeArgs($object, $args); }
    public function invokeArgs($object = null, array $args = []) {
        if ($this->info['static'] || $object === null) { return __phpx_reflect_invoke($this->reflect, $this->name, $args); }
        return __phpx_reflect_invoke($object, $this->name, $args);
    }
    public function getClosure($object = null) {
        $self = $this;
        // A static method's closure binds the declaring class, where invoke()
        // binds late static binding to the class the reflection was made for.
        if ($this->info['static']) {
            return function (...$args) use ($self) { return call_user_func_array([$self->class, $self->name], $args); };
        }
        return function (...$args) use ($self, $object) { return $self->invokeArgs($object, $args); };
    }
}

class ReflectionFunction extends ReflectionFunctionAbstract {
    private $callable;
    public function __construct($function) {
        $this->callable = $function;
        $info = __phpx_func_info($function);
        if ($info === false) {
            throw new ReflectionException('Function ' . (is_string($function) ? $function : 'closure:' . get_debug_type($function)) . '() does not exist');
        }
        $this->info = $info;
        $this->name = $info['name'];
    }
    protected function owner() { return ['', '', $this->callable, $this->info['file'], $this->name]; }
    public function invoke(...$args) { return call_user_func_array($this->callable, $args); }
    public function invokeArgs(array $args = []) { return call_user_func_array($this->callable, $args); }
    public function isClosure() { return $this->callable instanceof Closure; }
    public function isAnonymous() { return str_starts_with($this->name, '{closure'); }
    public function isStatic() { return false; }
    public function getClosureThis() { return $this->info['closureThis'] ?? null; }
    public function getClosureCalledClass() { $c = $this->info['closureScope'] ?? null; return $c === null ? null : new ReflectionClass($c); }
    public function getClosureScopeClass() { $c = $this->info['closureScope'] ?? null; return $c === null ? null : new ReflectionClass($c); }
    public function getClosure() { return $this->callable; }
    public function getClosureUsedVariables() { return __phpx_closure_uses($this->callable); }
    public function getStaticVariables() { return __phpx_closure_uses($this->callable); }
}

class ReflectionProperty {
    const IS_STATIC = 16;
    const IS_READONLY = 128;
    const IS_PUBLIC = 1;
    const IS_PROTECTED = 2;
    const IS_PRIVATE = 4;
    public string $name = '';
    public string $class = '';
    private $info;
    public function __construct($class, string $property) {
        $cls = __phpx_class_info($class);
        if (is_object($class) && ($cls === false || !isset($cls['props'][$property])) && array_key_exists($property, get_object_vars($class))) {
            // A property the object grew at run time is public, untyped and undeclared.
            $this->info = ['class' => get_class($class), 'visibility' => 'public', 'static' => false, 'readonly' => false,
                'type' => null, 'hasDefault' => false, 'promoted' => false, 'dynamic' => true];
            $this->name = $property;
            $this->class = get_class($class);
            return;
        }
        if ($cls === false || !isset($cls['props'][$property])) {
            throw new ReflectionException('Property ' . (is_object($class) ? get_class($class) : $class) . '::$' . $property . ' does not exist');
        }
        $this->info = $cls['props'][$property];
        $this->name = $property;
        $this->class = $this->info['class'];
        $owner = __phpx_class_info($this->class);
        $this->file = $owner === false ? false : $owner['file'];
    }
    private $file = false;
    public function getName() { return $this->name; }
    public function isPublic() { return $this->info['visibility'] === 'public'; }
    public function isProtected() { return $this->info['visibility'] === 'protected'; }
    public function isPrivate() { return $this->info['visibility'] === 'private'; }
    public function isStatic() { return $this->info['static']; }
    public function isReadOnly() { return $this->info['readonly']; }
    // A property can be declared final since php 8.4; the parser keeps no such
    // flag, so the declared properties answer false.
    public function isFinal() { return false; }
    // Property hooks are a php 8.4 feature the parser does not write; a
    // reflected property has none.
    public function hasHooks() { return false; }
    public function getHooks() { return []; }
    public function isPromoted() { return false; }
    public function isDefault() { return !isset($this->info['dynamic']); }
    public function isVirtual() { return false; }
    public function hasType() { return $this->info['type'] !== null; }
    public function getType() { return __phpx_type($this->info['type']); }
    public function hasDefaultValue() { return $this->info['hasDefault']; }
    public function getDeclaringClass() { return new ReflectionClass($this->class); }
    public function getDocComment() { return is_string($this->file) ? __phpx_doc($this->file, $this->class . '::$' . $this->name) : false; }
    public function getDefaultValue() { return __phpx_prop_default($this->class, $this->name); }
    public function getAttributes($name = null, $flags = 0) { return __phpx_attributes_of($this->file, $this->class . '::$' . $this->name, $this->class, $name, $flags); }
    public function setAccessible($accessible) {}
    public function getValue($object = null) {
        if ($this->info['static']) { return __phpx_static_prop($this->class, $this->name); }
        return __phpx_prop_get($object, $this->name);
    }
    public function setValue($objectOrValue = null, $value = null) {
        if ($this->info['static']) { __phpx_static_prop($this->class, $this->name, $value ?? $objectOrValue, true); return; }
        __phpx_prop_set($objectOrValue, $this->name, $value);
    }
    // The raw accessors skip a property hook; the fork's primitives write the backing slot already.
    public function getRawValue($object) { return __phpx_prop_get($object, $this->name); }
    public function setRawValue($object, $value) { __phpx_prop_set($object, $this->name, $value); }
    public function setRawValueWithoutLazyInitialization($object, $value) { __phpx_prop_set($object, $this->name, $value); }
    public function isInitialized($object = null) { return __phpx_prop_isset($object, $this->name); }
}

class ReflectionClassConstant {
    const IS_PUBLIC = 1;
    const IS_PROTECTED = 2;
    const IS_PRIVATE = 4;
    const IS_FINAL = 32;
    public string $name = '';
    public string $class = '';
    protected $info;
    public function __construct($class, $constant) {
        $info = __phpx_class_info($class);
        if ($info === false) {
            throw new ReflectionException('Class "' . $class . '" does not exist');
        }
        foreach ($info['consts'] as $n => $meta) {
            if (strtolower($n) === strtolower($constant)) {
                $this->info = is_array($meta) ? $meta : ['name' => $n, 'class' => $info['name'], 'visibility' => 'public'];
                $this->name = $n;
                $this->class = $this->info['class'] ?? $info['name'];
                return;
            }
        }
        throw new ReflectionException('Constant ' . $class . '::' . $constant . ' does not exist');
    }
    public function getName() { return $this->name; }
    public function getValue() { return constant($this->class . '::' . $this->name); }
    public function isPublic() { return ($this->info['visibility'] ?? 'public') === 'public'; }
    public function isProtected() { return ($this->info['visibility'] ?? 'public') === 'protected'; }
    public function isPrivate() { return ($this->info['visibility'] ?? 'public') === 'private'; }
    public function isFinal() { return !empty($this->info['final']); }
    public function getModifiers() {
        $mod = $this->isPublic() ? self::IS_PUBLIC : ($this->isProtected() ? self::IS_PROTECTED : self::IS_PRIVATE);
        return $this->isFinal() ? ($mod | self::IS_FINAL) : $mod;
    }
    public function getDeclaringClass() { return new ReflectionClass($this->class); }
    public function getDocComment() { return is_string($this->info['file'] ?? null) ? __phpx_doc($this->info['file'], $this->class . '::' . $this->name) : false; }
    public function getAttributes($name = null, $flags = 0) { return __phpx_attributes_of($this->info['file'] ?? false, $this->class . '::' . $this->name, $this->class, $name, $flags); }
    public function __toString() { return 'Constant ' . $this->class . '::' . $this->name; }
}

class ReflectionClass {
    const IS_IMPLICIT_ABSTRACT = 16;
    const IS_EXPLICIT_ABSTRACT = 64;
    const IS_FINAL = 32;
    public string $name = '';
    protected $info;
    public function __construct($objectOrClass) {
        $info = __phpx_class_info($objectOrClass);
        if ($info === false) {
            throw new ReflectionException('Class "' . (is_object($objectOrClass) ? get_class($objectOrClass) : $objectOrClass) . '" does not exist');
        }
        $this->info = $info;
        $this->name = $info['name'];
    }
    public function getName() { return $this->name; }
    public function getShortName() { return $this->info['short']; }
    public function getNamespaceName() { return $this->info['namespace']; }
    public function inNamespace() { return $this->info['namespace'] !== ''; }
    public function isAbstract() { return $this->info['abstract'] && !$this->info['interface']; }
    public function isFinal() { return $this->info['final']; }
    public function isReadOnly() { return $this->info['readonly'] ?? false; }
    public function isInterface() { return $this->info['interface']; }
    public function isTrait() { return $this->info['trait'] ?? false; }
    // An enum is the final class the parser writes for it, implementing the
    // engine's UnitEnum and, when backed, BackedEnum.
    public function isEnum() {
        foreach ($this->info['interfaces'] as $name) {
            $name = strtolower(ltrim($name, '\\'));
            if ($name === 'unitenum' || $name === 'backedenum') {
                return true;
            }
        }
        return false;
    }
    public function isAnonymous() { return strpos($this->name, 'class@anonymous') === 0; }
    public function isInternal() { return $this->info['internal'] ?? false; }
    public function isUserDefined() { return !($this->info['internal'] ?? false); }
    public function isInstantiable() {
        if ($this->info['interface'] || $this->info['abstract']) { return false; }
        foreach ($this->info['methods'] as $m) {
            if (strtolower($m['name']) === '__construct') { return $m['visibility'] === 'public'; }
        }
        return true;
    }
    public function isCloneable() { return $this->isInstantiable(); }
    // php 8.4 answers true only for an object its lazy-object syntax left
    // uninitialised; this runtime builds none, so every object answers false.
    public function isUninitializedLazyObject($object) { return false; }
    public function isInstance($object) { return $object instanceof $this->name; }
    public function isSubclassOf($class) {
        $class = $class instanceof ReflectionClass ? $class->getName() : ltrim($class, '\\');
        if (strtolower($class) === strtolower($this->name)) { return false; }
        return is_a($this->name, $class, true);
    }
    public function implementsInterface($interface) {
        $interface = $interface instanceof ReflectionClass ? $interface->getName() : ltrim($interface, '\\');
        foreach ($this->info['interfaces'] as $i) { if (strtolower($i) === strtolower($interface)) { return true; } }
        return false;
    }
    public function getFileName() { return $this->info['file']; }
    public function getStartLine() { return 0; }
    public function getEndLine() { return 0; }
    public function getExtension() { return null; }
    public function getExtensionName() { return false; }
    public function isIterable() { return $this->implementsInterface('Traversable'); }
    public function isIterateable() { return $this->isIterable(); }
    public function getDocComment() { return is_string($this->info['file']) ? __phpx_doc($this->info['file'], $this->name) : false; }
    public function getAttributes($name = null, $flags = 0) { return __phpx_attributes_of($this->info['file'], $this->name, $this->name, $name, $flags); }
    public function getParentClass() { return $this->info['parent'] === null ? false : new ReflectionClass($this->info['parent']); }
    public function getInterfaceNames() { return $this->info['interfaces']; }
    public function getInterfaces() {
        $out = [];
        foreach ($this->info['interfaces'] as $i) { $out[$i] = new ReflectionClass($i); }
        return $out;
    }
    public function getTraitNames() { return $this->info['traits'] ?? []; }
    public function getTraits() {
        $out = [];
        foreach ($this->getTraitNames() as $t) { $out[$t] = new ReflectionClass($t); }
        return $out;
    }
    public function hasMethod(string $name) {
        foreach ($this->info['methods'] as $m) { if (strtolower($m['name']) === strtolower($name)) { return true; } }
        return false;
    }
    public function getMethod(string $name) { return new ReflectionMethod($this->name, $name); }
    public function getMethods($filter = null) {
        $out = [];
        foreach ($this->info['methods'] as $m) {
            $r = new ReflectionMethod($this->name, $m['name']);
            if ($filter === null || ($r->getModifiers() & $filter) !== 0) { $out[] = $r; }
        }
        return $out;
    }
    public function getConstructor() { return $this->hasMethod('__construct') ? new ReflectionMethod($this->name, '__construct') : null; }
    public function hasProperty(string $name) { return isset($this->info['props'][$name]); }
    public function getProperty(string $name) { return new ReflectionProperty($this->name, $name); }
    public function getProperties($filter = null) {
        $out = [];
        foreach ($this->info['props'] as $n => $p) {
            $vis = $p['visibility'] === 'public' ? 1 : ($p['visibility'] === 'protected' ? 2 : 4);
            if ($filter === null || (($vis | ($p['static'] ? 16 : 0)) & $filter) !== 0) { $out[] = new ReflectionProperty($this->name, $n); }
        }
        return $out;
    }
    public function getDefaultProperties() {
        // php lists the static properties first, then the instance ones, and
        // an untyped property with no default answers null where a typed one
        // without a default is left out.
        $out = [];
        foreach ([true, false] as $isStatic) {
            foreach ($this->info['props'] as $n => $p) {
                if (($p['static'] === true) !== $isStatic) { continue; }
                if (!empty($p['hasDefault'])) {
                    $out[$n] = __phpx_prop_default($this->name, $n);
                } elseif ($p['type'] === null && empty($p['readonly'])) {
                    $out[$n] = null;
                }
            }
        }
        return $out;
    }
    public function getStaticPropertyValue(string $name, $default = null) { return __phpx_static_prop($this->name, $name); }
    public function setStaticPropertyValue(string $name, $value) { __phpx_static_prop($this->name, $name, $value, true); }
    public function hasConstant(string $name) { return isset($this->info['consts'][$name]); }
    public function getConstants($filter = null) {
        $out = [];
        foreach ($this->info['consts'] as $n => $_) { $out[$n] = constant($this->name . '::' . $n); }
        return $out;
    }
    public function getConstant(string $name) { return isset($this->info['consts'][$name]) ? constant($this->name . '::' . $name) : false; }
    public function getReflectionConstants($filter = null) {
        $out = [];
        foreach ($this->info['consts'] as $n => $_) {
            $r = new ReflectionClassConstant($this->name, $n);
            if ($filter === null || ($r->getModifiers() & $filter) !== 0) { $out[] = $r; }
        }
        return $out;
    }
    public function newInstance(...$args) { $n = $this->name; return new $n(...$args); }
    public function newInstanceArgs(array $args = []) { $n = $this->name; return new $n(...$args); }
    public function newInstanceWithoutConstructor() { return __phpx_new_noctor($this->name); }
    public function getModifiers() { return 0; }
    // php 8.4 initialises a lazy object on its first use. The fork holds no
    // uninitialised state, so the factory or initializer runs here and the
    // object answers as php's proxy would after that first use.
    public function newLazyGhost(callable $initializer, int $options = 0) {
        $object = $this->newInstanceWithoutConstructor();
        __phpx_call($initializer, $object);
        return $object;
    }
    public function newLazyProxy(callable $factory, int $options = 0) {
        $object = $factory();
        if (!is_object($object) || !($object instanceof $this->name)) {
            throw new ReflectionException('The real instance class ' . (is_object($object) ? get_class($object) : gettype($object)) . ' is not the same as ' . $this->name);
        }
        return $object;
    }
    public function initializeLazyObject($object) { return $object; }
}

class ReflectionObject extends ReflectionClass {}
