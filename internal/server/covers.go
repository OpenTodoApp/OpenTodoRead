package server

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // covers come as JPEG or PNG
	"net/http"
)

// Podcasts give a cover of up to 3000 by 3000 pixels, and a page shows many: the app asks for a small copy of each
// (OpenSpec change podcast-area).
const (
	// coverSide is how large a small copy is at most, twice what the largest cover on a page takes.
	coverSide = 640
	// mostPixels is the largest picture that is drawn again, the largest cover a podcast may have: a larger one goes as
	// it is. Few bytes can say many pixels, and decoding takes up to eight bytes of memory for each of a PNG, and about
	// fifteen for each of a progressive JPEG.
	mostPixels = 3000 * 3000
)

// smallImage serves the picture at u, already kept or just fetched as body, as its small copy, which is kept too.
func (s *Server) smallImage(w http.ResponseWriter, u, ct string, body []byte) error {
	s.covers.Lock() // one at a time: a large cover takes memory
	small, ok := smaller(body, coverSide)
	s.covers.Unlock()
	if !ok {
		return serveImage(w, ct, body)
	}
	return s.keepImage(w, smallName(u), "image/jpeg", small)
}

func smallName(u string) string { return u + " small" }

// smaller draws a picture again so that its longer side is side, as a JPEG on white. It says no to what is small
// already, is too large, or is not a JPEG or a PNG.
func smaller(body []byte, side int) ([]byte, bool) {
	size, _, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil || max(size.Width, size.Height) <= side || size.Width <= 0 || size.Height <= 0 || size.Width > mostPixels/size.Height {
		return nil, false
	}
	from, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, false
	}
	longer := max(size.Width, size.Height)
	out := image.NewRGBA(image.Rect(0, 0, max(1, size.Width*side/longer), max(1, size.Height*side/longer)))
	// The lines that make one line of the copy, on white: never the whole picture a second time.
	lines := image.NewRGBA(image.Rect(0, 0, size.Width, size.Height/out.Rect.Dy()+1))
	for y := range out.Rect.Dy() {
		top, bottom := y*size.Height/out.Rect.Dy(), (y+1)*size.Height/out.Rect.Dy()
		draw.Draw(lines, lines.Rect, image.White, image.Point{}, draw.Src)
		draw.Draw(lines, image.Rect(0, 0, size.Width, bottom-top), from, from.Bounds().Min.Add(image.Pt(0, top)), draw.Over)
		for x := range out.Rect.Dx() {
			out.SetRGBA(x, y, average(lines, image.Rect(x*size.Width/out.Rect.Dx(), 0, (x+1)*size.Width/out.Rect.Dx(), bottom-top)))
		}
	}
	var small bytes.Buffer
	if err := jpeg.Encode(&small, out, &jpeg.Options{Quality: 85}); err != nil {
		return nil, false
	}
	return small.Bytes(), true
}

// average is the middle colour of a part of a picture without transparency.
func average(of *image.RGBA, part image.Rectangle) color.RGBA {
	var r, g, b, n int
	for y := part.Min.Y; y < part.Max.Y; y++ {
		row := of.Pix[of.PixOffset(part.Min.X, y):of.PixOffset(part.Max.X, y)]
		for i := 0; i+3 < len(row); i += 4 {
			r, g, b, n = r+int(row[i]), g+int(row[i+1]), b+int(row[i+2]), n+1
		}
	}
	n = max(n, 1)
	return color.RGBA{uint8(r / n), uint8(g / n), uint8(b / n), 255} // #nosec G115 -- an average of bytes is a byte
}
