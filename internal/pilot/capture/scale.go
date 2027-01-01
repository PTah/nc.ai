// Edited by nc.ai 1.3.12 on Papasha 2026-12-25 21:02:55
package capture

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"math"

	"notcursor.ai/app/internal/pilot/spec"
)

// Downscale keeps aspect and writes BGRA at model width.
func Downscale(src spec.Frame, modelW int) spec.Frame {
	if modelW <= 0 {
		modelW = spec.ModelFrameWidth
	}
	out := src
	if src.NativeW <= 0 || src.NativeH <= 0 || len(src.Pix) < src.NativeW*src.NativeH*4 {
		out.Black = true
		return out
	}
	dstW := src.NativeW
	if dstW > modelW {
		dstW = modelW
	}
	dstH := src.NativeH
	if src.NativeW != dstW {
		dstH = int(math.Round(float64(src.NativeH) * float64(dstW) / float64(src.NativeW)))
		if dstH < 1 {
			dstH = 1
		}
	}
	out.ModelW, out.ModelH = dstW, dstH
	if dstW == src.NativeW && dstH == src.NativeH {
		out.Pix = append([]byte(nil), src.Pix...)
	} else {
		out.Pix = bilinearBGRA(src.Pix, src.NativeW, src.NativeH, dstW, dstH)
	}
	out.Black = IsBlack(out.Pix)
	if src.NativeW > 0 && src.NativeH > 0 {
		out.CursorX = int(math.Round(float64(src.CursorX) * float64(dstW) / float64(src.NativeW)))
		out.CursorY = int(math.Round(float64(src.CursorY) * float64(dstH) / float64(src.NativeH)))
	}
	return out
}

func bilinearBGRA(src []byte, sw, sh, dw, dh int) []byte {
	dst := make([]byte, dw*dh*4)
	for y := 0; y < dh; y++ {
		fy := (float64(y)+0.5)*float64(sh)/float64(dh) - 0.5
		y0 := int(math.Floor(fy))
		y1 := y0 + 1
		wy := fy - float64(y0)
		if y0 < 0 {
			y0, wy = 0, 0
		}
		if y1 >= sh {
			y1 = sh - 1
		}
		if y0 >= sh {
			y0 = sh - 1
		}
		for x := 0; x < dw; x++ {
			fx := (float64(x)+0.5)*float64(sw)/float64(dw) - 0.5
			x0 := int(math.Floor(fx))
			x1 := x0 + 1
			wx := fx - float64(x0)
			if x0 < 0 {
				x0, wx = 0, 0
			}
			if x1 >= sw {
				x1 = sw - 1
			}
			if x0 >= sw {
				x0 = sw - 1
			}
			i00 := (y0*sw + x0) * 4
			i10 := (y0*sw + x1) * 4
			i01 := (y1*sw + x0) * 4
			i11 := (y1*sw + x1) * 4
			di := (y*dw + x) * 4
			for c := 0; c < 4; c++ {
				v := (1-wx)*(1-wy)*float64(src[i00+c]) +
					wx*(1-wy)*float64(src[i10+c]) +
					(1-wx)*wy*float64(src[i01+c]) +
					wx*wy*float64(src[i11+c])
				dst[di+c] = uint8(v + 0.5)
			}
		}
	}
	return dst
}

// blackLumaMax — порог «абсолютно чёрного» пикселя (сумма R+G+B). Кадр
// считается пустым, только если в нём вообще нет светлее этого.
const blackLumaMax = 24

// IsBlack reports empty, protected or failed frames.
// Пустой кадр (PrintWindow/DRM вернули нули) — это кадр без единого пикселя
// с заметной яркостью. Тёмная тема, консоль или тёмная игра содержат текст,
// рамки и блики — там всегда есть пиксели выше порога, поэтому 99 %-порог
// по доле тёмных пикселей больше не нужен (он ложно валил такие окна).
func IsBlack(pix []byte) bool {
	if len(pix) < 4 {
		return true
	}
	for p := 0; p+3 < len(pix); p += 4 {
		if int(pix[p])+int(pix[p+1])+int(pix[p+2]) > blackLumaMax {
			return false
		}
	}
	return true
}

// ModelToScreen maps a Policy click into virtual-screen pixels.
func ModelToScreen(f spec.Frame, x, y int) (int, int) {
	if f.ModelW <= 0 || f.ModelH <= 0 {
		return f.OriginX, f.OriginY
	}
	nx := int(math.Round(float64(x) * float64(f.NativeW) / float64(f.ModelW)))
	ny := int(math.Round(float64(y) * float64(f.NativeH) / float64(f.ModelH)))
	return f.OriginX + nx, f.OriginY + ny
}

// PreviewJPEG encodes a small thumbnail for the UI. Not stored in the ring.
func PreviewJPEG(f spec.Frame, maxW int) (spec.Still, error) {
	if maxW <= 0 {
		maxW = spec.PreviewMaxWidth
	}
	src := f
	if f.ModelW > 0 && f.ModelH > 0 && len(f.Pix) >= f.ModelW*f.ModelH*4 {
		src.NativeW, src.NativeH = f.ModelW, f.ModelH
	}
	thumb := Downscale(src, maxW)
	if thumb.ModelW <= 0 || thumb.ModelH <= 0 || len(thumb.Pix) < thumb.ModelW*thumb.ModelH*4 {
		return spec.Still{}, nil
	}
	img := image.NewRGBA(image.Rect(0, 0, thumb.ModelW, thumb.ModelH))
	for y := 0; y < thumb.ModelH; y++ {
		for x := 0; x < thumb.ModelW; x++ {
			i := (y*thumb.ModelW + x) * 4
			img.SetRGBA(x, y, color.RGBA{R: thumb.Pix[i+2], G: thumb.Pix[i+1], B: thumb.Pix[i], A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 55}); err != nil {
		return spec.Still{}, err
	}
	return spec.Still{MIME: "image/jpeg", Bytes: buf.Bytes()}, nil
}

// PreviewDataURL is the Wails-safe preview string.
func PreviewDataURL(f spec.Frame) string {
	st, err := PreviewJPEG(f, spec.PreviewMaxWidth)
	if err != nil || len(st.Bytes) == 0 {
		return ""
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(st.Bytes)
}
