---
name: PDO reports its three driver extensions and PHP 8.4's Pdo driver classes
description: >
  pdo_mysql, pdo_pgsql and pdo_sqlite report loaded beside PDO, and the
  Pdo\Mysql, Pdo\Pgsql and Pdo\Sqlite classes php 8.4 adds exist with their
  driver constants and inherited PDO constants. Expected output is php 8.4's.
---
<?php
foreach (['pdo_mysql', 'pdo_pgsql', 'pdo_sqlite'] as $ext) {
    var_dump($ext, extension_loaded($ext));
}
var_dump(class_exists('Pdo\\Mysql'), class_exists('Pdo\\Pgsql'), class_exists('Pdo\\Sqlite'));
var_dump(Pdo\Mysql::ATTR_SSL_CA, Pdo\Pgsql::ATTR_DISABLE_PREPARES, Pdo\Sqlite::ATTR_OPEN_FLAGS);
var_dump(Pdo\Mysql::ATTR_ERRMODE, Pdo\Mysql::PARAM_STR);
---
string(9) "pdo_mysql"
bool(true)
string(9) "pdo_pgsql"
bool(true)
string(10) "pdo_sqlite"
bool(true)
bool(true)
bool(true)
bool(true)
int(1009)
int(1000)
int(1000)
int(3)
int(2)
