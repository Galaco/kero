package vis

import (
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
// cluster, every cluster is visible.
func (vis *Vis) pvsForCluster(clusterId int16) []bool {
	pvs := make([]bool, len(vis.VisibilityLump.Offsets))
	clusters, ok, err := vis.VisibilityLump.VisibleClusters(int(clusterId), lumps.PVS)
	if !ok || err != nil {
		for idx := range pvs {
			pvs[idx] = true
		}
		return pvs
	}
	for _, cluster := range clusters {
		if cluster < len(pvs) {
			pvs[cluster] = true
		}
	}
	return pvs
}

func (vis *Vis) GetPVSCacheForCluster(clusterId int16) *Cluster {
	if clusterId == -1 {
		clusterId = int16(vis.findCurrentLeafIndex(vis.viewPosition))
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
		faces = append(faces, vis.LeafFaces[l.FirstLeafFace:l.FirstLeafFace+l.NumLeafFaces]...)
	}

	cache := Cluster{
		ClusterId:  clusterId,
		Faces:      faces,
		Leafs:      leafs,
		SkyVisible: skyVisible,
	}

	vis.Cluster = append(vis.Cluster, cache)

	return &cache
}

// Determine if a cluster is visible
func (vis *Vis) clusterVisible(pvs *[]bool, leafCluster int16) bool {
	if leafCluster < 0 {
		return true
	}

	if int(leafCluster) < len(*pvs) && (*pvs)[leafCluster] {
		return true
	}

	return false
}

// Test if the camera has moved, and find the current leaf if so
func (vis *Vis) FindCurrentLeaf(position mgl32.Vec3) *lumps.Leaf {
	vis.viewPosition = position
	vis.viewCurrentLeaf = &vis.Leafs[vis.findCurrentLeafIndex(position)]
	return vis.viewCurrentLeaf
}

// Find the index into the leaf array for the leaf the player
// is inside of
// Based on: https://bitbucket.org/fallahn/chuf-arc
func (vis *Vis) findCurrentLeafIndex(position mgl32.Vec3) int32 {
	i := int32(0)

	//walk the bsp to find the index of the leaf which contains our position
	for i >= 0 {
		plane := vis.Planes[vis.Nodes[i].PlaneNum]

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
	if vis.VisibilityLump, err = file.Visibility(); err != nil {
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
