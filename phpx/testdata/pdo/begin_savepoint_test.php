<?php
$path = tempnam(sys_get_temp_dir(), 'phpx_pdo_');
$pdo = new PDO('sqlite:' . $path);
$pdo->setAttribute(PDO::ATTR_ERRMODE, PDO::ERRMODE_EXCEPTION);
$pdo->exec('CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT)');
$pdo->exec('BEGIN DEFERRED TRANSACTION');
var_dump($pdo->inTransaction());
$pdo->exec("INSERT INTO t (name) VALUES ('outer')");
$pdo->exec('SAVEPOINT inner');
$pdo->exec("INSERT INTO t (name) VALUES ('discarded')");
$pdo->exec('ROLLBACK TO SAVEPOINT inner');
var_dump($pdo->inTransaction());
$pdo->exec("INSERT INTO t (name) VALUES ('kept')");
$pdo->exec('ROLLBACK TO inner');
var_dump($pdo->inTransaction());
$pdo->exec('ROLLBACK');
var_dump($pdo->inTransaction());
var_dump($pdo->query('SELECT name FROM t ORDER BY id')->fetchAll(PDO::FETCH_COLUMN));
unlink($path);
