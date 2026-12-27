package graphics

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestCamera_ModelMatrix(t *testing.T) {
	c := NewCamera(90, 16/9)
	actual := c.ModelMatrix()
	expected := mgl32.Ident4()

	if !actual.ApproxEqual(expected) {
		t.Error("unexpected matrix from camera modelMatrix, expected an identity matrix")
	}
}

func TestCamera_ViewMatrix(t *testing.T) {
	t.Skip()
}

func TestCamera_ProjectionMatrix(t *testing.T) {
	t.Skip()
}

func TestCamera_Update(t *testing.T) {
	t.Skip()
}

// sourceForward is the direction Source engine angles face
func sourceForward(angles mgl32.Vec3) mgl32.Vec3 {
	pitch, yaw := float64(mgl32.DegToRad(angles[0])), float64(mgl32.DegToRad(angles[1]))
	return mgl32.Vec3{
		float32(math.Cos(pitch) * math.Cos(yaw)),
		float32(math.Cos(pitch) * math.Sin(yaw)),
		float32(-math.Sin(pitch)),
	}
}

func TestCameraSetSourceAngles(t *testing.T) {
	cases := []mgl32.Vec3{
		{0, 0, 0},   // east, +X
		{0, 90, 0},  // north, +Y
		{0, 180, 0}, // west
		{0, 270, 0}, // south
		{0, -45, 0},
		{30, 135, 0}, // looking down
		{-60, 10, 0}, // looking up
		{0, 90, 25},  // roll does not change where the camera faces
	}
	for _, angles := range cases {
		camera := NewCamera(mgl32.DegToRad(90), 16.0/9)
		camera.SetSourceAngles(angles)
		if want := sourceForward(angles); camera.direction.Sub(want).Len() > 1e-5 {
			t.Errorf("angles %v: camera faces %v, want %v", angles, camera.direction, want)
		}
		// Up is up, so the view is not rolled or upside down
		if camera.up.Z() <= 0 && angles[0] > -90 && angles[0] < 90 {
			t.Errorf("angles %v: camera's up is %v", angles, camera.up)
		}
	}
}

// Players clamp their pitch to [π/2, 3π/2] (straight up to straight down), so any spawn pitch must be in that range
func TestViewAnglesFromSourcePitchRange(t *testing.T) {
	for _, pitch := range []float32{-90, -45, 0, 45, 90} {
		_, converted := ViewAnglesFromSource(mgl32.Vec3{pitch, 0, 0})
		if converted < math.Pi/2-1e-5 || converted > 3*math.Pi/2+1e-5 {
			t.Errorf("pitch %v converted to %v, outside [π/2, 3π/2]", pitch, converted)
		}
	}
	if _, level := ViewAnglesFromSource(mgl32.Vec3{}); level != math.Pi {
		t.Errorf("a level view converted to pitch %v, want π", level)
	}
}
