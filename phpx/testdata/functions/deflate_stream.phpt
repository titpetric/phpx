name: the incremental zlib API streams a body chunk by chunk
description: >
  php's deflate_init and deflate_add stream a compressed body one chunk at a
  time, and inflate_init and inflate_add read one back. ZipStream, behind
  PhpSpreadsheet's XLSX writer, compresses each chunk with NO_FLUSH and closes
  the entry with FINISH, so the one-shot gz* calls cannot take its place.
  The context is an instance of the DeflateContext and InflateContext classes,
  because the library declares its own return type as `?DeflateContext`. The
  expected section is what php 8.4 printed; the compressed bytes differ
  between zlib and Go, which is why the fixture decompresses what it wrote
  instead of comparing the bytes.
---
<?php
function compress_chunks(): ?DeflateContext {
    return deflate_init(ZLIB_ENCODING_RAW, ['level' => 6]);
}
echo ZLIB_ENCODING_RAW, " ", ZLIB_ENCODING_DEFLATE, " ", ZLIB_ENCODING_GZIP, "\n";
echo ZLIB_NO_FLUSH, " ", ZLIB_SYNC_FLUSH, " ", ZLIB_FINISH, "\n";

$ctx = compress_chunks();
var_dump($ctx !== false);
$out = deflate_add($ctx, "hello ", ZLIB_NO_FLUSH);
$out .= deflate_add($ctx, "world", ZLIB_FINISH);
var_dump(gzinflate($out));

$raw = gzdeflate("hello world", 6);
$i = inflate_init(ZLIB_ENCODING_RAW);
var_dump(inflate_add($i, $raw, ZLIB_FINISH));

$z = gzcompress("zlib round trip");
$zi = inflate_init(ZLIB_ENCODING_DEFLATE);
var_dump(inflate_add($zi, $z, ZLIB_FINISH));

$g = gzencode("gzip round trip");
$gi = inflate_init(ZLIB_ENCODING_GZIP);
var_dump(inflate_add($gi, $g, ZLIB_FINISH));

$c2 = deflate_init(ZLIB_ENCODING_RAW);
var_dump(strlen(deflate_add($c2, "quiet", ZLIB_NO_FLUSH)));
var_dump(gzinflate(deflate_add($c2, "", ZLIB_FINISH)));
---
-15 15 31
0 2 4
bool(true)
string(11) "hello world"
string(11) "hello world"
string(15) "zlib round trip"
string(15) "gzip round trip"
int(0)
string(5) "quiet"
