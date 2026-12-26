package collision

import (
	"math"
	"testing"

	"github.com/galaco/bsp/lumps"
	"github.com/galaco/kero/framework/graphics"
	"github.com/galaco/kero/framework/graphics/mesh"
	"github.com/galaco/kero/framework/scene"
	"github.com/galaco/kero/framework/scene/vis"
	"github.com/go-gl/mathgl/mgl32"
)

func TestRayIntersectsAxisAlignedBoundingBox(t *testing.T) {
	r := RayIntersectsAxisAlignedBoundingBox(mgl32.Vec3{1, 0, 0}, mgl32.Vec3{2, 0, 0}, mgl32.Vec3{11, -1, -1}, mgl32.Vec3{13, 1, 1})
	if !r.Hit || math.Abs(r.T-5) > 1e-4 {
		t.Fatalf("got hit %v at %f, want a hit at 5", r.Hit, r.T)
	}
	if !r.Point.ApproxEqual(mgl32.Vec3{11, 0, 0}) {
		t.Errorf("got point %v, want the box's near face at 11,0,0", r.Point)
	}

	if r := RayIntersectsAxisAlignedBoundingBox(mgl32.Vec3{0, 0, 0}, mgl32.Vec3{-1, 0, 0}, mgl32.Vec3{10, -1, -1}, mgl32.Vec3{12, 1, 1}); r.Hit {
		t.Error("hit a box behind the ray")
	}
}

func TestRayIntersectsTriangle(t *testing.T) {
	triangle := [3]mgl32.Vec3{{5, -1, -1}, {5, 1, -1}, {5, 0, 1}}
	r := RayIntersectsTriangle(mgl32.Vec3{0, 0, 0}, mgl32.Vec3{2, 0, 0}, triangle)
	if !r.Hit || math.Abs(r.T-2.5) > 1e-4 || !r.Point.ApproxEqual(mgl32.Vec3{5, 0, 0}) {
		t.Errorf("got hit %v at %f, %v, want a hit at 2.5, 5,0,0", r.Hit, r.T, r.Point)
	}
	if r := RayIntersectsTriangle(mgl32.Vec3{0, 5, 0}, mgl32.Vec3{1, 0, 0}, triangle); r.Hit {
		t.Error("hit a triangle the ray passes beside")
	}
}

// wallScene is a world of two square walls facing along x, at x = 10 and x = 20, each a face of two triangles, in
// one cluster
func wallScene() *scene.StaticScene {
	m := mesh.NewMesh()
	texInfo := lumps.TextureInfo{}
	faces := make([]graphics.BspFace, 0, 2)
	for _, x := range []float32{20, 10} {
		offset := int32(len(m.Vertices()) / 3)
		corners := []mgl32.Vec3{{x, -8, -8}, {x, 8, -8}, {x, 8, 8}, {x, -8, 8}}
		// Triangulated as the bsp loader does: a fan from the first corner
		for _, tri := range [][3]int{{0, 1, 2}, {0, 2, 3}} {
			for _, c := range tri {
				m.AddIndice(uint32(len(m.Vertices()) / 3))
				m.AddVertex(corners[c].X(), corners[c].Y(), corners[c].Z())
			}
		}
		faces = append(faces, graphics.NewMeshFace(offset, 6, &texInfo, &lumps.Face{}, m.Vertices()))
	}
	level := graphics.NewBsp(nil, m, mesh.NewMesh(), faces, nil, nil, nil, nil)
	return &scene.StaticScene{
		RawBsp: level,
		ClusterLeafs: []vis.ClusterLeaf{{
			Faces: faces,
			Mins:  mgl32.Vec3{10, -8, -8},
			Maxs:  mgl32.Vec3{20, 8, 8},
		}},
	}
}

func TestTraceRay(t *testing.T) {
	world := wallScene()

	// The second triangle of each face is hit, and the nearer wall is listed last
	r := TraceRay(world, mgl32.Vec3{0, -4, 4}, mgl32.Vec3{1, 0, 0})
	if !r.Hit || !r.Point.ApproxEqual(mgl32.Vec3{10, -4, 4}) || math.Abs(r.T-10) > 1e-4 {
		t.Errorf("got hit %v at %f, %v, want the nearer wall at 10,-4,4", r.Hit, r.T, r.Point)
	}

	if r := TraceRay(world, mgl32.Vec3{0, 0, 50}, mgl32.Vec3{1, 0, 0}); r.Hit {
		t.Errorf("hit %v, above the walls", r.Point)
	}
}

func TestTraceRayBetween(t *testing.T) {
	world := wallScene()

	if r := TraceRayBetween(world, mgl32.Vec3{0, 0, 0}, mgl32.Vec3{15, 0, 0}); !r.Hit || !r.Point.ApproxEqual(mgl32.Vec3{10, 0, 0}) {
		t.Errorf("got hit %v at %v, want the wall at 10,0,0", r.Hit, r.Point)
	}
	if r := TraceRayBetween(world, mgl32.Vec3{0, 0, 0}, mgl32.Vec3{5, 0, 0}); r.Hit {
		t.Errorf("hit %v, past the destination", r.Point)
	}
}

func TestTraceRayHitsDisplacements(t *testing.T) {
	// A displacement at x = 10, drawn with indices into the displacement mesh
	dispMesh := mesh.NewMesh()
	dispMesh.AddVertex(10, -8, -8, 10, 8, -8, 10, 8, 8, 10, -8, 8)
	dispMesh.AddIndice(0, 1, 2, 0, 2, 3)
	texInfo := lumps.TextureInfo{}
	faces := []graphics.BspFace{
		graphics.NewIndexedMeshFace(0, 6, 0, 4, &texInfo, &lumps.Face{}, dispMesh.Vertices()),
	}
	level := graphics.NewBsp(nil, mesh.NewMesh(), dispMesh, faces, []int{0}, nil, nil, nil)
	world := &scene.StaticScene{
		RawBsp: level,
		ClusterLeafs: []vis.ClusterLeaf{{
			DispFaces: []int{0},
			Mins:      mgl32.Vec3{10, -8, -8},
			Maxs:      mgl32.Vec3{10, 8, 8},
		}},
	}

	if r := TraceRay(world, mgl32.Vec3{0, 2, 2}, mgl32.Vec3{1, 0, 0}); !r.Hit || !r.Point.ApproxEqual(mgl32.Vec3{10, 2, 2}) {
		t.Errorf("got hit %v at %v, want the displacement at 10,2,2", r.Hit, r.Point)
	}
}
