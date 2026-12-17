package loader

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/galaco/bsp"
)

// readBsp parses a BSP, choosing the engine profile from its version. The version alone does not identify a dialect:
// version 21 is shared by CS:GO and L4D2, whose lump directories are laid out differently, so the CS:GO layout is
// tried first, then the L4D2 one.
func readBsp(reader io.Reader) (*bsp.File, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if len(data) < 8 {
		return nil, fmt.Errorf("file is too small to be a BSP")
	}

	var profiles []bsp.Profile
	switch version := int32(binary.LittleEndian.Uint32(data[4:8])); version {
	case 19, 20:
		profiles = []bsp.Profile{bsp.ProfileSDK2013}
	case 21:
		profiles = []bsp.Profile{bsp.ProfileCSGO, bsp.ProfileL4D2}
	default:
		return nil, fmt.Errorf("unsupported BSP version %d", version)
	}

	var errs []error
	for _, profile := range profiles {
		file, err := bsp.Read(bytes.NewReader(data), bsp.ReadOptions{Profile: profile})
		if err == nil {
			return file, nil
		}
		errs = append(errs, fmt.Errorf("%s: %w", profile, err))
	}
	return nil, errors.Join(errs...)
}

// pakfile exposes a BSP's embedded pakfile to the filesystem. A nil pakfile has no files, so registering one
// replaces the previous map's.
type pakfile struct {
	pak *bsp.Pakfile
}

// GetFile reads a file from the pakfile. Names are matched ignoring case and slash direction.
func (p pakfile) GetFile(filePath string) ([]byte, error) {
	return p.pak.ReadFile(filePath)
}
