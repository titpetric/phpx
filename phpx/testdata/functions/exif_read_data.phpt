name: exif_read_data reads JPEG orientation and file facts
description: >
  exif_read_data() parses a JPEG's EXIF APP1 IFD0 tags, reports the file's type
  and dimensions under COMPUTED, and answers false for a file it cannot read.
  Expected output is php 8.4's.
---
<?php
var_dump(function_exists('exif_read_data'));
$file = "sample-exif.jpg";
file_put_contents($file, base64_decode("/9j/4QAiRXhpZgAASUkqAAgAAAABABIBAwABAAAABgAAAAAAAAD/4AAQSkZJRgABAQEAYABgAAD//gA7Q1JFQVRPUjogZ2QtanBlZyB2MS4wICh1c2luZyBJSkcgSlBFRyB2NjIpLCBxdWFsaXR5ID0gOTAK/9sAQwADAgIDAgIDAwMDBAMDBAUIBQUEBAUKBwcGCAwKDAwLCgsLDQ4SEA0OEQ4LCxAWEBETFBUVFQwPFxgWFBgSFBUU/9sAQwEDBAQFBAUJBQUJFA0LDRQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQU/8AAEQgAAgAEAwERAAIRAQMRAf/EAB8AAAEFAQEBAQEBAAAAAAAAAAABAgMEBQYHCAkKC//EALUQAAIBAwMCBAMFBQQEAAABfQECAwAEEQUSITFBBhNRYQcicRQygZGhCCNCscEVUtHwJDNicoIJChYXGBkaJSYnKCkqNDU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6g4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2drh4uPk5ebn6Onq8fLz9PX29/j5+v/EAB8BAAMBAQEBAQEBAQEAAAAAAAABAgMEBQYHCAkKC//EALURAAIBAgQEAwQHBQQEAAECdwABAgMRBAUhMQYSQVEHYXETIjKBCBRCkaGxwQkjM1LwFWJy0QoWJDThJfEXGBkaJicoKSo1Njc4OTpDREVGR0hJSlNUVVZXWFlaY2RlZmdoaWpzdHV2d3h5eoKDhIWGh4iJipKTlJWWl5iZmqKjpKWmp6ipqrKztLW2t7i5usLDxMXGx8jJytLT1NXW19jZ2uLj5OXm5+jp6vLz9PX29/j5+v/aAAwDAQACEQMRAD8A+XK/Kj+/T//Z"));
$data = @exif_read_data($file);
var_dump(is_array($data));
var_dump($data['Orientation'] ?? null, $data['FileType'] ?? null, $data['MimeType'] ?? null);
var_dump($data['COMPUTED']['Width'] ?? null, $data['COMPUTED']['Height'] ?? null, $data['COMPUTED']['html'] ?? null);
unlink($file);
var_dump(@exif_read_data("missing-exif.jpg"));
---
bool(true)
bool(true)
int(6)
int(2)
string(10) "image/jpeg"
int(4)
int(2)
string(20) "width="4" height="2""
bool(false)
