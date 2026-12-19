name: a case that falls through reaches default where the source wrote it
description: >
  php treats every case and default label as a position in source order. An
  empty case falls through into the label written next, which is the default
  body when the source put it there, and a switch with no matching case starts
  at default and falls through the cases written after it. A default written
  before a case must not catch that case. Expected output is php 8.4's.
---
<?php
function label($x) {
    switch ($x) {
        case 'daily':
        default:
            return 'daily-default';
    }
}
function labels($x) {
    switch ($x) {
        case 'a':
        case 'b':
        default:
            return 'abd';
    }
}
function middle($x) {
    switch ($x) {
        case 'a':
        default:
            $r = 'ad';
            break;
        case 'b':
            $r = 'b';
            break;
    }
    return $r;
}
function after($x) {
    switch ($x) {
        case 'yearly':
            return 'yearly';
        default:
            return 'default';
        case 'daily':
            return 'daily';
    }
}
foreach (['daily', 'weekly'] as $x) { echo 'label:', label($x), "\n"; }
foreach (['a', 'b', 'c'] as $x) { echo 'labels:', labels($x), "\n"; }
foreach (['a', 'b', 'c'] as $x) { echo 'middle:', middle($x), "\n"; }
foreach (['daily', 'yearly', 'other'] as $x) { echo 'after:', after($x), "\n"; }
---
label:daily-default
label:daily-default
labels:abd
labels:abd
labels:abd
middle:ad
middle:b
middle:ad
after:daily
after:yearly
after:default
