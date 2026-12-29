//go:build phpx

package phpx

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\EXIF`, registerPhpxEXIF)
}

func registerPhpxEXIF(rt *runner.Runtime) {
	// exif_read_data reads a JPEG's EXIF APP1 block: the file facts php
	// reports, the IFD0 tags including Orientation, and the Exif sub-IFD's
	// timestamps. A file with no EXIF block answers the file facts alone.
	rt.RegisterFunc("exif_read_data", func(filename string, rest ...any) any {
		path := filename
		if !filepath.IsAbs(path) {
			path = phpxHostPath(rt, filename)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			rt.PhpxWarning(2, "exif_read_data("+filename+"): Failed to open stream: No such file or directory")
			return false
		}
		out := map[string]any{
			"FileName": filepath.Base(filename),
			"FileSize": int64(len(data)),
			"MimeType": "image/jpeg",
			"FileType": int64(typeJPEG),
		}
		if info, err := os.Stat(path); err == nil {
			out["FileDateTime"] = info.ModTime().Unix()
		}
		if strings.HasPrefix(filename, "data:") {
			out["FileName"] = ""
		}
		width, height, ok := jpegSize(data)
		if !ok {
			return false
		}
		out["COMPUTED"] = map[string]any{
			"html":    `width="` + strconv.Itoa(width) + `" height="` + strconv.Itoa(height) + `"`,
			"Height":  int64(height),
			"Width":   int64(width),
			"IsColor": int64(1),
		}
		sections := []string{}
		if tiff := jpegExifBlock(data); tiff != nil {
			sections = append(sections, "IFD0")
			if parseIFD(out, tiff, 0) {
				sections = append(sections, "EXIF")
			}
		}
		if len(sections) > 0 {
			out["SectionsFound"] = strings.Join(sections, ", ")
		}
		return out
	})
}

// typeJPEG is PHP's IMAGETYPE_JPEG; stdlib/ps owns the same number.
const typeJPEG = 2

func jpegExifBlock(data []byte) []byte {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil
	}
	for i := 2; i+4 <= len(data); {
		if data[i] != 0xFF {
			i++
			continue
		}
		marker := data[i+1]
		if marker == 0xD9 || marker == 0xDA {
			return nil
		}
		if marker >= 0xD0 && marker <= 0xD7 {
			i += 2
			continue
		}
		length := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if length < 2 || i+2+length > len(data) {
			return nil
		}
		if marker == 0xE1 {
			payload := data[i+4 : i+2+length]
			if len(payload) > 6 && string(payload[:6]) == "Exif\x00\x00" {
				return payload[6:]
			}
		}
		i += 2 + length
	}
	return nil
}

func jpegSize(data []byte) (int, int, bool) {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 0, 0, false
	}
	for i := 2; i+9 <= len(data); {
		if data[i] != 0xFF {
			i++
			continue
		}
		marker := data[i+1]
		if marker == 0xD9 || marker == 0xDA {
			return 0, 0, false
		}
		if marker >= 0xD0 && marker <= 0xD7 {
			i += 2
			continue
		}
		length := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if length < 2 || i+2+length > len(data) {
			return 0, 0, false
		}
		if marker >= 0xC0 && marker <= 0xCF && marker != 0xC4 && marker != 0xC8 && marker != 0xCC {
			h := int(binary.BigEndian.Uint16(data[i+5 : i+7]))
			w := int(binary.BigEndian.Uint16(data[i+7 : i+9]))
			return w, h, true
		}
		i += 2 + length
	}
	return 0, 0, false
}

// parseIFD reads one TIFF IFD at offset within tiff and stores its tags at the
// top level of out. It answers whether the block named an Exif sub-IFD.
func parseIFD(out map[string]any, tiff []byte, offset int) bool {
	if len(tiff) < 8 {
		return false
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return false
	}
	if offset == 0 {
		offset = int(order.Uint32(tiff[4:8]))
	}
	if offset < 8 || offset+2 > len(tiff) {
		return false
	}
	count := int(order.Uint16(tiff[offset : offset+2]))
	pos := offset + 2
	foundExif := false
	for i := 0; i < count && pos+12 <= len(tiff); i++ {
		tag := order.Uint16(tiff[pos : pos+2])
		kind := order.Uint16(tiff[pos+2 : pos+4])
		n := int(order.Uint32(tiff[pos+4 : pos+8]))
		value := tiff[pos+8 : pos+12]
		pos += 12
		switch tag {
		case 0x0112:
			out["Orientation"] = int64(order.Uint16(value[:2]))
		case 0x010F:
			out["Make"] = tiffString(tiff, order, kind, n, value)
		case 0x0110:
			out["Model"] = tiffString(tiff, order, kind, n, value)
		case 0x0131:
			out["Software"] = tiffString(tiff, order, kind, n, value)
		case 0x0132:
			out["DateTime"] = tiffString(tiff, order, kind, n, value)
		case 0x010E:
			out["ImageDescription"] = tiffString(tiff, order, kind, n, value)
		case 0x013B:
			out["Artist"] = tiffString(tiff, order, kind, n, value)
		case 0x8298:
			out["Copyright"] = tiffString(tiff, order, kind, n, value)
		case 0x8769:
			foundExif = true
			parseIFD(out, tiff, int(order.Uint32(value)))
		case 0x9003:
			out["DateTimeOriginal"] = tiffString(tiff, order, kind, n, value)
		case 0x9004:
			out["DateTimeDigitized"] = tiffString(tiff, order, kind, n, value)
		}
	}
	return foundExif
}

func tiffString(tiff []byte, order binary.ByteOrder, kind uint16, n int, value []byte) string {
	if kind != 2 || n <= 0 || n > 1<<20 {
		return ""
	}
	if n <= 4 {
		return strings.TrimRight(string(value[:n]), "\x00")
	}
	off := int(order.Uint32(value))
	if off < 0 || off+n > len(tiff) {
		return ""
	}
	return strings.TrimRight(string(tiff[off:off+n]), "\x00")
}
