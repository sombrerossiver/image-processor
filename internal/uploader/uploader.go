package uploader

import (
	"context"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"bufio"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type Config struct {
	AccountID string
	AccessKey string
	SecretKey string
	Bucket    string
}

// Run inicia la subida a R2
func Run(cfg Config, localFolder, remoteFolder string) error {
	if cfg.AccountID == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return fmt.Errorf("faltan credenciales R2 (AccountID, AccessKey o SecretKey)")
	}

	r2Endpoint := fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.AccountID)

	awsCfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")),
		config.WithRegion("auto"),
	)
	if err != nil {
		return err
	}

	s3Client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(r2Endpoint)
	})

	uploader := manager.NewUploader(s3Client)
	files, err := os.ReadDir(localFolder)
	if err != nil {
		return fmt.Errorf("no se encuentra carpeta local: %v", err)
	}

	fmt.Printf("🚀 Iniciando subida: '%s' -> R2 Bucket '%s'/%s\n", localFolder, cfg.Bucket, remoteFolder)

	maxWorkers := 20
	var wg sync.WaitGroup
	sem := make(chan struct{}, maxWorkers)
	start := time.Now()
	count := 0

	for _, file := range files {
		if file.IsDir() || strings.HasPrefix(file.Name(), ".") {
			continue
		}

		wg.Add(1)
		count++

		go func(fileName string) {
			defer wg.Done()
			sem <- struct{}{}        // Adquirir
			defer func() { <-sem }() // Liberar

			localPath := filepath.Join(localFolder, fileName)
			remoteKey := fmt.Sprintf("%s/%s", remoteFolder, fileName) // Sin slash inicial extra

			err := uploadFile(uploader, cfg.Bucket, localPath, remoteKey)
			if err != nil {
				fmt.Printf("❌ Error subiendo %s: %v\n", fileName, err)
			} else {
				fmt.Printf("☁️  Subido: %s\n", fileName)
			}
		}(file.Name())
	}

	wg.Wait()
	fmt.Printf("🎉 Subida terminada. %d archivos en %s.\n", count, time.Since(start))
	return nil
}

func uploadFile(uploader *manager.Uploader, bucket, filePath, key string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	ext := filepath.Ext(filePath)
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	_, err = uploader.Upload(context.TODO(), &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(contentType),
	})

	return err
}

// DeleteRemote borra todo el bucket O solo una carpeta específica
func DeleteRemote(cfg Config, targetFolder string) error {
	// 1. Configurar Cliente
	r2Endpoint := fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.AccountID)
	awsCfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")),
		config.WithRegion("auto"),
	)
	if err != nil {
		return err
	}
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) { o.BaseEndpoint = aws.String(r2Endpoint) })

	// 2. Determinar el prefijo (carpeta)
	prefix := ""
	confirmMsg := ""

	if targetFolder != "" {
		// Aseguramos que termine en "/" para no borrar cosas parecidas (ej: "foto" no borre "fotografia")
		if !strings.HasSuffix(targetFolder, "/") {
			targetFolder += "/"
		}
		prefix = targetFolder
		confirmMsg = fmt.Sprintf("la CARPETA '%s'", prefix)
	} else {
		confirmMsg = "TODO EL BUCKET (Peligro total)"
	}

	// 3. Confirmación de seguridad
	fmt.Printf("⚠️  ATENCIÓN: Vas a borrar %s en '%s'.\n", confirmMsg, cfg.Bucket)
	fmt.Print("Escribe 'BORRAR' para confirmar: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	if scanner.Text() != "BORRAR" {
		fmt.Println("Operación cancelada.")
		return nil
	}

	fmt.Printf("🗑️  Buscando y borrando objetos con prefijo: '%s'...\n", prefix)

	// 4. Bucle de borrado
	deletedCount := 0
	for {
		input := &s3.ListObjectsV2Input{
			Bucket: aws.String(cfg.Bucket),
		}
		// Si hay carpeta, filtramos por prefijo
		if prefix != "" {
			input.Prefix = aws.String(prefix)
		}

		listOutput, err := client.ListObjectsV2(context.TODO(), input)
		if err != nil {
			return fmt.Errorf("error listando: %v", err)
		}

		if len(listOutput.Contents) == 0 {
			if deletedCount == 0 {
				fmt.Println("🤷‍♂️ No se encontró nada para borrar.")
			}
			break
		}

		var objectIds []types.ObjectIdentifier
		for _, item := range listOutput.Contents {
			objectIds = append(objectIds, types.ObjectIdentifier{Key: item.Key})
		}

		_, err = client.DeleteObjects(context.TODO(), &s3.DeleteObjectsInput{
			Bucket: aws.String(cfg.Bucket),
			Delete: &types.Delete{Objects: objectIds},
		})
		if err != nil {
			return fmt.Errorf("error borrando lote: %v", err)
		}

		deletedCount += len(objectIds)
		fmt.Printf("🔥 Borrados %d objetos...\n", deletedCount)
	}

	fmt.Println("✅ Limpieza completada.")
	return nil
}
