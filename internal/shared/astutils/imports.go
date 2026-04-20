package astutils

import (
	"go/parser"
	"go/token"
	"strings"
)

func GetImports(path string) ([]string, error) {
	fset := token.NewFileSet()

	node, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}

	var imports []string

	for _, imp := range node.Imports {
		imports = append(imports, strings.Trim(imp.Path.Value, `"`))
	}

	return imports, nil
}
