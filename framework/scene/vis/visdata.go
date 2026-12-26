package vis

import (
	"errors"
	"fmt"

	"github.com/galaco/bsp"
	"github.com/galaco/bsp/lumps"
	"github.com/go-gl/mathgl/mgl32"
)

func LoadVisData(file *bsp.File) (*Vis, error) {
	return NewVisFromBSP(file)
}

type Cluster struct {
	Leafs      []uint16
	ClusterId  int16
	SkyVisible bool
	Faces      []uint16
}

type Vis struct {
	Cluster        []Cluster
	VisibilityLump lumps.Visibility
	Leafs          []lumps.Leaf
	LeafFaces      []uint16
	Nodes          []lumps.Node
	Planes         []lumps.Plane

	viewPosition    mgl32.Vec3
	viewCurrentLeaf *lumps.Leaf
	// everythingVisible is what is visible from a cluster without visibility data, once it has been found
	everythingVisible *Cluster
}

// PVSForCluster returns the clusters potentially visible from a cluster. It is empty if the map has no visibility
// data for the cluster.
func (vis *Vis) PVSForCluster(clusterId int16) []int16 {
	clusters, ok, err := vis.VisibilityLump.VisibleClusters(int(clusterId), lumps.PVS)
	if !ok || err != nil {
		return nil
	}
	numClusters := len(vis.VisibilityLump.Offsets)
	visible := make([]int16, 0, len(clusters))
	for _, cluster := range clusters {
		if cluster < numClusters {
			visible = append(visible, int16(cluster))
		}
	}
	return visible
}

// pvsForCluster returns whether each cluster is potentially visible from a cluster. Without visibility data for the
// cluster, such as on a map that was not compiled with vvis, it returns nil: every cluster is visible.
func (vis *Vis) pvsForCluster(clusterId int16) []bool {
	clusters, ok, err := vis.VisibilityLump.VisibleClusters(int(clusterId), lumps.PVS)
	if !ok || err != nil {
		return nil
	}
	pvs := make([]bool, len(vis.VisibilityLump.Offsets))
	for _, cluster := range clusters {
		if cluster < len(pvs) {
			pvs[cluster] = true
		}
	}
	return pvs
}

// GetPVSCacheForCluster returns the leafs and faces potentially visible from a cluster. A cluster of -1 is the
// cluster of the last position passed to FindCurrentLeaf.
func (vis *Vis) GetPVSCacheForCluster(clusterId int16) *Cluster {
	if clusterId == -1 {
		leaf := vis.FindCurrentLeaf(vis.viewPosition)
		if leaf == nil {
			return nil
		}
		clusterId = leaf.Cluster
	}
	for _, cacheEntry := range vis.Cluster {
		if cacheEntry.ClusterId == clusterId {
			return &cacheEntry
		}
	}
	return vis.cachePVSForCluster(clusterId)
}

// Cluster visible data for current cluster
func (vis *Vis) cachePVSForCluster(clusterId int16) *Cluster {
	clusterList := vis.pvsForCluster(clusterId)

	// Everything is visible from every cluster without visibility data, so they share the same lists
	if clusterList == nil && vis.everythingVisible != nil {
		cache := *vis.everythingVisible
		cache.ClusterId = clusterId
		vis.Cluster = append(vis.Cluster, cache)
		return &cache
	}

	skyVisible := false

	faces := make([]uint16, 0)
	leafs := make([]uint16, 0)
	for idx, l := range vis.Leafs {
		//Check if cluster is in pvs
		if !vis.clusterVisible(&clusterList, l.Cluster) {
			continue
		}
		if skyVisible == false && l.Flags()&lumps.LeafFlagsSky > 0 {
			skyVisible = true
		}
		leafs = append(leafs, uint16(idx))
		faces = append(faces, vis.LeafFacesOf(&l)...)
	}

	cache := Cluster{
		ClusterId:  clusterId,
		Faces:      faces,
		Leafs:      leafs,
		SkyVisible: skyVisible,
	}

	vis.Cluster = append(vis.Cluster, cache)
	if clusterList == nil {
		vis.everythingVisible = &cache
	}

	return &cache
}

// LeafFacesOf returns the indices of the faces in a leaf, or none if the leaf lists faces past the end of the leaf
// faces lump
func (vis *Vis) LeafFacesOf(leaf *lumps.Leaf) []uint16 {
	end := int(leaf.FirstLeafFace) + int(leaf.NumLeafFaces)
	if end > len(vis.LeafFaces) {
		return nil
	}
	return vis.LeafFaces[leaf.FirstLeafFace:end]
}

// Determine if a cluster is visible. Every cluster is visible from a cluster without visibility data.
func (vis *Vis) clusterVisible(pvs *[]bool, leafCluster int16) bool {
	if leafCluster < 0 || *pvs == nil {
		return true
	}

	if int(leafCluster) < len(*pvs) && (*pvs)[leafCluster] {
		return true
	}

	return false
}

// FindCurrentLeaf returns the leaf a position is in, or nil if the map's tree does not lead to one
func (vis *Vis) FindCurrentLeaf(position mgl32.Vec3) *lumps.Leaf {
	vis.viewPosition = position
	vis.viewCurrentLeaf = nil
	if idx := vis.findCurrentLeafIndex(position); idx >= 0 && int(idx) < len(vis.Leafs) {
		vis.viewCurrentLeaf = &vis.Leafs[idx]
	}
	return vis.viewCurrentLeaf
}

// Find the index into the leaf array for the leaf the player
// is inside of, or -1 if a node or plane the walk reaches is missing
// Based on: https://bitbucket.org/fallahn/chuf-arc
func (vis *Vis) findCurrentLeafIndex(position mgl32.Vec3) int32 {
	i := int32(0)

	//walk the bsp to find the index of the leaf which contains our position
	for steps := 0; i >= 0; steps++ {
		// A tree with a cycle would never reach a leaf
		if int(i) >= len(vis.Nodes) || steps > len(vis.Nodes) {
			return -1
		}
		planeNum := vis.Nodes[i].PlaneNum
		if planeNum < 0 || int(planeNum) >= len(vis.Planes) {
			return -1
		}
		plane := vis.Planes[planeNum]

		//check which side of the plane the position is on so we know which direction to go
		distance := plane.Normal.X()*position.X() + plane.Normal.Y()*position.Y() + plane.Normal.Z()*position.Z() - plane.Distance
		if distance < 0 {
			i = vis.Nodes[i].Children[1]
		} else {
			i = vis.Nodes[i].Children[0]
		}
	}

	return ^i
}

func NewVisFromBSP(file *bsp.File) (*Vis, error) {
	vis := &Vis{viewPosition: mgl32.Vec3{65536, 65536, 65536}}
	var err error
	// A map compiled without vvis has no visibility data, and everything in it is potentially visible
	if vis.VisibilityLump, err = file.Visibility(); err != nil && !errors.Is(err, bsp.ErrLumpNotFound) {
		return nil, fmt.Errorf("visibility: %w", err)
	}
	if vis.Leafs, err = file.Leaves(); err != nil {
		return nil, fmt.Errorf("leaves: %w", err)
	}
	if vis.LeafFaces, err = file.LeafFaces(); err != nil {
		return nil, fmt.Errorf("leaf faces: %w", err)
	}
	if vis.Nodes, err = file.Nodes(); err != nil {
		return nil, fmt.Errorf("nodes: %w", err)
	}
	if vis.Planes, err = file.Planes(); err != nil {
		return nil, fmt.Errorf("planes: %w", err)
	}
	return vis, nil
}
