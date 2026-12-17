name: compact
description: >
  Test that compact collects defined names from the current execution scope.
---
<?php
$title = "Dashboard";
$body = array("jobs" => 3);
$vars = compact("title", "body", "missing");

echo $vars['title'] . ":" . $vars['body']['jobs'];
if (!isset($vars['missing'])) echo ":missing-omitted";

function collect($name) {
	$local = "inside";
	return compact("name", "local", "title");
}

$locals = collect("worker");
echo "|" . $locals['name'] . ":" . $locals['local'];
if (!isset($locals['title'])) echo ":global-omitted";
echo "\n";

// The result keeps the order the call names and takes a write and an append.
$ordered = compact("body", "title");
foreach ($ordered as $key => $value) {
	echo $key;
}
$ordered[] = "extra";
$ordered["title"] = "Board";
echo "|", $ordered[0], ":", $ordered["title"], ":", count($ordered);
?>
---
Dashboard:3:missing-omitted|worker:inside:global-omitted
bodytitle|extra:Board:3
