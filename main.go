package main

import (
	"os"
	"path/filepath"
)

func main() {
	wd, _ := os.Getwd()
	imageDirPath := filepath.Join(wd, "original")
	outputDirPath := filepath.Join(wd, "resized")
	config := resizeConfig{
		scale:   0.5,
		quality: 8,
	}
	resizeImagesByScale(imageDirPath, config, outputDirPath)
}
