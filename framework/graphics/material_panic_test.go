package graphics

import (
	"io"
	"testing"
)

// panickingFileSystem panics with a value that is not an error, as a parser given malformed data might
type panickingFileSystem struct{}

func (panickingFileSystem) GetFile(string) (io.Reader, error) {
	panic("malformed")
}

func TestLoadMaterialRecoversFromPanics(t *testing.T) {
	mat, err := LoadMaterial(panickingFileSystem{}, "materials/broken.vmt")
	if err == nil || mat != nil {
		t.Errorf("got %v, %v, want an error and no material", mat, err)
	}
}
