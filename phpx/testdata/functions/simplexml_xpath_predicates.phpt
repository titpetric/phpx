name: SimpleXML xpath evaluates attribute, position, last and text predicates
description: >
  SimpleXMLElement::xpath() evaluates descendant and child steps, the
       wildcard name, attribute steps and predicates on an attribute's value or
       presence, not(@attr), a bare or position() index, last() and a text
       match, each position counted per parent. Expected output is php 8.4's.
---
<?php
$x = simplexml_load_string('<root a="1"><item id="2">two</item><item id="3">three</item><item>four</item><group><item id="9">nine</item><item id="10">ten</item></group></root>');
function show($label, $r) {
    echo $label, " => ";
    if (!is_array($r)) { echo var_export($r, true), "\n"; return; }
    echo count($r), ":";
    foreach ($r as $n) { echo " [", (string)$n, " ", $n->getName(), "]"; }
    echo "\n";
}
show("//item", $x->xpath('//item'));
show("//item[@id=3]", $x->xpath('//item[@id=3]'));
show("//item[1]", $x->xpath('//item[1]'));
show("//item[position()=2]", $x->xpath('//item[position()=2]'));
show("//item[last()]", $x->xpath('//item[last()]'));
show("//item[not(@id)]", $x->xpath('//item[not(@id)]'));
show("//item/@id", $x->xpath('//item/@id'));
show("//*[@id]", $x->xpath('//*[@id]'));
show("//group/item", $x->xpath('//group/item'));
show("//group//item", $x->xpath('//group//item'));
show("//item[.='four']", $x->xpath("//item[.='four']"));
show("//item[@id=10]", $x->xpath('//item[@id=10]'));
echo "count xpath item with child: "; $g = $x->xpath('//group')[0]; var_dump(count($g), (string)$g->item[0]);
foreach ($x->xpath('//group/item') as $k => $v) echo "xpath key $k=", (string)$v, "\n";

---
//item => 5: [two item] [three item] [four item] [nine item] [ten item]
//item[@id=3] => 1: [three item]
//item[1] => 2: [two item] [nine item]
//item[position()=2] => 2: [three item] [ten item]
//item[last()] => 2: [four item] [ten item]
//item[not(@id)] => 1: [four item]
//item/@id => 4: [2 id] [3 id] [9 id] [10 id]
//*[@id] => 4: [two item] [three item] [nine item] [ten item]
//group/item => 2: [nine item] [ten item]
//group//item => 2: [nine item] [ten item]
//item[.='four'] => 1: [four item]
//item[@id=10] => 1: [ten item]
count xpath item with child: int(2)
string(4) "nine"
xpath key 0=nine
xpath key 1=ten
