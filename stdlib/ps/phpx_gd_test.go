//go:build phpx

package ps_test

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

// imagettfbbox and imagettftext measure and draw with a real TrueType face.
func TestPhpxFreetypeText(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "font.ttf"), goregular.TTF, 0o644); err != nil {
		t.Fatal(err)
	}
	out := runFS(t, root, nil, `<?php
$b = imagettfbbox(20, 0, "font.ttf", "Hi");
var_dump(is_array($b), count($b), $b[2] > $b[0], $b[1] > $b[7]);
$im = imagecreatetruecolor(64, 40);
imagefill($im, 0, 0, imagecolorallocate($im, 255, 255, 255));
$r = imagettftext($im, 20, 0, 4, 30, imagecolorallocate($im, 0, 0, 0), "font.ttf", "Hi");
var_dump(is_array($r), count($r));
$dark = 0;
for ($y = 0; $y < 40; $y++) {
    for ($x = 0; $x < 64; $x++) {
        if (imagecolorat($im, $x, $y) !== 0xFFFFFF) { $dark++; }
    }
}
echo $dark > 0 ? "ink" : "blank";
var_dump(imagettfbbox(20, 0, "missing.ttf", "Hi"));
`)
	want := "bool(true)\nint(8)\nbool(true)\nbool(true)\nbool(true)\nint(8)\ninkbool(false)\n"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}
