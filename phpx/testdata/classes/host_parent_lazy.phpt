name: a class extending a host class calls the host method its constructor skips
description: >
  PhpSpreadsheet's XMLWriter extends the internal XMLWriter and its constructor
  calls `$this->openMemory()` without a `parent::__construct()`; php creates
  the internal object at `new` whatever the script constructor calls. The host
  value is built on the first method the script class leaves to the host when
  the host's constructor takes no argument. The expected section is what php
  8.4 printed.
---
<?php
class W extends XMLWriter {
    public function __construct() {
        $this->openMemory();
        $this->startDocument('1.0');
        $this->startElement('a');
        $this->text('x');
        $this->endElement();
        $this->endDocument();
    }
}
$w = new W;
echo $w->outputMemory();
var_dump($w instanceof XMLWriter);
?>
---
<?xml version="1.0"?>
<a>x</a>
bool(true)
