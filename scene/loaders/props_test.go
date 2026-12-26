package loader

import (
	"io"
	"testing"
)

// panickingFileSystem panics with a value that is not an error, as a parser given malformed data might
type panickingFileSystem struct{}

func (panickingFileSystem) GetFile(string) (io.Reader, error) {
	panic("malformed")
}

func TestAsyncLoadPropsRecoversFromPanics(t *testing.T) {
	props := asyncLoadProps(panickingFileSystem{}, []string{"models/a.mdl", "models/b.mdl"})
	if len(props) != 0 {
		t.Errorf("got %d props, want none", len(props))
	}
}
