package observe

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"

	"notcursor.ai/app/internal/pilot/spec"
)

// PNG encodes a model-size BGRA frame for the vision boundary.
func PNG(f spec.Frame) (spec.Still, error) {
	w, h := f.ModelW, f.ModelH
	if w <= 0 || h <= 0 || len(f.Pix) < w*h*4 {
		return spec.Still{}, nil
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			img.SetRGBA(x, y, color.RGBA{R: f.Pix[i+2], G: f.Pix[i+1], B: f.Pix[i], A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return spec.Still{}, err
	}
	return spec.Still{MIME: "image/png", Bytes: buf.Bytes()}, nil
}

// JPEG encodes a still for the realtime vision boundary. Ring stays BGRA.
func JPEG(f spec.Frame, quality int) (spec.Still, error) {
	if quality <= 0 {
		quality = 80
	}
	w, h := f.ModelW, f.ModelH
	if w <= 0 || h <= 0 || len(f.Pix) < w*h*4 {
		return spec.Still{}, nil
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			img.SetRGBA(x, y, color.RGBA{R: f.Pix[i+2], G: f.Pix[i+1], B: f.Pix[i], A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return spec.Still{}, err
	}
	return spec.Still{MIME: "image/jpeg", Bytes: buf.Bytes()}, nil
}

// DataURL is a PNG data URL for llm.UserMultimodal.
func DataURL(f spec.Frame) (string, error) {
	return DataURLMode(f, spec.ModeUI)
}

// DataURLMode uses PNG in ui and JPEG q80 in realtime.
func DataURLMode(f spec.Frame, mode spec.Mode) (string, error) {
	var st spec.Still
	var err error
	if mode == spec.ModeRealtime {
		st, err = JPEG(f, 80)
	} else {
		st, err = PNG(f)
	}
	if err != nil || len(st.Bytes) == 0 {
		return "", err
	}
	return "data:" + st.MIME + ";base64," + base64.StdEncoding.EncodeToString(st.Bytes), nil
}

// BurstURLs encodes the current frame plus up to 3 previous BGRA stills.
func BurstURLs(obs spec.Observation) ([]string, error) {
	cur, err := DataURLMode(obs.Frame, obs.Mode)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, 4)
	for i := len(obs.RecentPix) - 1; i >= 0 && len(out) < 3; i-- {
		prev := obs.Frame
		prev.Pix = obs.RecentPix[i]
		u, err := DataURLMode(prev, obs.Mode)
		if err != nil || u == "" {
			continue
		}
		out = append(out, u)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out, nil
}
