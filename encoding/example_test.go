package encoding_test

import (
	"fmt"
	"io"
	"os"
	"strings"

	"recursiveai.org/go/onehtml/encoding"
)

func ExampleLookup() {
	e, ok := encoding.Lookup(" Latin1 ")
	fmt.Println(e, ok)
	_, ok = encoding.Lookup("not-an-encoding")
	fmt.Println(ok)
	// Output:
	// windows-1252 true
	// false
}

func ExampleFromContentType() {
	e, ok := encoding.FromContentType("text/html; charset=Shift_JIS")
	fmt.Println(e, ok)
	// Output: Shift_JIS true
}

func ExampleEncoding_Decode() {
	// A UTF-8 byte order mark overrides the label and is removed; the
	// stray 0xFF is not valid UTF-8 and becomes U+FFFD, counted once.
	res, err := encoding.Windows1252.Decode([]byte("\xef\xbb\xbfcaf\xc3\xa9 \xff"))
	if err != nil {
		panic(err)
	}
	fmt.Println(res.Encoding, res.BOMLength, res.Errors, res.Text)
	// The "é" is at text offset 3; its bytes start at offset 6 of the input.
	fmt.Println(res.Offsets.ByteOffset(3))
	// Output:
	// UTF-8 3 1 café �
	// 6
}

func ExampleEncoding_Decode_offsets() {
	e, _ := encoding.Lookup("shift_jis")
	// "ア" is one byte, 0xB1, in Shift_JIS and three bytes of UTF-8 text.
	res, _ := e.Decode([]byte("a\xb1b"))
	fmt.Println(res.Text, res.Offsets.ByteOffset(4), res.Offsets.TextOffset(2))
	// Output: aｱb 2 4
}

func ExampleEncoding_Encode() {
	e, _ := encoding.Lookup("windows-1252")
	// The euro sign is byte 0x80; U+0100 has no place in windows-1252 and
	// becomes a character reference, as HTML form submission does.
	fmt.Printf("%q\n", e.Encode("€ Ā"))
	// Output: "\x80 &#256;"
}

func ExampleDecoder_Reader() {
	e, _ := encoding.Lookup("euc-jp")
	src := e.Encode("日本語のテキスト")
	// Read one byte at a time: characters split between reads are joined.
	one := io.LimitReader(&slowReader{src}, int64(len(src)))
	text, _ := io.ReadAll(e.NewDecoder().Reader(one))
	fmt.Println(string(text))
	// Output: 日本語のテキスト
}

type slowReader struct{ b []byte }

func (s *slowReader) Read(p []byte) (int, error) {
	if len(s.b) == 0 {
		return 0, io.EOF
	}
	p[0], s.b = s.b[0], s.b[1:]
	return 1, nil
}

func ExampleDecoder_Writer() {
	w := encoding.UTF16LE.NewDecoder().Writer(os.Stdout)
	// "hé" in UTF-16LE, written in two pieces with a unit cut in half.
	w.Write([]byte{'h', 0, 0xE9})
	w.Write([]byte{0})
	w.Close()
	fmt.Println()
	// Output: hé
}

func ExampleEncoder_Writer() {
	e, _ := encoding.Lookup("iso-2022-jp")
	var sb strings.Builder
	w := e.NewEncoder().Writer(&sb)
	fmt.Fprint(w, "a日")
	fmt.Fprint(w, "本b")
	w.Close()
	fmt.Printf("%q\n", sb.String())
	// Output: "a\x1b$BF|K\\\x1b(Bb"
}

func ExampleAll() {
	n := 0
	for e := range encoding.All() {
		if e.Name() == "Big5" {
			fmt.Println("has Big5")
		}
		n++
	}
	fmt.Println(n)
	// Output:
	// has Big5
	// 40
}
