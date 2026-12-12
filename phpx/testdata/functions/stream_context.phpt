name: a stream context round-trips php's option surface
description: >
  stream_context_create() returns php's stream-context resource, carrying the
  options it was given. Dompdf's Options constructor builds one in every
  application that renders a PDF, which is the wall akaunting's report PDF
  stopped on: the function was unbound. The script covers the resource's type,
  the copy php makes of the array, both forms of stream_context_set_option(),
  the params round trip and the one default context. It does not var_dump the
  resource, whose string form phpx prints differently. The expected output is
  what php prints for this source.
---
<?php

$options = [
    'http' => [
        'user_agent' => 'Dompdf https://github.com/dompdf/dompdf',
        'follow_location' => false,
    ],
];
$context = stream_context_create($options);

echo gettype($context), "/";
echo get_resource_type($context), "/";
echo is_resource($context) ? "resource" : "other", "/";

$options['http']['user_agent'] = 'changed';
echo stream_context_get_options($context)['http']['user_agent'], "/";

stream_context_set_option($context, 'http', 'user_agent', 'set');
stream_context_set_option($context, ['ssl' => ['verify_peer' => false]]);
echo stream_context_get_options($context)['http']['user_agent'], "/";
echo stream_context_get_options($context)['ssl']['verify_peer'], "/";

stream_context_set_params($context, ['notification' => null]);
$params = stream_context_get_params($context);
echo array_key_exists('notification', $params) ? "notified" : "missing", "/";
echo $params['options']['ssl']['verify_peer'], "/";

$default = stream_context_set_default(['http' => ['method' => 'POST']]);
echo $default === stream_context_get_default() ? "same" : "other", "/";
echo stream_context_get_options(stream_context_get_default())['http']['method'], "/";

echo get_resource_type(stream_context_create()), "/";
?>
---
resource/stream-context/resource/Dompdf https://github.com/dompdf/dompdf/set//notified//same/POST/stream-context/
