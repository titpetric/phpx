---
name: a static call lets the autoloader alias a name a host constructor also holds
description: >
  The host has a constructor named Mail with no php class behind it, so a
  static call to Mail must not stop at that constructor: the autoloader runs,
  class_alias() binds the name to the script class, and the call reaches it.
  Expected output is php 8.4's.
---
<?php
class MailTarget { public static function hi() { return "hi"; } }
spl_autoload_register(function (string $class): void {
    if ($class === 'Mail') {
        class_alias(MailTarget::class, 'Mail');
    }
});
echo Mail::hi(), "\n";
var_dump(class_exists('Mail'));
---
hi
bool(true)
