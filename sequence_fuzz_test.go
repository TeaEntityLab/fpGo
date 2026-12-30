package fpgo

import (
	"bytes"
	"testing"
)

func FuzzSequence(f *testing.F) {
	f.Add([]byte{}, byte(0))
	f.Add([]byte{0, 1, 0, 0}, byte(0))
	f.Add([]byte("left:right"), byte(':'))
	f.Add(bytes.Repeat([]byte{255}, 129), byte(0))
	f.Fuzz(func(t *testing.T, data []byte, sep byte) {
		if len(data) > 4096 {
			t.Skip()
		}
		left, right := Break(func(v byte) bool { return v == sep }, data...)
		cut := bytes.IndexByte(data, sep)
		if cut < 0 {
			cut = len(data)
		}
		if !bytes.Equal(left, data[:cut]) || !bytes.Equal(right, data[cut:]) {
			t.Fatal("Break disagrees with first separator")
		}
		spaced := Intersperse(sep, data...)
		wantLen := 0
		if len(data) > 0 {
			wantLen = 2*len(data) - 1
		}
		if len(spaced) != wantLen {
			t.Fatalf("Intersperse length: got %d, want %d", len(spaced), wantLen)
		}
		restored := Unfold(func(i int) (int, byte, bool) {
			if i >= len(spaced) {
				return i, 0, false
			}
			if i > 0 && spaced[i-1] != sep {
				t.Fatal("missing separator")
			}
			return i + 2, spaced[i], true
		}, 0, len(data)+1)
		if !bytes.Equal(restored, data) {
			t.Fatal("Intersperse/Unfold round trip failed")
		}
		pick := func(v byte) (byte, bool) { return v ^ sep, v >= sep }
		first, ok := FindMap(pick, data...)
		all := FilterMap(pick, data...)
		if ok != (len(all) != 0) || (ok && first != all[0]) {
			t.Fatal("FindMap disagrees with FilterMap")
		}
	})
}
