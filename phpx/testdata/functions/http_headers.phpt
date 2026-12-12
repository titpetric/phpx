name: the last response headers are a pair PHP 8.4 added
description: >
  http_get_last_response_headers() and http_clear_last_response_headers()
  replaced the $http_response_header local. Dompdf's Helpers::getFileContent
  calls both before it reads a file, so akaunting's PDF route stopped on the
  missing functions once stream_context_create() was bound. A runtime that
  fetches no http stream has no last response, and php answers null before
  one. The expected output is what php prints for this source.
---
<?php
var_dump(function_exists('http_get_last_response_headers'), function_exists('http_clear_last_response_headers'));
var_dump(http_get_last_response_headers());
var_dump(http_clear_last_response_headers());
---
bool(true)
bool(true)
NULL
NULL
