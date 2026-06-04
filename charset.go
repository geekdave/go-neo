package neo

// Charset selects the rune set used to draw rain characters.
type Charset int

const (
	CharsetKatakana Charset = iota // halfwidth katakana + digits (default)
	CharsetASCII                   // printable ASCII 0x21–0x7E
	CharsetBinary                  // '0' and '1' only
	CharsetHex                     // '0'–'9' and 'A'–'F'
	CharsetBraille                 // Unicode braille block U+2800–U+28FF
)

// katakanaGlyphs is the default character set: halfwidth katakana + digits.
const katakanaGlyphs = "ｦｧｨｩｪｫｬｭｮｯｰｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄﾅﾆﾇﾈﾉﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓﾔﾕﾖﾗﾘﾙﾚﾛﾜﾝ0123456789"

func charsetRunes(cs Charset) []rune {
	switch cs {
	case CharsetASCII:
		rs := make([]rune, 0, 94)
		for r := rune(0x21); r <= 0x7E; r++ {
			rs = append(rs, r)
		}
		return rs
	case CharsetBinary:
		return []rune("01")
	case CharsetHex:
		return []rune("0123456789ABCDEF")
	case CharsetBraille:
		rs := make([]rune, 0, 256)
		for r := rune(0x2800); r <= 0x28FF; r++ {
			rs = append(rs, r)
		}
		return rs
	default: // CharsetKatakana
		return []rune(katakanaGlyphs)
	}
}
