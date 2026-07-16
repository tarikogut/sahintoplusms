package sms

// GSM 03.38 character set
var gsmCharset = map[rune]bool{
	'@': true, '£': true, '$': true, '¥': true, 'è': true, 'é': true,
	'ù': true, 'ì': true, 'ò': true, 'Ç': true, '\n': true, 'Ø': true,
	'ø': true, '\r': true, 'Å': true, 'å': true, 'Δ': true, '_': true,
	'Φ': true, 'Γ': true, 'Λ': true, 'Ω': true, 'Π': true, 'Ψ': true,
	'Σ': true, 'Θ': true, 'Ξ': true, 'Æ': true, 'æ': true, 'ß': true,
	'É': true, ' ': true, '!': true, '"': true, '#': true, '%': true,
	'&': true, '\'': true, '(': true, ')': true, '*': true, '+': true,
	',': true, '-': true, '.': true, '/': true, '0': true, '1': true,
	'2': true, '3': true, '4': true, '5': true, '6': true, '7': true,
	'8': true, '9': true, ':': true, ';': true, '<': true, '=': true,
	'>': true, '?': true, '¡': true, 'A': true, 'B': true, 'C': true,
	'D': true, 'E': true, 'F': true, 'G': true, 'H': true, 'I': true,
	'J': true, 'K': true, 'L': true, 'M': true, 'N': true, 'O': true,
	'P': true, 'Q': true, 'R': true, 'S': true, 'T': true, 'U': true,
	'V': true, 'W': true, 'X': true, 'Y': true, 'Z': true, 'Ä': true,
	'Ö': true, 'Ñ': true, 'Ü': true, '§': true, '¿': true, 'a': true,
	'b': true, 'c': true, 'd': true, 'e': true, 'f': true, 'g': true,
	'h': true, 'i': true, 'j': true, 'k': true, 'l': true, 'm': true,
	'n': true, 'o': true, 'p': true, 'q': true, 'r': true, 's': true,
	't': true, 'u': true, 'v': true, 'w': true, 'x': true, 'y': true,
	'z': true, 'ä': true, 'ö': true, 'ñ': true, 'ü': true, 'à': true,
}

const (
	gsmMaxCharsPerPart      = 160
	gsmMaxCharsPerPartMulti = 152
	unicodeMaxCharsPerPart      = 70
	unicodeMaxCharsPerPartMulti = 66
)

func IsUnicode(text string) bool {
	for _, r := range text {
		if _, ok := gsmCharset[r]; !ok {
			return true
		}
	}
	return false
}

func CountParts(text string) int {
	parts, _, _ := CountSMS(text)
	return parts
}

func CountSMS(text string) (parts int, isUnicode bool, charCount int) {
	charCount = len([]rune(text))
	isUnicode = IsUnicode(text)

	if !isUnicode {
		if charCount <= gsmMaxCharsPerPart {
			return 1, false, charCount
		}
		parts = (charCount + gsmMaxCharsPerPartMulti - 1) / gsmMaxCharsPerPartMulti
		return parts, false, charCount
	}

	if charCount <= unicodeMaxCharsPerPart {
		return 1, true, charCount
	}
	parts = (charCount + unicodeMaxCharsPerPartMulti - 1) / unicodeMaxCharsPerPartMulti
	return parts, true, charCount
}
