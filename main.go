package main

import (
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

type resizeConfig struct {
	scale               float64
	pngCompressionLevel png.CompressionLevel
}

func main() {
	wd, _ := os.Getwd()
	imageDirPath := filepath.Join(wd, "original")
	outputDirPath := filepath.Join(wd, "resized")
	config := resizeConfig{
		scale:               0.5,
		pngCompressionLevel: png.BestCompression,
	}
	resizeImagesByScale(imageDirPath, config, outputDirPath)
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
		os.MkdirAll(filepath.Dir(outputPath), os.ModePerm)
	}
	log.Printf("Resizing image: %s to %s by scale: %.2f\n", imagePath, outputPath, resizeConfig.scale)

	input, _ := os.Open(imagePath)
	defer input.Close()

	output, _ := os.Create(outputPath)
	defer output.Close()

	// Decode the image (from PNG to image.Image):
	src, _ := png.Decode(input)

	// Set the expected size that you want:
	w := src.Bounds().Max.X
	h := src.Bounds().Max.Y
	if resizeConfig.scale > 0 {
		w = int(float64(w) * resizeConfig.scale)
		h = int(float64(h) * resizeConfig.scale)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))

	// Resize:
	draw.NearestNeighbor.Scale(dst, dst.Rect, src, src.Bounds(), draw.Over, nil)

	// Encode to `output`:
	encoder := png.Encoder{
		CompressionLevel: resizeConfig.pngCompressionLevel,
	}
	encoder.Encode(output, dst)
}
