package main

import (
	"image"
	stddraw "image/draw"
	"image/jpeg"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
)

type resizeConfig struct {
	scale   float64
	quality int // 0-10, 0 is the worst quality, 10 is the best quality
}

func resizeImagesByScale(imageDirPath string, config resizeConfig, outputDirPath string) {
	filepath.WalkDir(imageDirPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if filepath.Ext(path) == ".png" || filepath.Ext(path) == ".jpg" || filepath.Ext(path) == ".jpeg" {
			relPath, _ := filepath.Rel(imageDirPath, path)
			resizeImageByScale(path, config, filepath.Join(outputDirPath, relPath))
		}
		return nil
	})
}

func resizeImageByScale(imagePath string, resizeConfig resizeConfig, outputPath string) {
	if _, err := os.Stat(filepath.Dir(outputPath)); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(outputPath), os.ModePerm); err != nil {
			log.Printf("create output dir failed: %v", err)
			return
		}
	}
	log.Printf("Resizing image: %s to %s by scale: %.2f quality: %d\n", imagePath, outputPath, resizeConfig.scale, resizeConfig.quality)

	input, err := os.Open(imagePath)
	if err != nil {
		log.Printf("open image failed: %v", err)
		return
	}
	defer input.Close()

	src, _, err := image.Decode(input)
	if err != nil {
		log.Printf("decode image failed: %v", err)
		return
	}

	w := src.Bounds().Max.X
	h := src.Bounds().Max.Y
	if resizeConfig.scale > 0 {
		w = int(float64(w) * resizeConfig.scale)
		h = int(float64(h) * resizeConfig.scale)
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))

	xdraw.NearestNeighbor.Scale(dst, dst.Rect, src, src.Bounds(), xdraw.Over, nil)

	output, err := os.Create(outputPath)
	if err != nil {
		log.Printf("create output failed: %v", err)
		return
	}
	defer output.Close()

	quality := clampQuality(resizeConfig.quality)
	ext := strings.ToLower(filepath.Ext(outputPath))
	if ext == ".jpg" || ext == ".jpeg" {
		if err := jpeg.Encode(output, dst, &jpeg.Options{Quality: jpegQuality(quality)}); err != nil {
			log.Printf("encode jpeg failed: %v", err)
		}
		return
	}

	compressed := quantizeRGBA(dst, quality)
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(output, compressed); err != nil {
		log.Printf("encode png failed: %v", err)
	}
}

func clampQuality(quality int) int {
	if quality < 0 {
		return 0
	}
	if quality > 10 {
		return 10
	}
	return quality
}

func jpegQuality(quality int) int {
	return 1 + quality*9
}

func quantizeRGBA(src *image.RGBA, quality int) *image.RGBA {
	if quality >= 10 {
		return src
	}

	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)
	stddraw.Draw(dst, bounds, src, bounds.Min, stddraw.Src)

	levels := 2 + quality*2
	if levels > 256 {
		levels = 256
	}
	step := 255
	if levels > 1 {
		step = 255 / (levels - 1)
	}
	if step < 1 {
		step = 1
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			offset := dst.PixOffset(x, y)
			dst.Pix[offset] = quantizeChannel(dst.Pix[offset], step)
			dst.Pix[offset+1] = quantizeChannel(dst.Pix[offset+1], step)
			dst.Pix[offset+2] = quantizeChannel(dst.Pix[offset+2], step)
		}
	}

	return dst
}

func quantizeChannel(value uint8, step int) uint8 {
	quantized := int(value)
	quantized = ((quantized + step/2) / step) * step
	if quantized > 255 {
		quantized = 255
	}
	return uint8(quantized)
}
