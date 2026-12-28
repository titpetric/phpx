name: a subclass keeps its own path property across the SplFileInfo constructor
description: >
  php's SplFileInfo keeps its pathname in internal state, so a subclass may
  declare its own protected $path and set it before calling the parent
  constructor. Livewire's TemporaryUploadedFile does that; the prelude kept
  the pathname in $path too and overwrote it, pointing storage at the temp
  file path.
---
<?php
class TempFile extends SplFileInfo {
	protected $path;
	public function __construct(string $tmp, string $real) {
		$this->path = $real;
		parent::__construct($tmp);
	}
	public function stored(): string { return $this->path; }
}
$f = new TempFile('/tmp/upload123', 'livewire-tmp/hash.bin');
echo $f->stored(), "\n";
echo $f->getPathname(), "\n";
echo $f->getFilename(), "\n";
---
livewire-tmp/hash.bin
/tmp/upload123
upload123
