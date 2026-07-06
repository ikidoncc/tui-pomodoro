package ui

import "strings"

var asciiDigits = map[rune][5]string{
	'0': {
		" ▄▀▀▄ ",
		" █  █ ",
		" █  █ ",
		" █  █ ",
		" ▀▄▄▀ ",
	},
	'1': {
		" ▄█  ",
		"  █  ",
		"  █  ",
		"  █  ",
		" ▄█▄ ",
	},
	'2': {
		" █▀▀█ ",
		"    █ ",
		" ▄▄▄▀ ",
		" █    ",
		" █▄▄▄ ",
	},
	'3': {
		" █▀▀█ ",
		"    █ ",
		" ▀▀▀▄ ",
		"    █ ",
		" █▄▄█ ",
	},
	'4': {
		" █  █ ",
		" █  █ ",
		" █▄▄█ ",
		"    █ ",
		"    █ ",
	},
	'5': {
		" █▀▀▀█ ",
		" █     ",
		" ▀▀▀▀▄ ",
		"     █ ",
		" ▀▄▄▄▀ ",
	},
	'6': {
		" ▄▀▀▄ ",
		" █    ",
		" █▀▀▄ ",
		" █  █ ",
		" ▀▄▄▀ ",
	},
	'7': {
		" █▀▀▀█ ",
		"    █  ",
		"   █   ",
		"  █    ",
		" █     ",
	},
	'8': {
		" ▄▀▀▄ ",
		" █▄▄█ ",
		" ▄▀▀▄ ",
		" █  █ ",
		" ▀▄▄▀ ",
	},
	'9': {
		" ▄▀▀▄ ",
		" █  █ ",
		" ▀▀▀█ ",
		"    █ ",
		" ▀▄▄▀ ",
	},
	':': {
		"   ",
		" ▄ ",
		"   ",
		" ▄ ",
		"   ",
	},
}

// RenderBigTime converts a string like "25:00" into large ASCII digit art
func RenderBigTime(timeStr string) string {
	var lines [5]string

	for _, ch := range timeStr {
		glyph, ok := asciiDigits[ch]
		if !ok {
			// Fallback space
			for i := 0; i < 5; i++ {
				lines[i] += "  "
			}
			continue
		}

		for i := 0; i < 5; i++ {
			lines[i] += glyph[i] + " "
		}
	}

	return strings.Join(lines[:], "\n")
}
