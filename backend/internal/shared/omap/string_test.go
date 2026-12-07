package omap

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"
)

// appendStringRef: bản appendString cũ (giải mã từng rune bằng utf8.DecodeRuneInString), giữ làm chuẩn so byte.
func appendStringRef(dst []byte, s string) []byte {
	dst = append(dst, '"')
	start := 0
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			if c >= 0x20 && c != '"' && c != '\\' {
				i++
				continue
			}
			dst = append(dst, s[start:i]...)
			switch c {
			case '"':
				dst = append(dst, '\\', '"')
			case '\\':
				dst = append(dst, '\\', '\\')
			case '\n':
				dst = append(dst, '\\', 'n')
			case '\r':
				dst = append(dst, '\\', 'r')
			case '\t':
				dst = append(dst, '\\', 't')
			case '\b':
				dst = append(dst, '\\', 'b')
			case '\f':
				dst = append(dst, '\\', 'f')
			default:
				dst = append(dst, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xf])
			}
			i++
			start = i
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			dst = append(dst, s[start:i]...)
			dst = append(dst, "\uFFFD"...)
			i += badLen(s[i:])
			start = i
			continue
		}
		i += size
	}
	dst = append(dst, s[start:]...)
	return append(dst, '"')
}

var stringCases = []string{
	"", "a", "abc", "Bồn cầu một khối TOTO MS885DT8 nắp êm",
	"Sơn Dulux Weathershield ngoại thất 5L - màu trắng sứ", "Thiết bị vệ sinh: Lavabo đặt bàn, vòi nóng lạnh",
	"emoji 😀🎉 và 中文 漢字", "<script>alert('x')</script> & co", "\u2028\u2029", "a\u2028b\u2029c",
	"\x00\x01\x1f\x7f", "tab\there\nnew\rline\b\f", "quote\" back\\slash /", "\uFFFD", "\xef\xbf\xbd",
	"\xff", "\xfe\xff", "\xc3", "\xc3(", "\xe1\xba", "\xe1\xba(", "\xe1\xbaa", "\xf0\x9f\x98", "\xf0\x9f\x98x",
	"\xed\xa0\x80", "\xed\x9f\xbf", "\xe0\x80\x80", "\xe0\xa0\x80", "\xf0\x80\x80\x80", "\xf0\x90\x80\x80",
	"\xf4\x8f\xbf\xbf", "\xf4\x90\x80\x80", "\xf5\x80\x80\x80", "\xc0\x80", "\xc1\xbf", "\xc2\x80", "\xdf\xbf",
	"\x80", "\xbf\x80", "ạ\x80ạ", "Việt\xffNam\xc3", "abc\xe1", "\xf1\x80\x80", "\xf3\xbf\xbf\xbf",
	strings.Repeat("Đường ống PPR Ø25 ", 50), strings.Repeat("a", 33) + "\"" + strings.Repeat("ố", 17),
}

func TestAppendStringSameAsOld(t *testing.T) {
	for _, s := range stringCases {
		want := appendStringRef([]byte("x"), s)
		got := appendString([]byte("x"), s)
		if !bytes.Equal(got, want) {
			t.Errorf("%q:\n got %q\nwant %q", s, got, want)
		}
	}
	// mọi chuỗi 1..3 byte gồm các byte biên (điều khiển, ASCII, đầu / thân UTF-8 các loại)
	edge := []byte{0x00, 0x1f, 0x20, '"', '\\', 'a', 0x7f, 0x80, 0x8f, 0x90, 0x9f, 0xa0, 0xbf, 0xc0, 0xc1, 0xc2,
		0xdf, 0xe0, 0xe1, 0xec, 0xed, 0xee, 0xef, 0xf0, 0xf1, 0xf3, 0xf4, 0xf5, 0xff}
	var b [4]byte
	var rec func(n, depth int)
	rec = func(n, depth int) {
		if depth == n {
			s := string(b[:n])
			if want, got := appendStringRef(nil, s), appendString(nil, s); !bytes.Equal(got, want) {
				t.Fatalf("%q:\n got %q\nwant %q", s, got, want)
			}
			return
		}
		for _, c := range edge {
			b[depth] = c
			rec(n, depth+1)
		}
	}
	for n := 1; n <= 4; n++ {
		rec(n, 0)
	}
	// nhánh 8 byte: mọi cặp byte liền nhau ở mọi vị trí trong chuỗi ASCII dài 11
	s := []byte("abcdefghijk")
	for p := 0; p+1 < len(s); p++ {
		for b1 := 0; b1 < 256; b1++ {
			for b2 := 0; b2 < 256; b2++ {
				s[p], s[p+1] = byte(b1), byte(b2)
				if want, got := appendStringRef(nil, string(s)), appendString(nil, string(s)); !bytes.Equal(got, want) {
					t.Fatalf("%q:\n got %q\nwant %q", s, got, want)
				}
			}
		}
		s[p], s[p+1] = 'a', 'a'
	}
}

func FuzzAppendString(f *testing.F) {
	for _, s := range stringCases {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if want, got := appendStringRef(nil, s), appendString(nil, s); !bytes.Equal(got, want) {
			t.Fatalf("%q:\n got %q\nwant %q", s, got, want)
		}
	})
}

var benchStrings = func() []string {
	base := []string{
		"Bồn cầu một khối TOTO MS885DT8 nắp đóng êm", "Sơn nội thất Dulux EasyClean lau chùi vượt trội",
		"Lavabo đặt bàn", "Vòi sen tắm nóng lạnh", "Điều hoà treo tường Daikin 1 chiều 9000BTU",
		"Gạch ốp lát 60x60 men bóng", "cái", "bộ", "m²", "SP-000123", "https://pro.dezon.vn/files/a/b.jpg",
		"2026-12-06T08:00:00.000Z", "Thiết bị vệ sinh", "Phụ kiện", "Hạng mục 1.2.3 - Phòng tắm tầng 2",
	}
	out := make([]string, 0, 1500)
	for i := 0; i < 100; i++ {
		out = append(out, base...)
	}
	return out
}()

func benchAppend(b *testing.B, fn func([]byte, string) []byte) {
	buf := make([]byte, 0, 1<<20)
	n := 0
	for _, s := range benchStrings {
		n += len(s)
	}
	b.SetBytes(int64(n))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf = buf[:0]
		for _, s := range benchStrings {
			buf = fn(buf, s)
		}
	}
}

func BenchmarkAppendStringOld(b *testing.B) { benchAppend(b, appendStringRef) }
func BenchmarkAppendStringNew(b *testing.B) { benchAppend(b, appendString) }
