package output

type File struct {
	Name  string
	Path  string
	IsDir bool
}

type FileSystem interface {
	ReadDir(path string) ([]File, error)
}

/*
File = lista de ingredientes
/internal
/main.go

Node = plato terminado
*/
