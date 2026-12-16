package platform

import "encoding/binary"

const (
	cfBitmap       = 2
	cfDib          = 8
	cfDrop         = 15
	cfDibV5        = 17
	dropEffectName = "Preferred DropEffect"
)

type winMedia struct {
	files, bitmap bool
	png, effect   uint32
}

// Inspect every advertised format before requesting data. Accept only known
// companion formats, including the shell's metadata for ordinary Explorer copies.
// A protected, unrecognized or Glidepair-specific format vetoes the whole item.
func mediaFormats(ids []uint32, name func(uint32) string) winMedia {
	var f winMedia
	for _, id := range ids {
		switch id {
		case cfDrop:
			f.files = true
		case cfBitmap, cfDib, cfDibV5:
			f.bitmap = true
		case 1, 7, 9, 13, 16: // text, palette and locale alternatives
		default:
			if id < 0xc000 || id > 0xffff {
				return winMedia{}
			}
			switch name(id) {
			case "PNG", "image/png":
				f.png = id
			case dropEffectName:
				f.effect = id
			case "DataObject", "Ole Private Data", "Shell IDList Array", "Shell Object Offsets",
				"FileName", "FileNameW", "FileNameMap", "FileNameMapW", "FileAttributesArray",
				"Shell File System Folder", "Shell IDList Offset", "Shell IDList Offsets",
				"DragWindow", "DropDescription", "DisableDragText", "DragImageBits", "IsShowingLayered",
				"AsyncFlag", "InShellDragLoop", "DataObjectAttributes", "DataObjectAttributesRequiringElevation",
				"UniformResourceLocator", "UniformResourceLocatorW", "HTML Format", "Rich Text Format",
				"text/html", "text/plain", "WebKit Smart Paste Format", "image/bmp", "Bitmap",
				"DeviceIndependentBitmap", "Windows Bitmap", "Object Descriptor":
			default:
				return winMedia{}
			}
		}
	}
	return f
}

func copyEffect(b []byte) bool {
	if len(b) < 4 {
		return false
	}
	v := binary.LittleEndian.Uint32(b)
	return v == 1 || v == 5 // copy, or copy and link. Never accept a move.
}
