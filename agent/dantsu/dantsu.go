package dantsu

import (
	"bytes"
	"regexp"
	"strings"
)

var (
	imgRe  = regexp.MustCompile(`(?i)<img>[^<]*</img>`)
	tagRe  = regexp.MustCompile(`(?i)<(/?)(b|u|font)([^>]*)>`)
	attrRe = regexp.MustCompile(`(?i)([a-z-]+)\s*=\s*'([^']*)'`)
)

const (
	esc = 0x1b
	gs  = 0x1d
)

// Character sizes: GS ! n, high nibble is the width, low nibble the height.
var sizes = map[string]byte{
	"normal": 0x00,
	"tall":   0x01,
	"wide":   0x10,
	"big":    0x11,
}

// style is what the printer is set to while one line is written.
type style struct {
	bold      bool
	underline bool
	size      byte
	reverse   bool
	darkness  int
}

func b2i(v bool) byte {
	if v {
		return 1
	}
	return 0
}

// boldOn is the bold the printer should have: the line's own, or all of it on darker levels.
func (s style) boldOn() byte { return b2i(s.bold || s.darkness >= 1) }

func attrs(tag string) map[string]string {
	out := map[string]string{}
	for _, m := range attrRe.FindAllStringSubmatch(tag, -1) {
		out[strings.ToLower(m[1])] = strings.ToLower(strings.TrimSpace(m[2]))
	}
	return out
}

func darknessOf(level string) int {
	switch level {
	case "1":
		return 1
	case "2":
		return 2
	}
	return 0
}

// ToEscPos converts DantSu-style tagged text to ESC/POS bytes.
//
// Supported: [L] and [C] alignment; <b>, <u>; <font size='normal|tall|wide|big'>; <font color='bg-black'>
// (white on black); and a line holding only <font darkness='1|2'></font>, which makes the rest of the
// slip darker (1: all text bold, 2: bold and double strike). Images are left out. An older agent
// ignores every <font> tag, so a slip that uses them still prints, only smaller.
func ToEscPos(payload string) []byte {
	chunks := [][]byte{{esc, 0x40}}
	st := style{}
	started := false

	for _, rawLine := range strings.Split(payload, "\n") {
		text := imgRe.ReplaceAllString(rawLine, "")
		align := byte(0)
		switch {
		case strings.HasPrefix(text, "[C]"):
			align = 1
			text = text[3:]
		case strings.HasPrefix(text, "[R]"):
			align = 2
			text = text[3:]
		case strings.HasPrefix(text, "[L]"):
			text = text[3:]
		}

		// A line that only sets the darkness prints nothing.
		if open := tagRe.FindStringSubmatch(text); open != nil && open[1] == "" && strings.EqualFold(open[2], "font") {
			if level, ok := attrs(open[3])["darkness"]; ok && strings.TrimSpace(tagRe.ReplaceAllString(text, "")) == "" {
				st.darkness = darknessOf(level)
				if st.darkness >= 2 && !started {
					chunks = append(chunks, []byte{esc, 0x47, 1})
					started = true
				}
				continue
			}
		}

		chunks = append(chunks, []byte{esc, 0x61, align}, []byte{esc, 0x45, st.boldOn()})
		line := style{darkness: st.darkness}
		pos := 0
		for _, loc := range tagRe.FindAllStringSubmatchIndex(text, -1) {
			if loc[0] > pos {
				chunks = append(chunks, []byte(text[pos:loc[0]]))
			}
			pos = loc[1]
			closing := text[loc[2]:loc[3]] == "/"
			name := strings.ToLower(text[loc[4]:loc[5]])
			tag := text[loc[6]:loc[7]]
			switch name {
			case "b":
				line.bold = !closing
				chunks = append(chunks, []byte{esc, 0x45, line.boldOn()})
			case "u":
				line.underline = !closing
				chunks = append(chunks, []byte{esc, 0x2d, b2i(line.underline)})
			case "font":
				if closing {
					line.size, line.reverse = 0, false
				} else {
					a := attrs(tag)
					if v, ok := sizes[a["size"]]; ok {
						line.size = v
					}
					line.reverse = a["color"] == "bg-black"
				}
				chunks = append(chunks, []byte{gs, 0x21, line.size}, []byte{gs, 0x42, b2i(line.reverse)})
			}
		}
		if pos < len(text) {
			chunks = append(chunks, []byte(text[pos:]))
		}
		// The line feed is sent in the line's own size, then the printer goes back to plain text.
		chunks = append(chunks,
			[]byte("\n"),
			[]byte{gs, 0x21, 0x00, gs, 0x42, 0x00, esc, 0x2d, 0x00, esc, 0x45, st.boldOn()},
		)
	}

	chunks = append(chunks, []byte{gs, 0x56, 0x42, 0x00})
	return bytes.Join(chunks, nil)
}
