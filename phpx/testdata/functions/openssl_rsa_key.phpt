name: openssl RSA key generation, details, signing and raw operations
description: >
  openssl_pkey_new builds an RSA key, openssl_pkey_export writes its PEM,
  openssl_pkey_get_details answers the public key and raw rsa members,
  openssl_sign/openssl_verify settle PKCS#1 v1.5, and the raw
  public/private operations with OPENSSL_NO_PADDING match php's fixed length.
---
<?php
$key = openssl_pkey_new(['private_key_bits' => 2048, 'private_key_type' => OPENSSL_KEYTYPE_RSA]);
openssl_pkey_export($key, $pem);
$details = openssl_pkey_get_details($key);
echo $details['bits'], ' ', $details['type'], ' ', strlen($details['rsa']['n']), ' ', bin2hex($details['rsa']['e']), "\n";
openssl_sign('hello', $sig, $pem, OPENSSL_ALGO_SHA256);
echo openssl_verify('hello', $sig, $details['key'], OPENSSL_ALGO_SHA256), ' ', openssl_verify('other', $sig, $details['key'], OPENSSL_ALGO_SHA256), "\n";
$input = str_repeat("\0", 255) . "\x02";
$out = '';
openssl_public_encrypt($input, $out, $details['key'], OPENSSL_NO_PADDING);
$dec = '';
openssl_private_decrypt($out, $dec, $pem, OPENSSL_NO_PADDING);
echo strlen($out), ' ', strlen($dec), ' ', bin2hex(substr($dec, -1)), "\n";
---
2048 0 256 010001
1 0
256 256 02
