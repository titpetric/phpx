name: a resource prints as php prints one
description: >
  php prints a resource three ways: var_dump names its id and type,
  print_r names the id, and var_export renders NULL. A closed handle answers
  type Unknown. json_encode refuses a resource with error 8, so a bare one
  and an array holding one both answer false. A stream context names its own
  type where a file handle answers stream. The ids are normalised because the
  fixture runner has already allocated one, so the first handle is a different
  number than in a bare script. Before this binding every resource reached the
  object walk, so var_dump printed the Go struct. The expected output is what
  php prints for this source.
---
<?php
$m = fopen('php://memory', 'w+');

ob_start();
var_dump($m);
$dump = ob_get_clean();
echo preg_replace('/\d+/', 'N', $dump);

$print = print_r($m, true);
echo preg_replace('/\d+/', 'N', $print), "\n";

ob_start();
var_export($m);
$export = ob_get_clean();
echo $export, "\n";

echo preg_replace('/\d+/', 'N', (string) get_resource_id($m)), "/";
echo get_debug_type($m), "/";
echo json_encode($m), "/";
echo json_encode([$m]), "/";

fclose($m);
ob_start();
var_dump($m);
$dump = ob_get_clean();
echo preg_replace('/\d+/', 'N', $dump);
echo "/";
echo preg_replace('/\d+/', 'N', print_r($m, true)), "\n";
ob_start();
var_export($m);
$export = ob_get_clean();
echo $export, "\n";

$c = stream_context_create();
echo get_resource_type($c), "/";
echo get_debug_type($c), "/";
echo json_encode($c), "/";
?>
---
resource(N) of type (stream)
Resource id #N
NULL
N/resource (stream)///resource(N) of type (Unknown)
/Resource id #N
NULL
stream-context/resource (stream-context)//