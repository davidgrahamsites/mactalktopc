package platform

// ClipboardItem is local to this computer. Native paths never cross the link.
type ClipboardItem struct {
	PNG   []byte
	Files []string
}

const (
	MediaMaxFiles  = 32
	MediaMaxPNG    = 64 << 20
	MediaMaxPixels = 40_000_000
)
