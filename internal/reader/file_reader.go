package reader

import (
	"os"
	"strings"
)


type FileReader struct {
	filePath string
}

func NewFileReader(filePath string) *FileReader {
	return &FileReader{filePath: filePath}
}


func (fr *FileReader) Read() ([]string, error) {
	data, err := os.ReadFile(fr.filePath)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}