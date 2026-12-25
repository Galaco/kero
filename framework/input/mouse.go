package input

import (
	"github.com/galaco/kero/framework/console"
	"github.com/galaco/tinygametools"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/go-gl/mathgl/mgl32"
)

type mouse struct {
	window     *tinygametools.Window
	mouse      *tinygametools.Mouse
	xOld, yOld float64
	// hasPrev is false until the first cursor event after a (un)lock, so the
	// first delta isn't measured against a stale or default position.
	hasPrev bool
}

func (m *mouse) LockMousePosition() {
	handle := m.window.Handle()
	handle.SetInputMode(glfw.CursorMode, glfw.CursorDisabled)
	// Raw motion bypasses OS pointer acceleration and scaling where the
	// platform supports it (Windows, X11). macOS does not.
	if glfw.RawMouseMotionSupported() {
		handle.SetInputMode(glfw.RawMouseMotion, glfw.True)
	}
	m.hasPrev = false
}

func (m *mouse) UnlockMousePosition() {
	handle := m.window.Handle()
	if glfw.RawMouseMotionSupported() {
		handle.SetInputMode(glfw.RawMouseMotion, glfw.False)
	}
	handle.SetInputMode(glfw.CursorMode, glfw.CursorNormal)
	m.hasPrev = false
}

func (m *mouse) SetBoundWindow(win *tinygametools.Window) {
	m.window = win
}

func (m *mouse) RegisterExternalMousePositionCallback(callback func(x, y float64)) {
	m.mouse.AddMousePosCallback(func(window *glfw.Window, xpos float64, ypos float64) {
		if !m.hasPrev {
			m.xOld, m.yOld = xpos, ypos
			m.hasPrev = true
		}

		callback(xpos-m.xOld, ypos-m.yOld)
		m.xOld = xpos
		m.yOld = ypos
	})
}

// Source engine defaults: degrees of rotation per mouse count, before sensitivity.
const (
	DefaultMouseYaw         = float32(0.022)
	DefaultMousePitch       = float32(0.022)
	DefaultMouseSensitivity = float32(2.5)
)

// LookAngles converts a mouse delta (in counts) into yaw and pitch deltas in
// radians, using Source's model: degrees = counts * m_yaw|m_pitch * m_sensitivity.
func LookAngles(dx, dy float32) (yaw, pitch float32) {
	sens := console.GetConvarFloat("m_sensitivity")
	if sens <= 0 {
		sens = DefaultMouseSensitivity
	}
	mYaw := console.GetConvarFloat("m_yaw")
	if mYaw == 0 {
		mYaw = DefaultMouseYaw
	}
	mPitch := console.GetConvarFloat("m_pitch")
	if mPitch == 0 {
		mPitch = DefaultMousePitch
	}
	return mgl32.DegToRad(dx * mYaw * sens), mgl32.DegToRad(dy * mPitch * sens)
}
