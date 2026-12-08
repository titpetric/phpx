<?php
// A stream filter class extends php_user_filter, which the engine declares.
// The base carries php's three properties and a filter() a subclass may
// narrow with a return type.
class Upper extends php_user_filter
{
    public function filter($in, $out, &$consumed, bool $closing): int
    {
        $consumed += 0;
        return PSFS_PASS_ON;
    }
}
$f = new Upper;
var_dump($f instanceof php_user_filter);
var_dump($f->filtername, $f->params, $f->stream);
var_dump(class_exists('php_user_filter'));
var_dump(get_parent_class($f));
$g = new php_user_filter;
var_dump(get_class($g));
var_dump($g->params);
var_dump(PSFS_PASS_ON, PSFS_FEED_ME, PSFS_ERR_FATAL);
