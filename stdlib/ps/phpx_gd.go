//go:build phpx

package ps

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"io"
	"math"
	"os"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/runner"
)

// phpxRegisterGD adds the extension surface Intervention Image and Endroid QR
// Code reach for to the image bindings: decoding from a string, alpha colours
// and blending controls, copies, palette conversion and the MIME type table.
func phpxRegisterGD(rt *runner.Runtime, r gdRoot) {
	// gd_info lists the formats this GD binding reads and writes.
	rt.RegisterFunc("gd_info", func() map[string]any {
		return map[string]any{
			"GD Version":                       "2.3.3",
			"FreeType Support":                 false,
			"FreeType Linkage":                 "without freetype",
			"GIF Read Support":                 true,
			"GIF Create Support":               true,
			"JPEG Support":                     true,
			"PNG Support":                      true,
			"WBMP Support":                     false,
			"XPM Support":                      false,
			"XBM Support":                      false,
			"WebP Support":                     false,
			"BMP Support":                      false,
			"AVIF Support":                     false,
			"TGA Read Support":                 false,
			"JIS-mapped Japanese Font Support": false,
		}
	})

	// imagecreatefromstring decodes image data to a handle, or false when the
	// bytes are not an image this build reads.
	rt.RegisterFunc("imagecreatefromstring", func(data string) any {
		src, _, err := image.Decode(bytes.NewReader([]byte(data)))
		if err != nil {
			return false
		}
		return wrap(src)
	})

	// image_type_to_mime_type maps a getimagesize() type to its MIME type.
	rt.RegisterFunc("image_type_to_mime_type", func(kind int64) string {
		switch kind {
		case typeGIF:
			return "image/gif"
		case typeJPEG:
			return "image/jpeg"
		case typePNG:
			return "image/png"
		case typeBMP:
			return "image/bmp"
		case 17:
			return "image/vnd.microsoft.icon"
		case typeWEBP:
			return "image/webp"
		case 19:
			return "image/avif"
		}
		return "application/octet-stream"
	})

	// imagealphablending accepts the blending switch and keeps it enabled:
	// this binding blends translucent pixels itself.
	rt.RegisterFunc("imagealphablending", func(im *GdImage, _ bool) bool {
		return im != nil && im.m != nil
	})

	// imagesavealpha accepts the alpha-channel switch; the RGBA canvas keeps
	// its alpha either way.
	rt.RegisterFunc("imagesavealpha", func(im *GdImage, _ bool) bool {
		return im != nil && im.m != nil
	})

	// imagecolorallocatealpha allocates a colour with a GD alpha 0 to 127.
	rt.RegisterFunc("imagecolorallocatealpha", func(im *GdImage, red, green, blue, alpha int64) (any, error) {
		if im == nil {
			return false, nil
		}
		if err := checkRGB("imagecolorallocatealpha", red, green, blue); err != nil {
			return false, err
		}
		if alpha < alphaOpaque || alpha > alphaTransparent {
			return false, &linkError{class: "ValueError", message: "imagecolorallocatealpha(): Argument #5 ($alpha) must be between 0 and 127 (inclusive)"}
		}
		return packColor(red, green, blue, alpha), nil
	})

	// imagecolortransparent sets or reports the transparent colour. A
	// true colour image carries no palette index, so an unset call answers -1
	// and setting one answers the colour it was given.
	rt.RegisterFunc("imagecolortransparent", func(im *GdImage, colour ...int64) int64 {
		if im == nil || im.m == nil {
			return -1
		}
		if len(colour) == 0 {
			return -1
		}
		return colour[0]
	})

	// imagecopy copies a $src_w by $src_h region of $src at $src_x, $src_y
	// onto $dst at $dst_x, $dst_y without scaling, blending as it goes.
	rt.RegisterFunc("imagecopy", func(dst, src *GdImage, dstX, dstY, srcX, srcY, srcW, srcH int64) bool {
		if dst == nil || src == nil || dst.m == nil || src.m == nil {
			return false
		}
		if srcW <= 0 || srcH <= 0 {
			return true
		}
		sr := image.Rect(int(srcX), int(srcY), int(srcX+srcW), int(srcY+srcH)).Intersect(src.m.Bounds())
		if sr.Empty() {
			return true
		}
		dr := sr.Sub(sr.Min).Add(image.Pt(int(dstX), int(dstY)))
		draw.Draw(dst.m, dr, src.m, sr.Min, draw.Over)
		return true
	})

	// imageistruecolor reports whether the handle carries a true colour canvas.
	rt.RegisterFunc("imageistruecolor", func(im *GdImage) bool {
		return im != nil && im.m != nil && im.truecolor
	})

	// imageinterlace sets or reports the interlace flag.
	rt.RegisterFunc("imageinterlace", func(im *GdImage, enable ...any) bool {
		if im == nil || im.m == nil {
			return false
		}
		if len(enable) > 0 && enable[0] != nil {
			im.interlace = phpval.Truthy(enable[0])
		}
		return im.interlace
	})

	// imagepalettetotruecolor converts a palette handle in place and answers true.
	rt.RegisterFunc("imagepalettetotruecolor", func(im *GdImage) bool {
		if im == nil || im.m == nil {
			return false
		}
		if !im.truecolor {
			b := im.m.Bounds()
			m := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
			draw.Draw(m, m.Bounds(), im.m, b.Min, draw.Src)
			im.m = m
			im.truecolor = true
		}
		return true
	})

	// imagetruecolortopalette converts the canvas to at most $num_colors
	// palette entries, keeping the distinct colours it holds when they fit.
	rt.RegisterFunc("imagetruecolortopalette", func(im *GdImage, dither bool, numColors int64) bool {
		if im == nil || im.m == nil || numColors < 1 || numColors > 256 {
			return false
		}
		b := im.m.Bounds()
		seen := map[color.RGBA]bool{}
		pal := make(color.Palette, 0, numColors)
		for y := b.Min.Y; y < b.Max.Y && len(pal) < int(numColors); y++ {
			for x := b.Min.X; x < b.Max.X && len(pal) < int(numColors); x++ {
				c := color.RGBAModel.Convert(im.m.At(x, y)).(color.RGBA)
				if !seen[c] {
					seen[c] = true
					pal = append(pal, c)
				}
			}
		}
		if len(pal) == 0 {
			pal = append(pal, color.RGBA{A: 255})
		}
		dst := image.NewPaletted(b, pal)
		if dither {
			draw.FloydSteinberg.Draw(dst, b, im.m, b.Min)
		} else {
			draw.Draw(dst, b, im.m, b.Min, draw.Src)
		}
		im.m = dst
		im.truecolor = false
		return true
	})

	// imagegif writes $image to $filename as GIF, or to the output when
	// $filename is null or empty.
	rt.RegisterFunc("imagegif", func(im *GdImage, args ...any) (any, error) {
		return encodeTo(rt, r, "imagegif", im, args, func(w io.Writer, m image.Image, _ []any) error {
			return gif.Encode(w, m, nil)
		})
	})

	// imageresolution reads the image's horizontal and vertical resolution,
	// defaulting to 96 dpi, or sets both when given one or two values.
	rt.RegisterFunc("imageresolution", func(im *GdImage, rest ...any) any {
		if im == nil || im.m == nil {
			return false
		}
		if len(rest) > 0 && rest[0] != nil {
			x := int(phpval.Int(rest[0]))
			y := x
			if len(rest) > 1 && rest[1] != nil {
				y = int(phpval.Int(rest[1]))
			}
			if x <= 0 || y <= 0 {
				return false
			}
			im.xres, im.yres = x, y
			return true
		}
		x, y := im.xres, im.yres
		if x == 0 {
			x = 96
		}
		if y == 0 {
			y = 96
		}
		return []any{int64(x), int64(y)}
	})

	// imagettfbbox measures $text in the TrueType font at $size points and
	// returns php's eight-point box around the baseline origin. imageftbbox is
	// php's older alias, which Intervention Image still calls.
	bbox := func(size, angle any, fontFilename, text string, rest ...any) any {
		box, ok := phpxTTFBox(size, r.resolve(fontFilename), text)
		if !ok {
			return false
		}
		return phpxTTFBoxPoints(box, 0, 0, phpval.Float(angle))
	}
	rt.RegisterFunc("imagettfbbox", bbox)
	rt.RegisterFunc("imageftbbox", bbox)

	// imagettftext draws $text in the TrueType font on $image at baseline
	// $x, $y and returns the box around the drawn glyphs; imagefttext is its
	// older alias.
	ttftext := func(im *GdImage, size, angle any, x, y, packed int64, fontFilename, text string, rest ...any) any {
		if im == nil || im.m == nil {
			return false
		}
		path := r.resolve(fontFilename)
		face, ok := phpxTTFFace(size, path)
		if !ok {
			return false
		}
		defer face.Close()
		box, ok := phpxTTFBox(size, path, text)
		if !ok {
			return false
		}
		deg := phpval.Float(angle)
		if deg == 0 {
			drawer := font.Drawer{
				Dst:  im.m,
				Src:  image.NewUniform(rgba(packed)),
				Face: face,
				Dot:  fixed.P(int(x), int(y)),
			}
			drawer.DrawString(text)
			return phpxTTFBoxPoints(box, x, y, 0)
		}
		// Rotate the glyph raster around the baseline origin for a non-zero
		// angle: php measures the angle counter-clockwise in degrees.
		minX, minY := box.Min.X.Floor(), box.Min.Y.Floor()
		w := box.Max.X.Ceil() - minX
		h := box.Max.Y.Ceil() - minY
		if w <= 0 || h <= 0 {
			return phpxTTFBoxPoints(box, x, y, deg)
		}
		layer := image.NewRGBA(image.Rect(0, 0, w+2, h+2))
		drawer := font.Drawer{
			Dst:  layer,
			Src:  image.NewUniform(rgba(packed)),
			Face: face,
			Dot:  fixed.P(1-minX, 1-minY),
		}
		drawer.DrawString(text)
		rad := deg * math.Pi / 180
		cos, sin := math.Cos(rad), math.Sin(rad)
		for ly := 0; ly < h+2; ly++ {
			for lx := 0; lx < w+2; lx++ {
				c := layer.RGBAAt(lx, ly)
				if c.A == 0 {
					continue
				}
				sx, sy := float64(lx-(1-minX)), float64(ly-(1-minY))
				dx := sx*cos + sy*sin
				dy := -sx*sin + sy*cos
				px, py := int(math.Round(float64(x)+dx)), int(math.Round(float64(y)+dy))
				if image.Pt(px, py).In(im.m.Bounds()) {
					blendPixel(im, px, py, packColor(int64(c.R), int64(c.G), int64(c.B), alphaFromByte(c.A)))
				}
			}
		}
		return phpxTTFBoxPoints(box, x, y, deg)
	}
	rt.RegisterFunc("imagettftext", ttftext)
	rt.RegisterFunc("imagefttext", ttftext)
}

