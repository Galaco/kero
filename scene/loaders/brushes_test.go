package loader

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/galaco/bsp"
	"github.com/galaco/bsp/lumps"
	"github.com/galaco/kero/framework/event"
	"github.com/galaco/kero/messages"
)

// bspWithBrushes builds a BSP file with nothing but the given brushes, brush sides and planes
func bspWithBrushes(t *testing.T, brushes []lumps.Brush, sides []lumps.BrushSide, planes int) *bsp.File {
	t.Helper()
	var raw bytes.Buffer
	raw.WriteString("VBSP")
	binary.Write(&raw, binary.LittleEndian, int32(20))
	raw.Write(make([]byte, 64*16)) // lump directory
	binary.Write(&raw, binary.LittleEndian, int32(1))
	file, err := bsp.Read(bytes.NewReader(raw.Bytes()), bsp.ReadOptions{Profile: bsp.ProfileSDK2013})
	if err != nil {
		t.Fatalf("cannot build an empty BSP: %v", err)
	}
	if err := file.SetPlanes(make([]lumps.Plane, planes)); err != nil {
		t.Fatal(err)
	}
	if err := file.SetBrushSides(sides); err != nil {
		t.Fatal(err)
	}
	if err := file.SetBrushes(brushes); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestValidateBrushes(t *testing.T) {
	sides := []lumps.BrushSide{{PlaneNum: 0}, {PlaneNum: 1}, {PlaneNum: 2}}
	cases := map[string]struct {
		brushes []lumps.Brush
		sides   []lumps.BrushSide
		want    string
	}{
		"valid":                  {[]lumps.Brush{{FirstSide: 0, NumSides: 3}, {FirstSide: 1, NumSides: 2}, {FirstSide: 3, NumSides: 0}}, sides, ""},
		"no brushes":             {nil, nil, ""},
		"negative first side":    {[]lumps.Brush{{FirstSide: -1, NumSides: 2}}, sides, "brush 0 has sides -1 to 1, outside the 3 brush sides"},
		"negative side count":    {[]lumps.Brush{{FirstSide: 1, NumSides: -1}}, sides, "brush 0 has sides 1 to 0, outside the 3 brush sides"},
		"sides past the end":     {[]lumps.Brush{{FirstSide: 0, NumSides: 3}, {FirstSide: 2, NumSides: 2}}, sides, "brush 1 has sides 2 to 4, outside the 3 brush sides"},
		"overflowing side count": {[]lumps.Brush{{FirstSide: 2, NumSides: 1<<31 - 1}}, sides, "brush 0 has sides 2 to 2147483649, outside the 3 brush sides"},
		"plane past the end":     {[]lumps.Brush{{FirstSide: 0, NumSides: 1}}, append(sides, lumps.BrushSide{PlaneNum: 3}), "brush side 3 uses plane 3 of 3"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := validateBrushes(bspWithBrushes(t, c.brushes, c.sides, 3))
			if c.want == "" && err != nil {
				t.Errorf("got error %v, want none", err)
			}
			if c.want != "" && (err == nil || err.Error() != c.want) {
				t.Errorf("got error %v, want %q", err, c.want)
			}
		})
	}
}

// A map whose brushes refer outside their lumps fails to load, instead of crashing physics once it has loaded
func TestLoadBspMapRejectsMalformedBrushes(t *testing.T) {
	file := bspWithBrushes(t, []lumps.Brush{{FirstSide: 0, NumSides: 4}}, []lumps.BrushSide{{}}, 1)
	data, err := file.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "malformed.bsp")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	bus := event.NewDispatcher()
	var states []int
	event.RegisterTypedEvent(bus, func(e messages.LoadingLevelProgressEvent) { states = append(states, e.State) })

	level, ents, err := LoadBspMapWithContext(context.Background(), nil, bus, path)
	// Loading progress is queued for the main thread, at the end of its frame
	bus.ProcessPhase(event.PhasePostUpdate)

	if err == nil || !strings.Contains(err.Error(), "malformed BSP: brush 0 has sides 0 to 4") {
		t.Errorf("got error %v, want the malformed brush reported", err)
	}
	if level != nil || ents != nil {
		t.Errorf("got level %v and entities %v, want neither", level, ents)
	}
	if len(states) == 0 || states[len(states)-1] != messages.LoadingProgressStateError {
		t.Errorf("got loading states %v, want them to end in an error", states)
	}
}
