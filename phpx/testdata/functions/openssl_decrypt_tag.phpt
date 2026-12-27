name: openssl_decrypt takes the GCM tag as a value
description: >
  php's openssl_decrypt takes the authentication tag as an ordinary sixth
  argument, while openssl_encrypt answers it through a by-reference parameter.
  A decrypt call whose tag is an expression such as `$tag ?? ''` must read that
  value and verify the tag, as Laravel's Encrypter does when it decrypts an
  AES-GCM payload. Expected output is php 8.4's.
---
<?php
$key = "0123456789abcdef0123456789abcdef";
$iv = "abcdef012345";
$tag = "";
$sealed = openssl_encrypt("hello world, this is a secret", "aes-256-gcm", $key, OPENSSL_RAW_DATA, $iv, $tag, "", 16);
var_dump(is_string($sealed), strlen($sealed));
var_dump(bin2hex($tag));
var_dump(openssl_decrypt($sealed, "aes-256-gcm", $key, OPENSSL_RAW_DATA, $iv, $tag ?? ''));
var_dump(openssl_decrypt($sealed, "aes-256-gcm", $key, OPENSSL_RAW_DATA, $iv, "0000000000000000"));
$tag = "bad-tag";
var_dump(openssl_decrypt($sealed, "aes-256-gcm", $key, OPENSSL_RAW_DATA, $iv, $tag ?? ''));
---
bool(true)
int(29)
string(32) "cc929da6e6c482f61759921823795a5b"
string(29) "hello world, this is a secret"
bool(false)
bool(false)
