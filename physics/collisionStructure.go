package physics

import (
	"fmt"
	"math"
	"sync"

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
				return newBspCollisionMesh(brushes, brushSides, planes)
			}
		}
	}
	console.PrintString(console.LevelError, fmt.Sprintf("Failed to read BSP brushes, the world will have no collision: %s", err))
	return newBspCollisionMesh(nil, nil, nil)
}

func newBspCollisionMesh(brushes []lumps.Brush, brushSides []lumps.BrushSide, planes []lumps.Plane) *bspCollisionMesh {

	wg := sync.WaitGroup{}

	verts := make([][]mgl32.Vec3, len(brushes))
	wg.Add(len(brushes))

	asyncVertsFromPlanes := func(b *lumps.Brush, idx int) {
		if b.Contents&bsp.CONTENTS_SOLID <= 0 || b.NumSides < 1 {
			wg.Done()
			return
		}
		planeNormals := make([]lumps.Plane, b.NumSides)

		for i, side := range brushSides[b.FirstSide : b.FirstSide+b.NumSides] {
			planeNormals[i] = planes[side.PlaneNum]
		}

		verts[idx] = getVerticesFromPlaneEquations(planeNormals)

		wg.Done()
	}

	for idx := range brushes {
		go asyncVertsFromPlanes(&brushes[idx], idx)
	}

	wg.Wait()

	// Create compound shape to hold all brush convex hulls
	compoundShape := bullet.BulletNewCompoundShape()
	brushShapes := make([]bullet.BulletCollisionShapeHandle, 0)
	debugVertices := make([]mgl32.Vec3, 0)

	for idx := range brushes {
		if verts[idx] == nil || len(verts[idx]) == 0 {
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
