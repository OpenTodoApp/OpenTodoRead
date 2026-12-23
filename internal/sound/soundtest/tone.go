// Package soundtest makes sound for the tests.
package soundtest

// Tone makes an MP3 of frames that say how loud they are and hold nothing to play: 24 ms each, 24 bytes.
func Tone(seconds float64, loud func(second float64) bool) []byte {
	const every = 0.024
	var out []byte
	for i := range int(seconds/every + 0.5) {
		f := make([]byte, 24)
		copy(f, []byte{0xff, 0xf3, 0x14, 0xc4})
		set := func(at, n, v int) {
			for b := range n {
				if v>>(n-1-b)&1 == 1 {
					f[(at+b)/8] |= 0x80 >> ((at + b) % 8)
				}
			}
		}
		gain := 90
		if loud(float64(i) * every) {
			gain = 190
		}
		set(41, 12, 40)
		set(41+21, 8, gain)
		out = append(out, f...)
	}
	return out
}
