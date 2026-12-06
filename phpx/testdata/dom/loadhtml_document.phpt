name: loadHTML builds the html, head and body document php answers
description: >
  php's HTML parse gives a fragment the shape libxml builds: an html element
  holding head and body, a doctype unless LIBXML_HTML_NODEFDTD is passed, and
  the comments and processing instructions that lead the source above the html
  element. Text that leads the body opens a paragraph. Laravel's console
  renderer walks the body of the markup Termwind builds, so an absent body is
  an error there. The expected section is what php printed.
---
<?php

function shape(string $label, string $html, int $flags): void
{
	$doc = new DOMDocument;
	$doc->loadHTML($html, $flags);
	echo $label, ": ", json_encode($doc->saveHTML()), "\n";
	$body = $doc->getElementsByTagName('body')->item(0);
	echo "  body: ", $body === null ? "null" : $body->nodeName,
		" children: ", $body === null ? 0 : count($body->childNodes),
		" head: ", $doc->getElementsByTagName('head')->length,
		" root: ", $doc->documentElement->nodeName, "\n";
}

shape("fragment", "<div class=\"a\">hi</div>", LIBXML_HTML_NODEFDTD);
shape("doctype", "<p>x</p>", 0);
shape("head", "<meta charset=\"utf-8\"><title>t</title><p>x</p>", LIBXML_HTML_NODEFDTD);
shape("text", "hello", LIBXML_HTML_NODEFDTD);
shape("prolog", "<?xml encoding=\"UTF-8\"><!--note--><div>a</div>", LIBXML_HTML_NODEFDTD);
shape("existing", "<html><head></head><body><p>x</p></body></html>", LIBXML_HTML_NODEFDTD);
$doc = new DOMDocument;
$doc->loadHTML("<div>a<span>b</span></div>", LIBXML_HTML_NODEFDTD);
$body = $doc->getElementsByTagName('body')->item(0);
echo "walk: ";
foreach ($body->childNodes as $node) {
	echo $node->nodeName, "(", $node->nodeType, ") ";
}
echo "\nserialised body: ", $doc->saveHTML($body), "\n";
---
fragment: "<html><body><div class=\"a\">hi<\/div><\/body><\/html>\n"
  body: body children: 1 head: 0 root: html
doctype: "<!DOCTYPE html PUBLIC \"-\/\/W3C\/\/DTD HTML 4.0 Transitional\/\/EN\" \"http:\/\/www.w3.org\/TR\/REC-html40\/loose.dtd\">\n<html><body><p>x<\/p><\/body><\/html>\n"
  body: body children: 1 head: 0 root: html
head: "<html><head><meta charset=\"utf-8\"><title>t<\/title><\/head><body><p>x<\/p><\/body><\/html>\n"
  body: body children: 1 head: 1 root: html
text: "<html><body><p>hello<\/p><\/body><\/html>\n"
  body: body children: 1 head: 0 root: html
prolog: "<?xml encoding=\"UTF-8\"><!--note--><html><body><div>a<\/div><\/body><\/html>\n"
  body: body children: 1 head: 0 root: html
existing: "<html><head><\/head><body><p>x<\/p><\/body><\/html>\n"
  body: body children: 1 head: 1 root: html
walk: div(1) 
serialised body: <body><div>a<span>b</span></div></body>
