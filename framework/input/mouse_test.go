package input

import (
	"math"
	"testing"

	"github.com/galaco/kero/framework/console"
	"github.com/go-gl/mathgl/mgl32"
)

func TestLookAngles(t *testing.T) {
	console.AddConvarFloat("m_sensitivity", "", 2)
	console.AddConvarFloat("m_yaw", "", 0.022)
	console.AddConvarFloat("m_pitch", "", -0.022)

	yaw, pitch := LookAngles(10, 5)

	// 10 counts * 0.022 deg * 2 = 0.44 deg; 5 * -0.022 * 2 = -0.22 deg
	if want := mgl32.DegToRad(0.44); math.Abs(float64(yaw-want)) > 1e-7 {
		t.Errorf("yaw = %v, want %v", yaw, want)
	}
	if want := mgl32.DegToRad(-0.22); math.Abs(float64(pitch-want)) > 1e-7 {
		t.Errorf("pitch = %v, want %v", pitch, want)
	}
}
