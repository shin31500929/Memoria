// Package imaging はアップロードされた写真を保存用に縮小・再圧縮する。
//
// 通常はフロントエンドがアップロード前に縮小・圧縮しているため、上限内の写真はそのまま保存する
// （二重に圧縮して画質を落とさないため）。上限を超えた写真だけをサーバー側で縮小し、JPEGで保存し直す。
package imaging

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // PNGのデコード用
	"net/http"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // WebPのデコード用
)

// ErrUnsupported は写真として扱えない形式・内容であることを表す。
var ErrUnsupported = errors.New("imaging: unsupported photo")

const (
	// MaxSourceDimension は受け付ける写真の縦横の最大ピクセル数。
	MaxSourceDimension = 12000
	// MaxSourcePixels は受け付ける写真の最大画素数。デコード時のメモリ使用量を抑える。
	MaxSourcePixels = 40_000_000
	// jpegQuality はサーバー側で再圧縮するときのJPEG品質。
	jpegQuality = 82
)

// Limits は保存する写真の上限。
type Limits struct {
	// MaxDimension は長辺の最大ピクセル数。
	MaxDimension int
	// MaxBytes は再圧縮せずに保存するファイルサイズの上限。
	MaxBytes int
}

var (
	// MemoryLimits は思い出ページの写真の上限（フロントは長辺1600pxで送る）。
	MemoryLimits = Limits{MaxDimension: 2048, MaxBytes: 1 << 20}
	// CollageLimits はコラージュの写真の上限（フロントは長辺1280pxで送る）。
	CollageLimits = Limits{MaxDimension: 1600, MaxBytes: 1 << 20}
	// BouquetLimits は花束の写真の上限（小さく表示されるため、フロントは長辺1024pxで送る）。
	BouquetLimits = Limits{MaxDimension: 1280, MaxBytes: 512 << 10}
)

// Result は保存する写真。
type Result struct {
	Data        []byte
	ContentType string
	Width       int
	Height      int
}

// Process は写真の形式を内容から判定し、上限を超えていれば縮小・再圧縮する。
func Process(data []byte, limits Limits) (Result, error) {
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return Result{}, ErrUnsupported
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > MaxSourceDimension || cfg.Height > MaxSourceDimension ||
		cfg.Width*cfg.Height > MaxSourcePixels {
		return Result{}, ErrUnsupported
	}

	if max(cfg.Width, cfg.Height) <= limits.MaxDimension && len(data) <= limits.MaxBytes {
		return Result{Data: data, ContentType: contentType, Width: cfg.Width, Height: cfg.Height}, nil
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Result{}, ErrUnsupported
	}
	w, h := fit(cfg.Width, cfg.Height, limits.MaxDimension)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	// 透過部分はJPEGで黒くならないよう白で埋める（フロントの縮小処理と同じ）。
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return Result{}, err
	}
	// 縮小が不要だったのに再圧縮で大きくなった場合は元の写真を使う。
	if w == cfg.Width && h == cfg.Height && buf.Len() >= len(data) {
		return Result{Data: data, ContentType: contentType, Width: cfg.Width, Height: cfg.Height}, nil
	}
	return Result{Data: buf.Bytes(), ContentType: "image/jpeg", Width: w, Height: h}, nil
}

// fit は縦横比を保ったまま長辺がmaxDimension以下になる大きさを返す。
func fit(width, height, maxDimension int) (int, int) {
	long := max(width, height)
	if long <= maxDimension {
		return width, height
	}
	w := max(1, (width*maxDimension+long/2)/long)
	h := max(1, (height*maxDimension+long/2)/long)
	return w, h
}
