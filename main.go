package main

import (
	"flag"
	"fmt"
	"github.com/sombrerossiver/image-processor/internal/converter"
	"github.com/sombrerossiver/image-processor/internal/processor"
	"github.com/sombrerossiver/image-processor/internal/uploader"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Definición de Subcomandos
	resizeCmd := flag.NewFlagSet("resize", flag.ExitOnError)
	processCmd := flag.NewFlagSet("process", flag.ExitOnError)
	uploadCmd := flag.NewFlagSet("upload", flag.ExitOnError)
	cleanCmd := flag.NewFlagSet("clean", flag.ExitOnError)
	pipelineCmd := flag.NewFlagSet("pipeline", flag.ExitOnError) // Nuevo: hace todo junto
	// Flags para Resize
	resizeIn := resizeCmd.String("in", "./entrada", "Carpeta origen imágenes")
	resizeOut := resizeCmd.String("out", "./salida", "Carpeta destino imágenes")

	// Flags para Process
	processIn := processCmd.String("in", "db_export.json", "Archivo JSON base de datos")
	processOut := processCmd.String("out", "./web/data.json", "Archivo JSON final web")

	// Flags para Upload
	uploadDir := uploadCmd.String("dir", "./salida", "Carpeta local a subir")
	uploadRemote := uploadCmd.String("remote", "catalogo-new", "Carpeta en R2")
	//Limpiear carpeta
	cleanFolder := cleanCmd.String("folder", "", "Carpeta específica a borrar (opcional)")

	// Flags para Pipeline (opcional, para automatizar todo de golpe)
	pipeImgIn := pipelineCmd.String("img-in", "./entrada", "Imágenes origen")
	pipeImgOut := pipelineCmd.String("img-out", "./salida", "Imágenes procesadas")
	pipeDbIn := pipelineCmd.String("db-in", "db_export.json", "DB origen")
	pipeDbOut := pipelineCmd.String("db-out", "./web/data.json", "DB web final")
	pipeRemote := pipelineCmd.String("remote", "catalogo-2026", "Carpeta R2")

	// Switch principal
	switch os.Args[1] {

	case "resize":
		resizeCmd.Parse(os.Args[2:])
		if err := converter.Run(*resizeIn, *resizeOut); err != nil {
			log.Fatalf("Error en resize: %v", err)
		}

	case "process":
		processCmd.Parse(os.Args[2:])
		if err := processor.Run(*processIn, *processOut); err != nil {
			log.Fatalf("Error en process: %v", err)
		}

	case "upload":
		uploadCmd.Parse(os.Args[2:])
		cfg := loadEnvConfig()
		if err := uploader.Run(cfg, *uploadDir, *uploadRemote); err != nil {
			log.Fatalf("Error en upload: %v", err)
		}
	case "clean":
		cleanCmd.Parse(os.Args[2:])
		cfg := loadEnvConfig()

		if err := uploader.DeleteRemote(cfg, *cleanFolder); err != nil {
			log.Fatalf("Error limpiando bucket: %v", err)
		}
	case "pipeline":
		pipelineCmd.Parse(os.Args[2:])
		fmt.Println("--- 1. INICIANDO RESIZE ---")
		if err := converter.Run(*pipeImgIn, *pipeImgOut); err != nil {
			log.Fatalf("Fallo en resize: %v", err)
		}

		fmt.Println("\n--- 2. INICIANDO PROCESS ---")
		if err := processor.Run(*pipeDbIn, *pipeDbOut); err != nil {
			log.Fatalf("Fallo en process: %v", err)
		}

		fmt.Println("\n--- 3. INICIANDO UPLOAD ---")
		cfg := loadEnvConfig()
		// Subimos lo que acabamos de generar en img-out
		if err := uploader.Run(cfg, *pipeImgOut, *pipeRemote); err != nil {
			log.Fatalf("Fallo en upload: %v", err)
		}

	default:
		printUsage()
		os.Exit(1)
	}
}

func loadEnvConfig() uploader.Config {
	// Lee variables de entorno del sistema
	// En Windows PowerShell: $env:R2_BUCKET="nombre"
	// En Linux/Mac: export R2_BUCKET="nombre"
	return uploader.Config{
		AccountID: os.Getenv("R2_ACCOUNT_ID"),
		AccessKey: os.Getenv("R2_ACCESS_KEY"),
		SecretKey: os.Getenv("R2_SECRET_KEY"),
		Bucket:    os.Getenv("R2_BUCKET"),
	}
}

func printUsage() {
	fmt.Println("Uso: webtool <comando> [flags]")
	fmt.Println("Comandos:")
	fmt.Println("  resize   - Redimensiona imágenes (-in, -out)")
	fmt.Println("  process  - Procesa JSON de base de datos (-in, -out)")
	fmt.Println("  upload   - Sube archivos a R2 (-dir, -remote)")
	fmt.Println("  clean    - BORRA todo el contenido del bucket remoto")
	fmt.Println("  pipeline - Ejecuta resize -> process -> upload en cadena")
}
