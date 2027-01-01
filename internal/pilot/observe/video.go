package observe

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"

	"notcursor.ai/app/internal/pilot/spec"
)

// VideoMJPEG packs recent BGRA frames into an AVI MJPEG clip for the P6 boundary.
func VideoMJPEG(obs spec.Observation) ([]byte, error) {
	frames := burstFrames(obs)
	if len(frames) == 0 {
		return nil, nil
	}
	jpegs := make([][]byte, 0, len(frames))
	w, h := obs.Frame.ModelW, obs.Frame.ModelH
	for _, fr := range frames {
		st, err := JPEG(fr, 80)
		if err != nil {
			return nil, err
		}
		if len(st.Bytes) == 0 {
			continue
		}
		jpegs = append(jpegs, st.Bytes)
		if fr.ModelW > 0 {
			w, h = fr.ModelW, fr.ModelH
		}
	}
	if len(jpegs) == 0 || w <= 0 || h <= 0 {
		return nil, nil
	}
	return writeAVI(jpegs, w, h, 10), nil
}

// VideoDataURL is a data:video/x-msvideo URL for llm.UserVideo.
func VideoDataURL(obs spec.Observation) (string, error) {
	raw, err := VideoMJPEG(obs)
	if err != nil || len(raw) == 0 {
		return "", err
	}
	return "data:video/x-msvideo;base64," + base64.StdEncoding.EncodeToString(raw), nil
}

func burstFrames(obs spec.Observation) []spec.Frame {
	out := make([]spec.Frame, 0, 4)
	for _, pix := range obs.RecentPix {
		if len(pix) == 0 {
			continue
		}
		fr := obs.Frame
		fr.Pix = pix
		out = append(out, fr)
	}
	if len(obs.Frame.Pix) > 0 {
		out = append(out, obs.Frame)
	}
	if len(out) > 8 {
		out = out[len(out)-8:]
	}
	return out
}

func writeAVI(frames [][]byte, w, h, fps int) []byte {
	if fps <= 0 {
		fps = 10
	}
	var movi bytes.Buffer
	movi.WriteString("movi")
	offsets := make([]uint32, len(frames))
	sizes := make([]uint32, len(frames))
	pos := uint32(4)
	maxChunk := 0
	for i, jpg := range frames {
		chunk := jpg
		if len(chunk)%2 == 1 {
			chunk = append(append([]byte(nil), jpg...), 0)
		}
		offsets[i] = pos
		sizes[i] = uint32(len(jpg))
		movi.WriteString("00dc")
		_ = binary.Write(&movi, binary.LittleEndian, uint32(len(chunk)))
		movi.Write(chunk)
		pos += 8 + uint32(len(chunk))
		if len(chunk) > maxChunk {
			maxChunk = len(chunk)
		}
	}
	moviBytes := movi.Bytes()

	var hdrl bytes.Buffer
	hdrl.WriteString("hdrl")
	avih := make([]byte, 56)
	binary.LittleEndian.PutUint32(avih[0:], uint32(1000000/fps))
	binary.LittleEndian.PutUint32(avih[12:], 0x10)
	binary.LittleEndian.PutUint32(avih[16:], uint32(len(frames)))
	binary.LittleEndian.PutUint32(avih[24:], 1)
	binary.LittleEndian.PutUint32(avih[28:], uint32(maxChunk))
	binary.LittleEndian.PutUint32(avih[32:], uint32(w))
	binary.LittleEndian.PutUint32(avih[36:], uint32(h))
	writeChunk(&hdrl, "avih", avih)

	var strl bytes.Buffer
	strl.WriteString("strl")
	strh := make([]byte, 56)
	copy(strh[0:], "vids")
	copy(strh[4:], "MJPG")
	binary.LittleEndian.PutUint32(strh[20:], 1)
	binary.LittleEndian.PutUint32(strh[24:], uint32(fps))
	binary.LittleEndian.PutUint32(strh[32:], uint32(len(frames)))
	binary.LittleEndian.PutUint32(strh[36:], uint32(maxChunk))
	binary.LittleEndian.PutUint32(strh[40:], 0xffffffff)
	writeChunk(&strl, "strh", strh)
	strf := make([]byte, 40)
	binary.LittleEndian.PutUint32(strf[0:], 40)
	binary.LittleEndian.PutUint32(strf[4:], uint32(w))
	binary.LittleEndian.PutUint32(strf[8:], uint32(h))
	binary.LittleEndian.PutUint16(strf[12:], 1)
	binary.LittleEndian.PutUint16(strf[14:], 24)
	copy(strf[16:], "MJPG")
	binary.LittleEndian.PutUint32(strf[20:], uint32(w*h*3))
	writeChunk(&strl, "strf", strf)
	writeList(&hdrl, strl.Bytes())

	var idx bytes.Buffer
	for i := range frames {
		idx.WriteString("00dc")
		_ = binary.Write(&idx, binary.LittleEndian, uint32(0x10))
		_ = binary.Write(&idx, binary.LittleEndian, offsets[i])
		_ = binary.Write(&idx, binary.LittleEndian, sizes[i])
	}

	var body bytes.Buffer
	body.WriteString("AVI ")
	writeList(&body, hdrl.Bytes())
	writeList(&body, moviBytes)
	writeChunk(&body, "idx1", idx.Bytes())

	var out bytes.Buffer
	out.WriteString("RIFF")
	_ = binary.Write(&out, binary.LittleEndian, uint32(body.Len()))
	out.Write(body.Bytes())
	return out.Bytes()
}

func writeChunk(b *bytes.Buffer, fourcc string, data []byte) {
	b.WriteString(fourcc)
	_ = binary.Write(b, binary.LittleEndian, uint32(len(data)))
	b.Write(data)
	if len(data)%2 == 1 {
		b.WriteByte(0)
	}
}

func writeList(b *bytes.Buffer, data []byte) {
	b.WriteString("LIST")
	_ = binary.Write(b, binary.LittleEndian, uint32(len(data)))
	b.Write(data)
}
