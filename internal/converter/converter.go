package converter

import (
	"fmt"
	"image"
	"path/filepath"
	"strings"
	"time"

	"github.com/disintegration/imaging"
	"os"
)

const (
	catalogWidth = 400
	catalogQual  = 80
	detailWidth  = 1600
	detailQual   = 85
)

// Run ejecuta el proceso de redimensionamiento
func Run(inputDir, outputDir string) error {
	// Crear salida si no existe
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("error creando directorio de salida: %v", err)
	}

	files, err := os.ReadDir(inputDir)
	if err != nil {
		return fmt.Errorf("error leyendo directorio de entrada: %v", err)
	}

	start := time.Now()
	processedCount := 0

	fmt.Printf("🖼️  Iniciando conversión: '%s' -> '%s'\n", inputDir, outputDir)

	for _, file := range files {
		if file.IsDir() || strings.HasPrefix(file.Name(), ".") {
			continue
		}

		ext := strings.ToLower(filepath.Ext(file.Name()))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			continue
		}

		inputPath := filepath.Join(inputDir, file.Name())
		if err := processImage(inputPath, outputDir, file.Name()); err != nil {
			fmt.Printf("❌ Error en %s: %v\n", file.Name(), err)
		} else {
			fmt.Printf("✅ Procesado: %s\n", file.Name())
			processedCount++
		}
	}

	fmt.Printf("✨ Conversión terminada. %d imágenes en %s.\n", processedCount, time.Since(start))
	return nil
}

func processImage(inputPath, outDir, fileName string) error {
	src, err := imaging.Open(inputPath, imaging.AutoOrientation(true))
	if err != nil {
		return err
	}

	baseName := strings.TrimSuffix(fileName, filepath.Ext(fileName))

	// 1. Detalle
	dstDetail := imaging.Resize(src, detailWidth, 0, imaging.Lanczos)
	detailName := fmt.Sprintf("%s_detalle.jpg", baseName)
	if err := saveImage(dstDetail, filepath.Join(outDir, detailName), detailQual); err != nil {
		return err
	}

	// 2. Catálogo
	dstCatalog := imaging.Resize(src, catalogWidth, 0, imaging.Lanczos)
	catalogName := fmt.Sprintf("%s_catalogo.jpg", baseName)
	if err := saveImage(dstCatalog, filepath.Join(outDir, catalogName), catalogQual); err != nil {
		return err
	}

	return nil
}

func saveImage(img image.Image, path string, quality int) error {
	return imaging.Save(img, path, imaging.JPEGQuality(quality))
}
