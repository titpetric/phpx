name: a Go binding error answers to the Error class
description: >
  A Go binding's returned error has no PHP class of its own. The fork names it
  php's Error, which get_class reports instead of the internal Go type name.
  php itself has no such value, so the php runner skips the fixture.
runner:
  php: false
---
<?php
try {
	$storage = new Storage;
	$storage->get("missing");
} catch (Exception $e) {
	echo get_class($e), "\n";
}
?>
---
Error
