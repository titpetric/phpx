<?php
// php_user_filter is the base a user stream filter extends. A filter class
// declares filter(); stream_filter_append hands the instance its name, params
// and stream through the properties below. php declares no return type on the
// base method, so a subclass may add one.
class php_user_filter {
    public string $filtername = '';
    public mixed $params = '';
    public $stream = null;
    public function filter($in, $out, &$consumed, bool $closing) { return 0; }
}
