package content

import "testing"

func TestVideoID(t *testing.T) {
	for address, want := range map[string]string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=42s":     "dQw4w9WgXcQ",
		"https://m.youtube.com/watch?list=PL1&v=dQw4w9WgXcQ":    "dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ?si=x":                     "dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ":            "dQw4w9WgXcQ",
		"https://youtube.com/live/dQw4w9WgXcQ/":                 "dQw4w9WgXcQ",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ%22onload":  "",
		"https://www.youtube.com/watch":                         "",
		"https://www.youtube.com/@veritasium":                   "",
		"https://youtube.com.example.org/watch?v=dQw4w9WgXcQ":   "",
		"javascript://www.youtube.com/watch?v=dQw4w9WgXcQ":      "",
		"https://youtu.be/dQw4w9WgXcQ/more":                     "",
		"https://www.youtube.com/channel/UCHnyfMqiRRG1u-2MsSQL": "",
	} {
		if got := VideoID(address); got != want {
			t.Errorf("%s: %q, want %q", address, got, want)
		}
	}
}
