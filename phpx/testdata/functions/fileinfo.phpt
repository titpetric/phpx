---
name: finfo names a body the way php's fileinfo extension does
description: >
  symfony/mime's guesser, which Laravel's UploadedFile::getMimeType() reaches,
  builds a finfo with FILEINFO_MIME_TYPE and asks it for a path. The fixture
  settles the class, the functions, the flags and both call forms: buffer() over
  a body and file() over a written file, the object's flags and a call's own.
  The type comes from Go's sniff plus the signatures it does not name, and the
  charset follows php's us-ascii, utf-8 and binary. The expected section is what
  php 8.4 printed.
---
<?php
var_dump(extension_loaded('fileinfo'));
var_dump(FILEINFO_NONE, FILEINFO_MIME_TYPE, FILEINFO_MIME_ENCODING, FILEINFO_MIME);
$f = new finfo(FILEINFO_MIME_TYPE);
var_dump($f instanceof finfo, get_class($f));
$png = base64_decode('iVBORw0KGgoAAAANSUhEUgAAAAIAAAADCAIAAAA2iEnWAAAACXBIWXMAAA7EAAAOxAGVKw4bAAAAC0lEQVQImWNgwAIAABUAAbJuDnMAAAAASUVORK5CYII=');
foreach ([
    'empty' => '',
    'ascii' => "hello world\n",
    'utf8' => "héllo wörld\n",
    'php' => '<?php echo 1;',
    'pdf' => "%PDF-1.4\n",
    'png' => $png,
] as $name => $data) {
    echo $name, ': ', (new finfo(FILEINFO_MIME_TYPE))->buffer($data), ' | ',
        (new finfo(FILEINFO_MIME))->buffer($data), ' | ',
        (new finfo(FILEINFO_MIME_ENCODING))->buffer($data), ' | ',
        (new finfo(FILEINFO_NONE))->buffer($data), "\n";
}
var_dump($f->file('fileinfo_support.txt'));
var_dump($f->file('fileinfo_support.txt', FILEINFO_NONE));
var_dump(mime_content_type('fileinfo_support.txt'));
var_dump(finfo_buffer($f, 'aaa'));
$g = finfo_open(FILEINFO_NONE);
var_dump($g->buffer('aaa'));
$g->set_flags(FILEINFO_MIME_TYPE);
var_dump($g->buffer('aaa'));
---
bool(true)
int(0)
int(16)
int(1024)
int(1040)
bool(true)
string(5) "finfo"
empty: application/x-empty | application/x-empty; charset=binary | binary | empty
ascii: text/plain | text/plain; charset=us-ascii | us-ascii | ASCII text
utf8: text/plain | text/plain; charset=utf-8 | utf-8 | Unicode text, UTF-8 text
php: text/x-php | text/x-php; charset=us-ascii | us-ascii | PHP script, ASCII text, with no line terminators
pdf: application/pdf | application/pdf; charset=us-ascii | us-ascii | PDF document, version 1.4
png: image/png | image/png; charset=binary | binary | PNG image data, 2 x 3, 8-bit/color RGB, non-interlaced
string(10) "text/plain"
string(10) "text/plain"
string(10) "text/plain"
string(10) "text/plain"
string(36) "ASCII text, with no line terminators"
string(10) "text/plain"
