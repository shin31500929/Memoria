package imaging

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand"
	"testing"
)

// noisyImage は圧縮しにくい（ファイルが大きくなる）画像を作る。
func noisyImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	r := rand.New(rand.NewSource(1))
	for i := range img.Pix {
		img.Pix[i] = uint8(r.Intn(256))
	}
	return img
}

func encodeJPEG(t *testing.T, img image.Image, q int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: q}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProcessKeepsSmallPhoto(t *testing.T) {
	data := encodeJPEG(t, image.NewRGBA(image.Rect(0, 0, 800, 600)), 80)
	res, err := Process(data, MemoryLimits)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(res.Data, data) || res.ContentType != "image/jpeg" {
		t.Fatalf("small photo should be stored as is")
	}
}

func TestProcessResizesLargePhoto(t *testing.T) {
	data := encodeJPEG(t, noisyImage(4000, 3000), 95)
	res, err := Process(data, MemoryLimits)
	if err != nil {
		t.Fatal(err)
	}
	if res.Width != 2048 || res.Height != 1536 {
		t.Fatalf("got %dx%d, want 2048x1536", res.Width, res.Height)
	}
	if len(res.Data) >= len(data) {
		t.Fatalf("resized photo should be smaller: %d >= %d", len(res.Data), len(data))
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(res.Data))
	if err != nil || cfg.Width != 2048 {
		t.Fatalf("stored data is not the resized JPEG: %v", err)
	}
}

func TestProcessBouquetLimits(t *testing.T) {
	data := encodeJPEG(t, noisyImage(1500, 2000), 90)
	res, err := Process(data, BouquetLimits)
	if err != nil {
		t.Fatal(err)
	}
	if res.Width != 960 || res.Height != 1280 {
		t.Fatalf("got %dx%d, want 960x1280", res.Width, res.Height)
	}
}

func TestProcessConvertsLargePNGToJPEG(t *testing.T) {
	img := noisyImage(1000, 1000)
	// 透過部分は白になる
	img.Set(0, 0, color.RGBA{})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	res, err := Process(buf.Bytes(), BouquetLimits)
	if err != nil {
		t.Fatal(err)
	}
	if res.ContentType != "image/jpeg" || len(res.Data) > buf.Len() {
		t.Fatalf("large PNG should be re-encoded as smaller JPEG (got %s, %d bytes)", res.ContentType, len(res.Data))
	}
	out, err := jpeg.Decode(bytes.NewReader(res.Data))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, b, _ := out.At(0, 0).RGBA(); r>>8 < 200 || g>>8 < 200 || b>>8 < 200 {
		t.Fatalf("transparent pixel should become white, got %d %d %d", r>>8, g>>8, b>>8)
	}
}

func TestProcessRejects(t *testing.T) {
	if _, err := Process([]byte("not an image"), MemoryLimits); err != ErrUnsupported {
		t.Fatalf("got %v, want ErrUnsupported", err)
	}
	// ヘッダーだけ巨大な画素数を名乗るPNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 8000, 8000))); err != nil {
		t.Fatal(err)
	}
	if _, err := Process(buf.Bytes(), MemoryLimits); err != ErrUnsupported {
		t.Fatalf("got %v, want ErrUnsupported for too many pixels", err)
	}
}

func TestFit(t *testing.T) {
	cases := []struct{ w, h, max, ww, wh int }{
		{4032, 3024, 1600, 1600, 1200},
		{3024, 4032, 1024, 768, 1024},
		{500, 400, 1024, 500, 400},
		{10000, 1, 100, 100, 1},
	}
	for _, c := range cases {
		if w, h := fit(c.w, c.h, c.max); w != c.ww || h != c.wh {
			t.Errorf("fit(%d,%d,%d)=%d,%d want %d,%d", c.w, c.h, c.max, w, h, c.ww, c.wh)
		}
	}
}
