package physics

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/galaco/bsp"
	"github.com/galaco/bsp/lumps"
	"github.com/galaco/kero/framework/graphics"
	"github.com/galaco/kero/framework/scene"
	"github.com/go-gl/mathgl/mgl32"
)

// cubePlanes bound the 32 unit cube centred on the origin
func cubePlanes() []lumps.Plane {
	return []lumps.Plane{
		{Normal: mgl32.Vec3{1, 0, 0}, Distance: 16},
		{Normal: mgl32.Vec3{-1, 0, 0}, Distance: 16},
		{Normal: mgl32.Vec3{0, 1, 0}, Distance: 16},
		{Normal: mgl32.Vec3{0, -1, 0}, Distance: 16},
		{Normal: mgl32.Vec3{0, 0, 1}, Distance: 16},
		{Normal: mgl32.Vec3{0, 0, -1}, Distance: 16},
	}
}

func cubeSides() []lumps.BrushSide {
	sides := make([]lumps.BrushSide, 6)
	for i := range sides {
		sides[i].PlaneNum = uint16(i)
	}
	return sides
}

// malformedBrushes are one good cube followed by brushes that refer outside their lumps, for 6 sides and 6 planes
func malformedBrushes() []lumps.Brush {
	return []lumps.Brush{
		{FirstSide: 0, NumSides: 6, Contents: bsp.CONTENTS_SOLID},
		{FirstSide: -3, NumSides: 6, Contents: bsp.CONTENTS_SOLID},
		{FirstSide: 2, NumSides: 6, Contents: bsp.CONTENTS_SOLID},
		{FirstSide: 6, NumSides: 1, Contents: bsp.CONTENTS_SOLID},
		{FirstSide: 1, NumSides: 1<<31 - 1, Contents: bsp.CONTENTS_SOLID},
	}
}

func TestBrushHullVertices(t *testing.T) {
	verts, err := brushHullVertices([]lumps.Brush{{FirstSide: 0, NumSides: 6, Contents: bsp.CONTENTS_SOLID}}, cubeSides(), cubePlanes())
	if err != nil {
		t.Fatal(err)
	}
	if len(verts) != 1 || len(verts[0]) != 8 {
		t.Fatalf("got %v, want the cube's 8 corners", verts)
	}
	for _, v := range verts[0] {
		for _, c := range v {
			if c != 16 && c != -16 {
				t.Errorf("got corner %v, want every coordinate to be ±16", v)
			}
		}
	}
}

func TestBrushHullVerticesSkipsBrushesThatAreNotSolid(t *testing.T) {
	brushes := []lumps.Brush{
		{FirstSide: 0, NumSides: 6, Contents: bsp.CONTENTS_WATER},
		{FirstSide: 0, NumSides: 0, Contents: bsp.CONTENTS_SOLID},
		// Brushes that are not built are not checked either
		{FirstSide: -1, NumSides: 0, Contents: bsp.CONTENTS_SOLID},
		{FirstSide: 100, NumSides: 6, Contents: bsp.CONTENTS_WATER},
	}
	verts, err := brushHullVertices(brushes, cubeSides(), cubePlanes())
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range verts {
		if v != nil {
			t.Errorf("brush %d: got vertices %v, want none", i, v)
		}
	}
}

func TestBrushHullVerticesReportsMalformedBrushes(t *testing.T) {
	solid := func(first, count int32) lumps.Brush {
		return lumps.Brush{FirstSide: first, NumSides: count, Contents: bsp.CONTENTS_SOLID}
	}
	// Each case has the cube's 6 sides and planes, then the extra sides given
	cases := map[string]struct {
		brush      lumps.Brush
		extraSides []lumps.BrushSide
		want       string
	}{
		"negative first side":     {solid(-3, 6), nil, "sides -3 to 3 are outside the 6 brush sides"},
		"sides past the end":      {solid(2, 6), nil, "sides 2 to 8 are outside the 6 brush sides"},
		"first side past the end": {solid(6, 1), nil, "sides 6 to 7 are outside the 6 brush sides"},
		"overflowing side count":  {solid(1, 1<<31-1), nil, "sides 1 to 2147483648 are outside the 6 brush sides"},
		"plane past the end":      {solid(6, 2), []lumps.BrushSide{{PlaneNum: 0}, {PlaneNum: 6}}, "side 7 uses plane 6 of 6"},
		"too many sides":          {solid(6, maxBrushSides+1), make([]lumps.BrushSide, maxBrushSides+1), "257 sides is more than the 256 allowed"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			good := solid(0, 6)
			verts, err := brushHullVertices([]lumps.Brush{good, c.brush, good}, append(cubeSides(), c.extraSides...), cubePlanes())
			if err == nil || err.Error() != "brush 1: "+c.want {
				t.Errorf("got error %v, want %q", err, "brush 1: "+c.want)
			}
			if verts[1] != nil {
				t.Errorf("got vertices %v for the malformed brush, want none", verts[1])
			}
			if len(verts[0]) != 8 || len(verts[2]) != 8 {
				t.Errorf("got %d and %d vertices for the good brushes, want 8 each", len(verts[0]), len(verts[2]))
			}
		})
	}
}

func TestBrushHullVerticesCountsMalformedBrushes(t *testing.T) {
	verts, err := brushHullVertices(malformedBrushes(), cubeSides(), cubePlanes())
	if err == nil || !strings.HasPrefix(err.Error(), "4 malformed brushes, the first: brush 1: ") {
		t.Fatalf("got error %v, want 4 malformed brushes starting at brush 1", err)
	}
	if len(verts[0]) != 8 {
		t.Errorf("got %d vertices for the good brush, want 8", len(verts[0]))
	}
}

// bspWithBrushes builds a BSP file with nothing but the given brushes, brush sides and planes
func bspWithBrushes(t *testing.T, brushes []lumps.Brush, sides []lumps.BrushSide, planes []lumps.Plane) *bsp.File {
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
	if err := file.SetPlanes(planes); err != nil {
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

// A map whose brushes refer outside the brush side and plane lumps used to crash the process from a goroutine
func TestGenerateBspCollisionMeshFromMalformedBsp(t *testing.T) {
	sides := append(cubeSides(), lumps.BrushSide{PlaneNum: 4000})
	brushes := append(malformedBrushes(), lumps.Brush{FirstSide: 6, NumSides: 1, Contents: bsp.CONTENTS_SOLID})
	file := bspWithBrushes(t, brushes, sides, cubePlanes())
	level := &scene.StaticScene{RawBsp: graphics.NewBsp(file, nil, nil, nil, nil, nil, nil, nil)}

	collisionMesh := generateBspCollisionMesh(level)

	if len(collisionMesh.brushShapes) != 1 || len(collisionMesh.vertices) != 8 {
		t.Errorf("got %d brush shapes with %d vertices, want the good brush's 1 with 8", len(collisionMesh.brushShapes), len(collisionMesh.vertices))
	}
}
