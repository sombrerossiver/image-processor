package processor

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Estructuras de datos (igual que antes)
type ArticuloRaw struct {
	Ref     string  `json:"ref"`
	Desc    string  `json:"desc"`
	DescExp string  `json:"desc_exp"`
	Medidas string  `json:"medidas"`
	Colores string  `json:"colores"`
	Pvp1    float64 `json:"pvp1"`
	Pagina  int     `json:"pagina"`
}

type ProductoWeb struct {
	ID          string   `json:"id"`
	Titulo      string   `json:"titulo"`
	Descripcion string   `json:"descripcion"`
	Medidas     []string `json:"medidas"`
	Colores     []string `json:"colores"`
	Precio      float64  `json:"precio"`
	Pagina      int      `json:"pagina"`
}

// Run ejecuta el procesamiento: Genera JSON y ahora también CSV
func Run(inputFile, outputFile string) error {
	// 1. Asegurar directorios
	if err := os.MkdirAll(filepath.Dir(outputFile), 0755); err != nil {
		return fmt.Errorf("error creando directorio destino: %v", err)
	}

	// 2. Leer entrada
	content, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("error leyendo archivo %s: %v", inputFile, err)
	}

	var datosRaw map[string][]ArticuloRaw
	var listaRaw []ArticuloRaw

	// Intentar leer como mapa o como array
	if err := json.Unmarshal(content, &datosRaw); err == nil {
		for _, lista := range datosRaw {
			listaRaw = append(listaRaw, lista...)
		}
	} else {
		_ = json.Unmarshal(content, &listaRaw)
	}

	// 3. Procesar y Limpiar (Lógica de negocio)
	mapaUnicos := make(map[string]ProductoWeb)
	var ordenIDs []string

	for _, art := range listaRaw {
		id := strings.TrimSpace(art.Ref)
		if id == "" {
			continue
		}
		if _, existe := mapaUnicos[id]; existe {
			continue
		}

		listaMedidas := limpiarTexto(art.Medidas, "-")
		listaColores := limpiarTexto(art.Colores, ",")

		descFinal := strings.TrimSpace(art.DescExp)
		if descFinal == "" {
			descFinal = strings.TrimSpace(art.Desc)
		}

		p := ProductoWeb{
			ID:          id,
			Titulo:      strings.TrimSpace(art.Desc),
			Descripcion: descFinal,
			Medidas:     listaMedidas,
			Colores:     listaColores,
			Precio:      art.Pvp1,
			Pagina:      art.Pagina,
		}

		mapaUnicos[id] = p
		ordenIDs = append(ordenIDs, id)
	}

	var productosWeb []ProductoWeb
	for _, id := range ordenIDs {
		productosWeb = append(productosWeb, mapaUnicos[id])
	}

	// 4. Guardar JSON (Igual que antes)
	jsonData, _ := json.MarshalIndent(productosWeb, "", "  ")
	if err := os.WriteFile(outputFile, jsonData, 0644); err != nil {
		return fmt.Errorf("error escribiendo JSON: %v", err)
	}

	// ---------------------------------------------------------
	// 5. NUEVO: Guardar CSV (Generamos el nombre cambiando la extensión)
	// ---------------------------------------------------------
	csvFile := strings.TrimSuffix(outputFile, filepath.Ext(outputFile)) + ".csv"
	if err := saveCSV(productosWeb, csvFile); err != nil {
		fmt.Printf("⚠️  Aviso: JSON guardado, pero falló el CSV: %v\n", err)
	} else {
		fmt.Printf("📋 Datos procesados. JSON y CSV guardados en %s\n", filepath.Dir(outputFile))
	}

	return nil
}

// Función auxiliar para escribir el CSV
func saveCSV(productos []ProductoWeb, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// Añadimos el BOM para que Excel reconozca acentos (UTF-8)
	f.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(f)
	// Usamos punto y coma para que Excel en español separe bien las columnas
	w.Comma = ';'

	// 1. Escribir Cabecera
	header := []string{"Referencia", "Título", "Descripción", "Medidas", "Colores", "Precio", "Página"}
	if err := w.Write(header); err != nil {
		return err
	}

	// 2. Escribir Filas
	for _, p := range productos {
		// Convertimos el precio a string cambiando punto por coma (formato español)
		precioStr := fmt.Sprintf("%.2f", p.Precio)
		precioStr = strings.Replace(precioStr, ".", ",", 1)

		record := []string{
			p.ID,
			p.Titulo,
			p.Descripcion,
			strings.Join(p.Medidas, ", "), // Une el array: "S, M, L"
			strings.Join(p.Colores, ", "), // Une el array: "Rojo, Azul"
			precioStr,
			fmt.Sprintf("%d", p.Pagina),
		}

		if err := w.Write(record); err != nil {
			return err
		}
	}

	w.Flush()
	return w.Error()
}

func limpiarTexto(textoRaw, separador string) []string {
	var resultado []string
	partes := strings.Split(textoRaw, separador)
	for _, p := range partes {
		clean := strings.TrimSpace(p)
		if clean != "" && clean != "UNICO" && clean != "UNICA" {
			resultado = append(resultado, clean)
		}
	}
	if len(resultado) == 0 && (strings.Contains(textoRaw, "UNIC") || textoRaw != "") {
		resultado = append(resultado, "Única")
	}
	return resultado
}
