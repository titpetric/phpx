<?php
preg_match('~^a(*MARK:x)$~', 'a', $m); print_r($m);
preg_match('~^a(*:short)$~', 'a', $m); print_r($m);
preg_match('~^(?<n>a)(*MARK:y)$~', 'a', $m); print_r($m);
preg_match('~^(?|/user/([^/]+)/([0-9]+)(*MARK:a)|/user/([0-9]+)(*MARK:b)|/user/([^/]+)(*MARK:c))$~', '/user/12345', $m); print_r($m);
preg_match('~^(?|/user/([^/]+)/([0-9]+)(*MARK:a)|/user/([0-9]+)(*MARK:b)|/user/([^/]+)(*MARK:c))$~', '/user/rdlowrey/1234', $m); print_r($m);
preg_match('~a(*MARK:x)|b~', 'b', $m); print_r($m);
preg_match_all('~a(*MARK:x)~', 'aa', $m); print_r($m);
preg_match_all('~a(*MARK:x)|b~', 'ab', $m); print_r($m);
preg_match_all('~a(*MARK:x)~', 'aa', $m, PREG_SET_ORDER); print_r($m);