func phpxTTFFace(size any, fontFilename string) (font.Face, bool) {
	data, err := os.ReadFile(fontFilename)
	if err != nil {
		return nil, false
	}
	parsed, err := opentype.Parse(data)
	if err != nil {
		return nil, false
	}
	points := phpval.Float(size)
	if points <= 0 {
		return nil, false
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    points,
		DPI:     96,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, false
	}
	return face, true
}

func phpxTTFBox(size any, fontFilename, text string) (fixed.Rectangle26_6, bool) {
	face, ok := phpxTTFFace(size, fontFilename)
	if !ok {
		return fixed.Rectangle26_6{}, false
	}
	defer face.Close()
	drawer := font.Drawer{Face: face}
	bounds, _ := drawer.BoundString(text)
	return bounds, true
}

func phpxTTFBoxPoints(box fixed.Rectangle26_6, x, y int64, deg float64) []any {
	left := float64(box.Min.X.Floor())
	right := float64(box.Max.X.Ceil())
	top := float64(box.Min.Y.Floor())
	bottom := float64(box.Max.Y.Ceil())
	pts := [4][2]float64{{left, bottom}, {right, bottom}, {right, top}, {left, top}}
	rad := deg * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	out := make([]any, 0, 8)
	for _, p := range pts {
		px := p[0]*cos + p[1]*sin
		py := -p[0]*sin + p[1]*cos
		out = append(out, int64(math.Round(float64(x)+px)), int64(math.Round(float64(y)+py)))
	}
	return out
}
