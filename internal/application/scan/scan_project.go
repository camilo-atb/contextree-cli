package scan

import (
	"contextree/internal/domain"
	"contextree/internal/ports/output"
	"path/filepath"
)

type scanProject struct {
	fs output.FileSystem
} // scan no sabe recorrer directorios; scan solo se encarga de construir el árbol

func NewScanProject(fs output.FileSystem) *scanProject {
	return &scanProject{fs: fs}
}

func (s *scanProject) BuildNode(path string, ignore []string, depth int) domain.Node {
	files, _ := s.fs.ReadDir(path)

	node := domain.Node{
		Name:     filepath.Base(path),
		Path:     path,
		IsDir:    true,
		Children: []domain.Node{},
	}

	if depth == 0 {
		return node
	}

	for _, f := range files {

		if shouldIgnore(f.Name, ignore) {
			continue
		}

		if f.IsDir {
			nextDepth := depth
			if depth > 0 {
				nextDepth = depth - 1
			}

			child := s.BuildNode(f.Path, ignore, nextDepth)
			node.Children = append(node.Children, child)
		} else {
			node.Children = append(node.Children, domain.Node{
				Name:  f.Name,
				Path:  f.Path,
				IsDir: false,
			})
		}
	}

	return node
}

func (s *scanProject) Execute(config Config) (domain.Tree, error) {
	root := s.BuildNode(config.Path, config.Ignore, config.Depth)
	return domain.Tree{Root: root}, nil
}

func shouldIgnore(name string, ignore []string) bool {
	for _, ig := range ignore {
		if name == ig {
			return true
		}
	}
	return false
}

// scan devuelve la data, y el renderer decide el formato
// scan construye el árbol, pero puede variar cómo lo construye (depth, ignore, json)
// --depth  VA en el scan (aquí) porque afecta cómo se construye el árbol
// --json NO VA en el scan porque afecta cómo se muestra
