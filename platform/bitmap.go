package platform

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"image/png"
	"io"
)

// Clipboard DIBs contain a packed bitmap header followed by the pixels.
// Support common screen captures, including top-down and padded 24-bit rows.
const (
	dibHeaderV5 = 124
	maxDIBBytes = 4*MediaMaxPixels + 65536
)

func mediaBounds(w, h int) bool {
	return w > 0 && h > 0 && w <= 65535 && h <= 65535 && w <= MediaMaxPixels/h
}

func decodeClipboardPNG(p []byte) image.Image {
	if len(p) == 0 || len(p) > MediaMaxPNG {
		return nil
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(p))
	if err != nil || !mediaBounds(cfg.Width, cfg.Height) {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(p))
	if err != nil {
		return nil
	}
	return img
}

type pngBuffer struct{ bytes.Buffer }

func (b *pngBuffer) Write(p []byte) (int, error) {
	if len(p) > MediaMaxPNG-b.Len() {
		return 0, io.ErrShortWrite
	}
	return b.Buffer.Write(p)
}

// Re-encoding also drops source metadata and any trailing allocation bytes.
func clipboardPNG(img image.Image) []byte {
	if img == nil || !mediaBounds(img.Bounds().Dx(), img.Bounds().Dy()) {
		return nil
	}
	var buf pngBuffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if enc.Encode(&buf, img) != nil {
		return nil
	}
	return buf.Bytes()
}

func decodeDIB(p []byte) image.Image {
	if len(p) < 40 || len(p) > maxDIBBytes {
		return nil
	}
	le := binary.LittleEndian
	header := int(le.Uint32(p))
	switch header {
	case 40, 52, 56, 108, dibHeaderV5:
	default:
		return nil
	}
	if len(p) < header || le.Uint16(p[12:]) != 1 {
		return nil
	}
	w, h := int(int32(le.Uint32(p[4:]))), int(int32(le.Uint32(p[8:])))
	top := h < 0
	if top {
		h = -h
	}
	bits := int(le.Uint16(p[14:]))
	if !mediaBounds(w, h) || (bits != 24 && bits != 32) {
		return nil
	}
	// Skip unusual color tables and embedded profiles. They can move the bits.
	if le.Uint32(p[32:]) != 0 || header == dibHeaderV5 && le.Uint32(p[116:]) != 0 {
		return nil
	}
	off := header
	r, b := 2, 0
	alpha := false
	switch comp := le.Uint32(p[16:]); comp {
	case 0: // BI_RGB. The high byte is padding, even when it happens to be zero.
	case 3, 6: // BI_BITFIELDS, BI_ALPHABITFIELDS
		if bits != 32 {
			return nil
		}
		if header == 40 {
			off += 12
			if comp == 6 {
				off += 4
			}
		}
		if len(p) < off || le.Uint32(p[44:]) != 0xff00 {
			return nil
		}
		red, blue := le.Uint32(p[40:]), le.Uint32(p[48:])
		if red == 0xff && blue == 0xff0000 {
			r, b = 0, 2
		} else if red != 0xff0000 || blue != 0xff {
			return nil
		}
		if off >= 56 {
			a := le.Uint32(p[52:])
			if a != 0 && a != 0xff000000 {
				return nil
			}
			alpha = a != 0
		}
		if comp == 6 && !alpha {
			return nil
		}
	default:
		return nil
	}
	step := bits / 8
	stride := (step*w + 3) &^ 3
	if stride*h > len(p)-off {
		return nil
	}
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		row := y
		if !top {
			row = h - 1 - y
		}
		src := p[off+row*stride : off+(row+1)*stride]
		dst := out.Pix[y*out.Stride : (y+1)*out.Stride]
		for i, j := 0, 0; i < w*4; i, j = i+4, j+step {
			dst[i], dst[i+1], dst[i+2], dst[i+3] = src[j+r], src[j+1], src[j+b], 255
			if alpha {
				dst[i+3] = src[j+3]
			}
		}
	}
	return out
}

func encodeDIBV5(img image.Image) []byte {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if !mediaBounds(w, h) {
		return nil
	}
	buf := make([]byte, dibHeaderV5+4*w*h)
	le := binary.LittleEndian
	le.PutUint32(buf, dibHeaderV5)
	le.PutUint32(buf[4:], uint32(w))
	le.PutUint32(buf[8:], uint32(-h)) // top-down
	le.PutUint16(buf[12:], 1)
	le.PutUint16(buf[14:], 32)
	le.PutUint32(buf[16:], 3)
	le.PutUint32(buf[20:], uint32(w*h*4))
	for i, mask := range []uint32{0xff0000, 0xff00, 0xff, 0xff000000} {
		le.PutUint32(buf[40+i*4:], mask)
	}
	le.PutUint32(buf[56:], 0x73524742) // LCS_sRGB
	le.PutUint32(buf[108:], 4)         // LCS_GM_IMAGES
	dst := &image.NRGBA{Pix: buf[dibHeaderV5:], Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
	draw.Draw(dst, dst.Rect, img, img.Bounds().Min, draw.Src)
	for i := 0; i < len(dst.Pix); i += 4 {
		dst.Pix[i], dst.Pix[i+2] = dst.Pix[i+2], dst.Pix[i]
	}
	return buf
}
