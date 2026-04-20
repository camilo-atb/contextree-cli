package filesystem

import (
	"contextree/internal/ports/output"
	"os"
	"path/filepath"
)

type osReader struct{}

func NewOsReader() *osReader {
	return &osReader{}
}

// El adaptador dice: “Yo sé hablar con el sistema operativo”

func (r *osReader) ReadDir(path string) ([]output.File, error) {
	var filesR []output.File

	files, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	for _, f := range files {
		fullPath := filepath.Join(path, f.Name())

		file := output.File{
			Name:  f.Name(),
			Path:  fullPath,
			IsDir: f.IsDir(),
		}

		filesR = append(filesR, file)
	}

	return filesR, nil
}

/*
-> Caso de uso = chef
-> Adapter = alguien que trae ingredientes

El adapter dice:
“Aquí tienes los archivos de esta carpeta”
El caso de uso dice:
“Ok, con esto voy a construir el árbol completo”

Adapters NO piensan, solo ejecutan
Los Use cases SÍ piensan
*/
