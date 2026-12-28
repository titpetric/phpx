name: mb_convert_case title-cases words the way php breaks them
description: >
  php's MB_CASE_TITLE starts a new word after anything but a letter and the
  punctuation it keeps mid-word (period, colon, quotes, middle dot), and
  title-cases eszett to Ss. Go's cases.Title joined snake_case on underscore,
  so Str::headline('partially_paid') answered "Partially paid".
---
<?php
foreach (['partially_paid', 'hello-world', 'hello.world', 'helloWorld', 'a1b2', "foo'bar", 'foo/bar', 'foo:bar', 'élan_vital', 'ß_test', 'foo.bar_baz'] as $s) {
	echo $s, ' => ', mb_convert_case($s, MB_CASE_TITLE, 'UTF-8'), "\n";
}
---
partially_paid => Partially_Paid
hello-world => Hello-World
hello.world => Hello.world
helloWorld => Helloworld
a1b2 => A1B2
foo'bar => Foo'bar
foo/bar => Foo/Bar
foo:bar => Foo:bar
élan_vital => Élan_Vital
ß_test => Ss_Test
foo.bar_baz => Foo.bar_Baz
