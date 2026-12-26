package physics

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/galaco/bsp"
	"github.com/galaco/bsp/lumps"
	"github.com/galaco/kero/framework/console"
	"github.com/galaco/kero/framework/physics/collision/bullet"
	"github.com/galaco/kero/framework/scene"
	"github.com/galaco/studiomodel/mdl"
	"github.com/galaco/studiomodel/phy"
	"github.com/go-gl/mathgl/mgl32"
)

type bspCollisionMesh struct {
	vertices         []mgl32.Vec3
	brushShapes      []bullet.BulletCollisionShapeHandle
	compoundShape    bullet.BulletCollisionShapeHandle
	RigidBodyHandles bullet.BulletRigidBodyHandle
}

func generateBspCollisionMesh(scene *scene.StaticScene) *bspCollisionMesh {
	file := scene.RawBsp.File()
	brushes, err := file.Brushes()
	if err == nil {
		var brushSides []lumps.BrushSide
		var planes []lumps.Plane
		if brushSides, err = file.BrushSides(); err == nil {
			if planes, err = file.Planes(); err == nil {
				collisionMesh, err := newBspCollisionMesh(brushes, brushSides, planes)
				if err != nil {
					console.PrintString(console.LevelError, fmt.Sprintf("Some BSP brushes are malformed and have no collision: %s", err))
				}
				return collisionMesh
			}
		}
	}
	console.PrintString(console.LevelError, fmt.Sprintf("Failed to read BSP brushes, the world will have no collision: %s", err))
	collisionMesh, _ := newBspCollisionMesh(nil, nil, nil)
	return collisionMesh
}

// newBspCollisionMesh builds a convex hull for every solid brush. Brushes that cannot be built are left out, and
// reported in the returned error alongside the mesh of every other brush.
func newBspCollisionMesh(brushes []lumps.Brush, brushSides []lumps.BrushSide, planes []lumps.Plane) (*bspCollisionMesh, error) {
	verts, err := brushHullVertices(brushes, brushSides, planes)

	// Create compound shape to hold all brush convex hulls
	compoundShape := bullet.BulletNewCompoundShape()
	brushShapes := make([]bullet.BulletCollisionShapeHandle, 0)
	debugVertices := make([]mgl32.Vec3, 0)

	for idx := range verts {
		if len(verts[idx]) == 0 {
			continue
		}

		// Create a convex hull for this brush (brushes are already convex)
		brushShape := bullet.BulletNewConvexHullShape()
		brushShape.AddVertices(verts[idx])
		brushShapes = append(brushShapes, brushShape)

		// Add to compound shape at origin (brushes are already in world space)
		bullet.BulletAddChildToCompoundShape(compoundShape, brushShape, mgl32.Vec3{}, mgl32.QuatIdent())

		// Keep vertices for debug visualization
		debugVertices = append(debugVertices, verts[idx]...)
	}

	return &bspCollisionMesh{
		vertices:         debugVertices,
		brushShapes:      brushShapes,
		compoundShape:    compoundShape,
		RigidBodyHandles: bullet.NewRigidBody(0, compoundShape),
	}, err
}

// maxBrushSides is the most sides a brush may have for its hull to be built. vbsp refuses brushes with more than
// 128 sides (MAX_BRUSH_SIDES), bevels included; building a hull is quartic in the number of sides, so a malformed
// brush that claims thousands of them would otherwise stall loading indefinitely.
const maxBrushSides = 256

// brushPlanes returns the planes that bound a brush, or an error if the brush refers to brush sides or planes
// outside their lumps.
func brushPlanes(brush lumps.Brush, brushSides []lumps.BrushSide, planes []lumps.Plane) ([]lumps.Plane, error) {
	first, count := int64(brush.FirstSide), int64(brush.NumSides)
	if first < 0 || count < 0 || first+count > int64(len(brushSides)) {
		return nil, fmt.Errorf("sides %d to %d are outside the %d brush sides", first, first+count, len(brushSides))
	}
	if count > maxBrushSides {
		return nil, fmt.Errorf("%d sides is more than the %d allowed", count, maxBrushSides)
	}
	bounds := make([]lumps.Plane, count)
	for i, side := range brushSides[first : first+count] {
		if int(side.PlaneNum) >= len(planes) {
			return nil, fmt.Errorf("side %d uses plane %d of %d", first+int64(i), side.PlaneNum, len(planes))
		}
		bounds[i] = planes[side.PlaneNum]
	}
	return bounds, nil
}

