package platform

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
)

func TestClipboardPixelRoundTrip(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for i, c := range []color.NRGBA{
		{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255},
		{180, 128, 13, 127}, {3, 5, 7, 0}, {255, 255, 255, 255},
	} {
		src.SetNRGBA(i%3, i/3, c)
	}
	p := clipboardPNG(src)
	img := decodeClipboardPNG(p)
	if img == nil {
		t.Fatal("PNG decode")
	}
	dib := encodeDIBV5(img)
	if len(dib) != 124+3*2*4 || !bytes.Equal(dib[124:128], []byte{0, 0, 255, 255}) {
		t.Fatal("V5 header or BGRA packing")
	}
	got, ok := decodeDIB(dib).(*image.NRGBA)
	if !ok || !got.Rect.Eq(src.Rect) || !bytes.Equal(got.Pix, src.Pix) {
		t.Fatal("changed pixels")
	}
	if !bytes.Equal(clipboardPNG(got), p) {
		t.Fatal("DIB → PNG")
	}
}

func TestPaddedBottomUpBitmap(t *testing.T) {
	le := binary.LittleEndian
	p := make([]byte, 40)
	le.PutUint32(p, 40)
	le.PutUint32(p[4:], 1)
	le.PutUint32(p[8:], 2)
	le.PutUint16(p[12:], 1)
	le.PutUint16(p[14:], 24)
	p = append(p, 255, 0, 0, 87, 0, 0, 255, 55) // blue then red with padding
	for _, bits := range []uint16{24, 32} {
		le.PutUint16(p[14:], bits)
		img, ok := decodeDIB(p).(*image.NRGBA)
		if !ok || img.NRGBAAt(0, 0) != (color.NRGBA{255, 0, 0, 255}) || img.NRGBAAt(0, 1) != (color.NRGBA{0, 0, 255, 255}) {
			t.Fatal("incorrect bottom-up bitmap", bits)
		}
	}
}

func TestClipboardBitmapValidation(t *testing.T) {
	if mediaBounds(4001, 10000) || !mediaBounds(4000, 10000) || mediaBounds(0, 10) || mediaBounds(500, 0) {
		t.Fatal("pixel limit")
	}
	if decodeClipboardPNG([]byte("not a PNG")) != nil {
		t.Fatal("bad PNG")
	}
	dib := encodeDIBV5(image.NewNRGBA(image.Rect(0, 0, 1, 1)))
	for i := range dib {
		if decodeDIB(dib[:i]) != nil {
			t.Fatal("accepted short bitmap", i)
		}
	}
	for _, tc := range []struct {
		at int
		v  uint32
	}{
		{0, 0xffffffff}, {0, 123}, {4, 0x7fffffff}, {8, 0x80000000}, {12, 0},
		{16, 1}, {32, 3}, {40, 0xff00}, {44, 0}, {52, 0xff}, {116, 400},
	} {
		broken := bytes.Clone(dib)
		binary.LittleEndian.PutUint32(broken[tc.at:], tc.v)
		if decodeDIB(broken) != nil {
			t.Fatal("accepted invalid field", tc)
		}
	}
}

func TestClipboardFileLists(t *testing.T) {
	paths := []string{"C:\\Work\\Résumé 日本語 🌎.txt", "D:\\Desk\\test.mov"}
	raw := encodeDropFiles(paths)
	if !slices.Equal(decodeDropFiles(raw), paths) || raw[0] != 20 || raw[16] != 1 {
		t.Fatal("Unicode HDROP")
	}
	for _, bad := range []string{
		"rel.txt", "C:rel.txt", "\\\\server\\share\\a", "\\\\?\\C:\\device",
		"C:\\", "C:\\a\\..\\secret", "C:\\a:x", "C:\\file\x00hidden", "C:\\a.\\file",
		"C:\\" + strings.Repeat("x", maxPathUnits),
	} {
		if encodeDropFiles([]string{bad}) != nil {
			t.Fatal("invalid path accepted")
		}
	}
	files := slices.Repeat(paths, MediaMaxFiles/2)
	if !slices.Equal(decodeDropFiles(encodeDropFiles(files)), files) {
		t.Fatal("maximum file count")
	}
	if encodeDropFiles(append(files, paths[0])) != nil {
		t.Fatal("file count")
	}
	for i := range raw {
		if decodeDropFiles(raw[:i]) != nil {
			t.Fatal("truncated list accepted", i)
		}
	}
	for _, tc := range []struct {
		at int
		v  uint32
	}{
		{0, 16}, {0, 21}, {0, 0xffffffff}, {16, 0}, {20, 0xd800},
	} {
		broken := bytes.Clone(raw)
		binary.LittleEndian.PutUint32(broken[tc.at:], tc.v)
		if decodeDropFiles(broken) != nil {
			t.Fatal("malformed list", tc)
		}
	}
}

func TestClipboardMediaPolicy(t *testing.T) {
	names := map[uint32]string{0xc001: "Shell IDList Array", 0xc002: "Preferred DropEffect",
		0xc003: "FileNameW", 0xc004: "PNG", 0xc005: "HTML Format"}
	name := func(id uint32) string { return names[id] }
	f := mediaFormats([]uint32{0xc001, 0xc002, 0xc003, cfDrop}, name)
	if !f.files || f.effect != 0xc002 {
		t.Fatal("Explorer copy")
	}
	f = mediaFormats([]uint32{cfBitmap, cfDib, cfDibV5, 0xc004, 0xc005}, name)
	if !f.bitmap || f.png != 0xc004 {
		t.Fatal("screenshot")
	}
	for _, marker := range []string{clipboardOrigin, "ExcludeClipboardContentFromMonitorProcessing", "CanUploadToCloudClipboard", "CanIncludeInClipboardHistory", "CFSTR_PASSWORD", "KeePass", "unknown", ""} {
		names[0xc009] = marker
		for _, format := range []uint32{cfDrop, cfDib, 0xc004} {
			if mediaFormats([]uint32{format, 0xc009}, name) != (winMedia{}) {
				t.Fatal("marker ignored", marker)
			}
		}
	}
	for _, v := range []byte{0, 1, 2, 3, 4, 5, 6, 7} {
		if copyEffect([]byte{v, 0, 0, 0}) != (v == 1 || v == 5) {
			t.Fatal("drop effect", v)
		}
	}
	if copyEffect([]byte{1}) {
		t.Fatal("accepted malformed effect")
	}
}
