package llm

import "strings"

const imageOmittedMark = "[image omitted — local model has no vision]"

// StripImages returns a copy of m without image_url parts. Text stays. When at
// least one image was removed, the second return is true and a short placeholder
// is appended so the model knows a picture was there.
//
// Local llama.cpp / Ollama text-only servers reject multimodal history with
// HTTP 500 ("image input is not supported") even when the current turn is text.
func StripImages(m Message) (Message, bool) {
	if !m.HasImages() && !m.HasVideo() {
		return m, false
	}
	out := m
	var b strings.Builder
	for _, p := range m.Parts {
		if p.Type == "image_url" || p.Type == "video_url" {
			continue
		}
		if p.Type == "text" && p.Text != "" {
			b.WriteString(p.Text)
		}
	}
	text := strings.TrimSpace(out.Content)
	if text == "" {
		text = strings.TrimSpace(b.String())
	}
	if text == "" {
		out.Content = imageOmittedMark
	} else if !strings.Contains(text, "[image omitted") {
		out.Content = text + "\n" + imageOmittedMark
	} else {
		out.Content = text
	}
	// Flat text is enough for OpenAI-compat servers that choke on image parts.
	out.Parts = nil
	return out, true
}

// StripImagesAll copies messages and strips image parts from each. n is how
// many messages had images removed.
func StripImagesAll(msgs []Message) (out []Message, n int) {
	out = make([]Message, len(msgs))
	for i, m := range msgs {
		stripped, hit := StripImages(m)
		out[i] = stripped
		if hit {
			n++
		}
	}
	return out, n
}