// brushHullVertices returns the vertices of the hull of every solid brush, indexed as brushes is. It is computed on
// several goroutines, as a map has thousands of brushes; malformed brushes are left without vertices and reported
// in the returned error instead of crashing the process from a goroutine nobody can recover.
func brushHullVertices(brushes []lumps.Brush, brushSides []lumps.BrushSide, planes []lumps.Plane) ([][]mgl32.Vec3, error) {
	verts := make([][]mgl32.Vec3, len(brushes))
	brushErrors := make([]error, len(brushes))

	hull := func(idx int) {
		defer func() {
			if r := recover(); r != nil {
				verts[idx] = nil
				brushErrors[idx] = fmt.Errorf("brush %d: %v", idx, r)
			}
		}()
		brush := brushes[idx]
		if brush.Contents&bsp.CONTENTS_SOLID <= 0 || brush.NumSides < 1 {
			return
		}
		bounds, err := brushPlanes(brush, brushSides, planes)
		if err != nil {
			brushErrors[idx] = fmt.Errorf("brush %d: %w", idx, err)
			return
		}
		verts[idx] = getVerticesFromPlaneEquations(bounds)
	}

	var next atomic.Int64
	workers := min(runtime.GOMAXPROCS(0), len(brushes))
	wg := sync.WaitGroup{}
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for idx := int(next.Add(1) - 1); idx < len(brushes); idx = int(next.Add(1) - 1) {
				hull(idx)
			}
		}()
	}
	wg.Wait()

	var malformed []error
	for _, err := range brushErrors {
		if err != nil {
			malformed = append(malformed, err)
		}
	}
	switch {
	case len(malformed) == 0:
		return verts, nil
	case len(malformed) == 1:
		return verts, malformed[0]
	default:
		return verts, fmt.Errorf("%d malformed brushes, the first: %w", len(malformed), malformed[0])
	}
}

type displacementCollisionMesh struct {
	indices           []bullet.BulletPhysicsIndice
	vertices          []mgl32.Vec3
	childShapeHandles bullet.BulletCollisionShapeHandle
	RigidBodyHandles  bullet.BulletRigidBodyHandle
}

func generateDisplacementCollisionMeshes(scene *scene.StaticScene) *displacementCollisionMesh {
	if len(scene.DisplacementFaces) == 0 {
		return nil
	}

	// Displacements are now stored in a separate mesh (DisplacementBspMesh)
	dispMesh := scene.DisplacementBspMesh
	if dispMesh == nil {
		return nil
	}

	// Convert mesh indices to Bullet format
	meshIndices := dispMesh.Indices()
	indices := make([]bullet.BulletPhysicsIndice, len(meshIndices))
	for i, idx := range meshIndices {
		indices[i] = bullet.BulletPhysicsIndice(idx)
	}

	// Convert mesh vertices to Vec3 array
	meshVerts := dispMesh.Vertices()
	vertexCount := len(meshVerts) / 3
	vertices := make([]mgl32.Vec3, vertexCount)
	for i := 0; i < vertexCount; i++ {
		vertices[i] = mgl32.Vec3{
			meshVerts[i*3],
			meshVerts[i*3+1],
			meshVerts[i*3+2],
		}
	}

	if len(indices) == 0 || vertexCount == 0 {
		return nil
	}

	// Create triangle mesh shape - indices/3 gives triangle count
	triangleCount := len(indices) / 3
	childShapeHandles := bullet.BulletNewStaticTriangleShape(indices, vertices, triangleCount, vertexCount)
	handles := bullet.NewRigidBody(0, childShapeHandles)

	return &displacementCollisionMesh{
		indices:           indices,
		vertices:          vertices,
		childShapeHandles: childShapeHandles,
		RigidBodyHandles:  handles,
	}
}

type studiomodelCollisionMesh struct {
	vertices            [][]mgl32.Vec3
	parts               []bullet.BulletCollisionShapeHandle
	compoundShapeHandle bullet.BulletCollisionShapeHandle
}

