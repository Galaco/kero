package collision

import (
	"math"

	"github.com/galaco/kero/framework/graphics"
	"github.com/galaco/kero/framework/graphics/mesh"
	"github.com/galaco/kero/framework/scene"
	"github.com/go-gl/mathgl/mgl32"
)

type RayCastResult struct {
	T     float64
	Hit   bool
	Point mgl32.Vec3
}

type Ray struct {
}

// TraceRayBetween returns where the line from origin to destination first hits the world, if it does
func TraceRayBetween(scene *scene.StaticScene, origin mgl32.Vec3, destination mgl32.Vec3) RayCastResult {
	r := TraceRay(scene, origin, destination.Sub(origin))
	// Past the destination is not between the two
	if r.Hit && r.T > 1 {
		return RayCastResult{}
	}
	return r
}

// TraceRay returns where a ray first hits the world's faces and displacements, if it does. T is the distance along
// the ray in multiples of direction.
func TraceRay(scene *scene.StaticScene, origin mgl32.Vec3, direction mgl32.Vec3) (r RayCastResult) {
	worldMesh := scene.RawBsp.Mesh()
	var dispFaces []int
	var displacementMesh mesh.Mesh
	if scene.RawBsp.DisplacementMesh() != nil {
		dispFaces = scene.RawBsp.DispFaces()
		displacementMesh = scene.RawBsp.DisplacementMesh()
	}

	for idx := range scene.ClusterLeafs {
		cluster := &scene.ClusterLeafs[idx]
		if !RayIntersectsAxisAlignedBoundingBox(origin, direction, cluster.Mins, cluster.Maxs).Hit {
			continue
		}
		// Faces can be in more than one cluster, but the nearest hit is the same however often a face is tested
		for faceIdx := range cluster.Faces {
			r = nearest(r, rayIntersectsFace(origin, direction, worldMesh, &cluster.Faces[faceIdx]))
		}
		for _, dispIdx := range cluster.DispFaces {
			if dispIdx < len(dispFaces) && dispFaces[dispIdx] < len(scene.RawBsp.Faces()) {
				r = nearest(r, rayIntersectsFace(origin, direction, displacementMesh, &scene.RawBsp.Faces()[dispFaces[dispIdx]]))
			}
		}
	}

	return r
}

// nearest returns whichever of two results hits nearest the ray's origin
func nearest(a, b RayCastResult) RayCastResult {
	if !b.Hit || (a.Hit && a.T <= b.T) {
		return a
	}
	return b
}

// rayIntersectsFace returns where a ray first hits one of the triangles a face is drawn with
func rayIntersectsFace(origin, direction mgl32.Vec3, faceMesh mesh.Mesh, face *graphics.BspFace) (r RayCastResult) {
	vertices := faceMesh.Vertices()
	indices := faceMesh.Indices()
	end := face.Offset() + face.Length()
	if end > len(indices) {
		return r
	}

	var triangle [3]mgl32.Vec3
	for i := face.Offset(); i+2 < end; i += 3 {
		valid := true
		for corner := 0; corner < 3; corner++ {
			v := int(indices[i+corner]) * 3
			if v+2 >= len(vertices) {
				valid = false
				break
			}
			triangle[corner] = mgl32.Vec3{vertices[v], vertices[v+1], vertices[v+2]}
		}
		if valid {
			r = nearest(r, RayIntersectsTriangle(origin, direction, triangle))
		}
	}
	return r
}

func RayIntersectsAxisAlignedBoundingBox(origin, direction, min, max mgl32.Vec3) (r RayCastResult) {
	// Any component of direction could be 0!
	// Address this by using a small number, close to
	// 0 in case any of directions components are 0
	dir := direction
	if dir[0] == 0 {
		dir[0] = 0.00001
	}
	if dir[1] == 0 {
		dir[1] = 0.00001
	}
	if dir[2] == 0 {
		dir[2] = 0.00001
	}

	t1 := float64((min[0] - origin[0]) / dir[0])
	t2 := float64((max[0] - origin[0]) / dir[0])
	t3 := float64((min[1] - origin[1]) / dir[1])
	t4 := float64((max[1] - origin[1]) / dir[1])
	t5 := float64((min[2] - origin[2]) / dir[2])
	t6 := float64((max[2] - origin[2]) / dir[2])

	tmin := math.Max(math.Max(math.Min(t1, t2), math.Min(t3, t4)), math.Min(t5, t6))
	tmax := math.Min(math.Min(math.Max(t1, t2), math.Max(t3, t4)), math.Max(t5, t6))

	// if tmax < 0, ray is intersecting AABB
	// but entire AABB is behing it's origin
	if tmax < 0 {
		return r
	}

	// if tmin > tmax, ray doesn't intersect AABB
	if tmin > tmax {
		return r
	}

	t_result := tmin

	// If tmin is < 0, tmax is closer
	if tmin < 0.0 {
		t_result = tmax
	}

	r.Hit = true
	r.T = t_result
	r.Point = origin.Add(direction.Mul(float32(t_result)))
	//	outResult->t = t_result;
	//	outResult->hit = true;

	//normals := []mgl32.Vec3{
	//	{-1, 0, 0},
	//	{1, 0, 0},
	//	{0, -1, 0},
	//	{0, 1, 0},
	//	{0, 0, -1},
	//	{0, 0, 1},
	//}
	//t := []float32{ t1, t2, t3, t4, t5, t6 }
	//
	//for i := 0; i < 6; i++ {
	//	if CMP(t_result, t[i]) {
	//		outResult->normal = normals[i]
	//	}
	//}

	return r
}

const mollerTrumboreEpsilon = float32(0.0000001)

func RayIntersectsTriangle(rayOrigin mgl32.Vec3, rayVector mgl32.Vec3, inTriangle [3]mgl32.Vec3) (r RayCastResult) {
	// Uses mollerTrumboreRayTriangleIntersection
	vertex0 := inTriangle[0]
	vertex1 := inTriangle[1]
	vertex2 := inTriangle[2]
	var edge1, edge2, h, s, q mgl32.Vec3
	var a, f, u, v float32
	edge1 = vertex1.Sub(vertex0)
	edge2 = vertex2.Sub(vertex0)
	h = rayVector.Cross(edge2)
	a = edge1.Dot(h)
	if a > -mollerTrumboreEpsilon && a < mollerTrumboreEpsilon {
		return r // This ray is parallel to this triangle.
	}
	f = 1.0 / a
	s = rayOrigin.Sub(vertex0)
	u = f * s.Dot(h)

	if u < 0.0 || u > 1.0 {
		return r
	}
	q = s.Cross(edge1)
	v = f * rayVector.Dot(q)

	if v < 0.0 || u+v > 1.0 {
		return r
	}
	// At this stage we can compute t to find out where the intersection point is on the line.
	t := f * edge2.Dot(q)

	if t > mollerTrumboreEpsilon { // ray intersection
		r.Hit = true
		r.T = float64(t)
		r.Point = rayOrigin.Add(rayVector.Mul(t))
		return r
	} else { // This means that there is a line intersection but not a ray intersection.
		return r
	}
}
