package scene

import (
	"testing"

	"github.com/galaco/bsp/lumps"
	"github.com/galaco/kero/framework/graphics"
	"github.com/galaco/kero/framework/graphics/mesh"
	"github.com/galaco/kero/framework/scene/vis"
	"github.com/go-gl/mathgl/mgl32"
)

// A map compiled without vvis has no visibility data, but its leafs are still in clusters
func TestGenerateClusterLeafsWithoutVisibilityData(t *testing.T) {
	m := mesh.NewMesh()
	texInfo := lumps.TextureInfo{}
	faces := make([]graphics.BspFace, 0, 2)
	// A triangle in front of x = 0, and one behind it
	for _, x := range []float32{64, -64} {
		offset := int32(len(m.Vertices()) / 3)
		m.AddVertex(x, 0, 0, x, 32, 0, x, 0, 32)
		faces = append(faces, graphics.NewMeshFace(offset, 3, &texInfo, &lumps.Face{}, m.Vertices()))
	}
	level := graphics.NewBsp(nil, m, mesh.NewMesh(), faces, nil, nil, nil, nil)

	visData := &vis.Vis{
		Leafs: []lumps.Leaf{
			{Cluster: -1},
			{Cluster: 0, FirstLeafFace: 0, NumLeafFaces: 1, Mins: [3]int16{64, 0, 0}, Maxs: [3]int16{64, 32, 32}},
			{Cluster: 1, FirstLeafFace: 1, NumLeafFaces: 1, Mins: [3]int16{-64, 0, 0}, Maxs: [3]int16{-64, 32, 32}},
		},
		LeafFaces: []uint16{0, 1},
	}

	clusters := generateClusterLeafs(level, visData)
	if len(clusters) != 2 {
		t.Fatalf("got %d clusters, want one for each of the 2 clusters the leafs are in", len(clusters))
	}
	for id, wantX := range []float32{64, -64} {
		cluster := clusters[id]
		if cluster.Id != int16(id) || len(cluster.Faces) != 1 {
			t.Errorf("cluster %d: got id %d with %d faces, want its 1 face", id, cluster.Id, len(cluster.Faces))
			continue
		}
		if want := (mgl32.Vec3{wantX, 0, 0}); cluster.Mins != want {
			t.Errorf("cluster %d: got mins %v, want %v", id, cluster.Mins, want)
		}
	}
}