func generateCollisionMeshFromStudiomodelPhy(phy *phy.Phy) studiomodelCollisionMesh {
	parts := make([]bullet.BulletCollisionShapeHandle, 0)

	// Each ledge is a convex piece. Its triangles index the vertices of the solid it belongs to.
	verts := make([][]mgl32.Vec3, 0)
	for _, solid := range phy.Solids {
		for _, ledge := range solid.Ledges {
			ledgeVerts := make([]mgl32.Vec3, 0, len(ledge.Triangles)*3)
			for _, face := range ledge.Triangles {
				for _, v := range [3]uint16{face.V1, face.V2, face.V3} {
					if int(v) >= len(solid.Vertices) {
						continue
					}
					//  PHY vertices use a different scaling space!!!
					ledgeVerts = append(ledgeVerts, transformPhyVertex(nil, solid.Vertices[v].Vec3()))
				}
			}
			verts = append(verts, ledgeVerts)

			part := bullet.BulletNewConvexHullShape()
			part.AddVertices(ledgeVerts)
			parts = append(parts, part)
		}
	}

	mesh := studiomodelCollisionMesh{
		vertices:            verts,
		parts:               parts,
		compoundShapeHandle: bullet.BulletNewCompoundShape(),
	}
	for _, i := range mesh.parts {
		bullet.BulletAddChildToCompoundShape(mesh.compoundShapeHandle, i, mgl32.Vec3{}, mgl32.QuatIdent())
	}

	return mesh
}

func transformPhyVertex(bone *mdl.Bone, vertex mgl32.Vec3) (out mgl32.Vec3) {
	out[0] = 1 / 0.0254 * vertex[0]
	out[1] = 1 / 0.0254 * vertex[2]
	out[2] = 1 / 0.0254 * -vertex[1]
	if bone != nil {
		out = vectorITransform(out, bone.PoseToBone.Mat3x4())
	}
	return out
}

func vectorITransform(in1 mgl32.Vec3, in2 mgl32.Mat3x4) (out mgl32.Vec3) {
	t := mgl32.Vec3{}
	t[0] = in1[0] - in2.Col(3)[0]
	t[1] = in1[1] - in2.Col(3)[1]
	t[2] = in1[2] - in2.Col(3)[2]

	out[0] = t[0]*in2.Col(0)[0] + t[1]*in2.Col(0)[1] + t[2]*in2.Col(0)[2]
	out[1] = t[0]*in2.Col(1)[0] + t[1]*in2.Col(1)[1] + t[2]*in2.Col(1)[2]
	out[2] = t[0]*in2.Col(2)[0] + t[1]*in2.Col(2)[1] + t[2]*in2.Col(2)[2]

	return out
}

func isPointInsidePlanes(planeEquations []lumps.Plane, point mgl32.Vec3, margin float32) bool {
	for i := 0; i < len(planeEquations); i++ {
		dist := (planeEquations[i].Normal.Dot(point) + -planeEquations[i].Distance) - margin
		if dist > 0. {
			return false
		}
	}
	return true
}

func getVerticesFromPlaneEquations(planeEquations []lumps.Plane) (verticesOut []mgl32.Vec3) {
	// brute force:
	var N1, N2, N3 mgl32.Vec3
	var D1, D2, D3 float32
	for i := 0; i < len(planeEquations); i++ {
		N1 = planeEquations[i].Normal
		D1 = -planeEquations[i].Distance

		for j := i + 1; j < len(planeEquations); j++ {
			N2 = planeEquations[j].Normal
			D2 = -planeEquations[j].Distance

			for k := j + 1; k < len(planeEquations); k++ {
				N3 = planeEquations[k].Normal
				D3 = -planeEquations[k].Distance

				n2n3 := N2.Cross(N3)
				n3n1 := N3.Cross(N1)
				n1n2 := N1.Cross(N2)

				if (n2n3.LenSqr() > 0.0001) && (n3n1.LenSqr() > 0.0001) && (n1n2.LenSqr() > 0.0001) {
					//point P out of 3 plane equations:

					//	d1 ( N2 * N3 ) + d2 ( N3 * N1 ) + d3 ( N1 * N2 )
					//P =  -------------------------------------------------------------------------
					//   N1 . ( N2 * N3 )

					quotient := N1.Dot(n2n3)
					if math.Abs(float64(quotient)) > 0.000001 {
						quotient = -1. / quotient
						n2n3 = n2n3.Mul(D1)
						n3n1 = n3n1.Mul(D2)
						n1n2 = n1n2.Mul(D3)
						potentialVertex := n2n3.Add(n3n1).Add(n1n2).Mul(quotient)

						//check if inside, and replace supportingVertexOut if needed
						if isPointInsidePlanes(planeEquations, potentialVertex, 0.01) {
							verticesOut = append(verticesOut, potentialVertex)
						}
					}
				}
			}
		}
	}

	return verticesOut
}
