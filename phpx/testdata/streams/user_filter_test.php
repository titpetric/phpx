<?php
// A user filter answers filter() for every write through the stream it is
// appended to. php constructs no constructor, calls onCreate() and onClose(),
// sets filtername, params and stream, and hands each write over as a bucket the
// filter may read and pass on.
class Capture extends php_user_filter
{
    public static array $seen = [];

    public function onCreate(): bool
    {
        self::$seen[] = 'create ' . $this->filtername . ' ' . json_encode($this->params);
        return true;
    }

    public function onClose(): void
    {
        self::$seen[] = 'close';
    }

    public function filter($in, $out, &$consumed, bool $closing): int
    {
        self::$seen[] = 'filter ' . ($closing ? 'closing' : 'open') . ' stream=' . get_resource_type($this->stream);
        while ($bucket = stream_bucket_make_writeable($in)) {
            self::$seen[] = 'bucket ' . get_resource_type($bucket->bucket) . ' ' . $bucket->datalen;
            self::$seen[] = $bucket->data;
            $consumed += $bucket->datalen;
            stream_bucket_append($out, $bucket);
        }
        return PSFS_PASS_ON;
    }
}

var_dump(stream_filter_register('capture', 'Capture'));
$h = fopen('php://memory', 'w+b');
$f = stream_filter_append($h, 'capture', STREAM_FILTER_WRITE, ['tag' => 'x']);
var_dump(is_resource($f), get_resource_type($f));
var_dump(fwrite($h, "one\n"));
var_dump(fwrite($h, "two\n"));
var_dump(stream_filter_remove($f));
rewind($h);
var_dump(stream_get_contents($h));
fclose($h);
print_r(Capture::$seen);
