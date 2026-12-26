package vis

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"

	"github.com/galaco/bsp"
	"github.com/galaco/bsp/lumps"
	"github.com/go-gl/mathgl/mgl32"
)

// twoRoomVis is a map split in two by the plane x = 0. Leaf 0 is the solid leaf outside the map, leaf 1 is in front
// of the plane in cluster 0, and leaf 2 is behind it in cluster 1. It has no visibility data, as a map compiled
// without vvis.
func twoRoomVis() *Vis {
	return &Vis{
		Planes: []lumps.Plane{{Normal: mgl32.Vec3{1, 0, 0}}},
		Nodes:  []lumps.Node{{PlaneNum: 0, Children: [2]int32{^1, ^2}}},
		Leafs: []lumps.Leaf{
			{Cluster: -1},
			{Cluster: 0, FirstLeafFace: 0, NumLeafFaces: 2},
			{Cluster: 1, FirstLeafFace: 2, NumLeafFaces: 1},
		},
		LeafFaces: []uint16{10, 11, 12},
	}
}

// withVisibility gives v visibility data in which cluster 0 sees only itself, and cluster 1 sees both clusters
func withVisibility(v *Vis) *Vis {
	// Rows start after the cluster count and two offsets per cluster
	const tableSize = 4 + 8*2
	v.VisibilityLump = lumps.Visibility{
		Offsets: [][2]int32{{tableSize, tableSize}, {tableSize + 1, tableSize + 1}},
		Data:    []byte{0b01, 0b11},
	}
	return v
}

func TestFindCurrentLeaf(t *testing.T) {
	v := twoRoomVis()
	if leaf := v.FindCurrentLeaf(mgl32.Vec3{10, 0, 0}); leaf != &v.Leafs[1] {
		t.Errorf("in front of the plane: got leaf %v, want leaf 1", leaf)
	}
	if leaf := v.FindCurrentLeaf(mgl32.Vec3{-10, 0, 0}); leaf != &v.Leafs[2] {
		t.Errorf("behind the plane: got leaf %v, want leaf 2", leaf)
	}
}

func TestFindCurrentLeafWithBrokenTree(t *testing.T) {
	cases := map[string]func(v *Vis){
		"no nodes":           func(v *Vis) { v.Nodes = nil },
		"missing plane":      func(v *Vis) { v.Nodes[0].PlaneNum = 5 },
		"missing child node": func(v *Vis) { v.Nodes[0].Children[0] = 3 },
		"missing leaf":       func(v *Vis) { v.Nodes[0].Children[0] = ^7 },
		"cycle":              func(v *Vis) { v.Nodes[0].Children[0] = 0 },
	}
	for name, breakTree := range cases {
		v := twoRoomVis()
		breakTree(v)
		if leaf := v.FindCurrentLeaf(mgl32.Vec3{10, 0, 0}); leaf != nil {
			t.Errorf("%s: got leaf %v, want none", name, leaf)
		}
	}
}

func TestGetPVSCacheForClusterWithoutVisibilityData(t *testing.T) {
	cache := twoRoomVis().GetPVSCacheForCluster(0)
	// Without visibility data, everything is potentially visible
	if !reflect.DeepEqual(cache.Leafs, []uint16{0, 1, 2}) {
		t.Errorf("got leafs %v, want every leaf", cache.Leafs)
	}
	if !reflect.DeepEqual(cache.Faces, []uint16{10, 11, 12}) {
		t.Errorf("got faces %v, want every face", cache.Faces)
	}
	if visible := twoRoomVis().PVSForCluster(0); len(visible) != 0 {
		t.Errorf("got potentially visible clusters %v, want none listed", visible)
	}
}

func TestGetPVSCacheForCluster(t *testing.T) {
	v := withVisibility(twoRoomVis())

	cache := v.GetPVSCacheForCluster(0)
	if cache.ClusterId != 0 || !reflect.DeepEqual(cache.Leafs, []uint16{0, 1}) || !reflect.DeepEqual(cache.Faces, []uint16{10, 11}) {
		t.Errorf("from cluster 0: got cluster %d, leafs %v and faces %v, want cluster 0, leafs [0 1] and faces [10 11]", cache.ClusterId, cache.Leafs, cache.Faces)
	}
	if visible := v.PVSForCluster(0); !reflect.DeepEqual(visible, []int16{0}) {
		t.Errorf("from cluster 0: got clusters %v, want [0]", visible)
	}
	if visible := v.PVSForCluster(1); !reflect.DeepEqual(visible, []int16{0, 1}) {
		t.Errorf("from cluster 1: got clusters %v, want [0 1]", visible)
	}
}

func TestGetPVSCacheForCurrentCluster(t *testing.T) {
	v := withVisibility(twoRoomVis())
	v.FindCurrentLeaf(mgl32.Vec3{-10, 0, 0})

	// -1 is the cluster of the current leaf: leaf 2, in cluster 1
	if cache := v.GetPVSCacheForCluster(-1); cache == nil || cache.ClusterId != 1 {
		t.Errorf("got %+v, want the cache for cluster 1", cache)
	}
}

func TestLeafFacesOf(t *testing.T) {
	v := twoRoomVis()
	if faces := v.LeafFacesOf(&v.Leafs[1]); !reflect.DeepEqual(faces, []uint16{10, 11}) {
		t.Errorf("got %v, want [10 11]", faces)
	}
	if faces := v.LeafFacesOf(&lumps.Leaf{FirstLeafFace: 2, NumLeafFaces: 5}); faces != nil {
		t.Errorf("got %v for faces past the end of the lump, want none", faces)
	}
}

// emptyBsp is a version 20 BSP with every lump empty
func emptyBsp(t *testing.T) *bsp.File {
	t.Helper()
	var raw bytes.Buffer
	raw.WriteString("VBSP")
	binary.Write(&raw, binary.LittleEndian, int32(20))
	raw.Write(make([]byte, 64*16)) // lump directory
	binary.Write(&raw, binary.LittleEndian, int32(1))
	file, err := bsp.Read(bytes.NewReader(raw.Bytes()), bsp.ReadOptions{Profile: bsp.ProfileSDK2013})
	if err != nil {
		t.Skipf("cannot build an empty BSP: %v", err)
	}
	return file
}

func TestNewVisFromBSPWithoutVisibilityLump(t *testing.T) {
	v, err := NewVisFromBSP(emptyBsp(t))
	if err != nil {
		t.Fatalf("a map without visibility data failed to load: %v", err)
	}
	if len(v.VisibilityLump.Offsets) != 0 {
		t.Errorf("got %d clusters of visibility data, want none", len(v.VisibilityLump.Offsets))
	}
}

// Without visibility data every cluster sees everything, so clusters share one list of it rather than each holding a
// copy of the whole map's
func TestGetPVSCacheForClusterSharesEverythingVisible(t *testing.T) {
	v := twoRoomVis()
	first, second := v.GetPVSCacheForCluster(0), v.GetPVSCacheForCluster(1)
	if second.ClusterId != 1 || !reflect.DeepEqual(second.Faces, []uint16{10, 11, 12}) {
		t.Fatalf("got cluster %d with faces %v, want cluster 1 with every face", second.ClusterId, second.Faces)
	}
	if &first.Faces[0] != &second.Faces[0] {
		t.Error("each cluster holds its own copy of every face")
	}
}
