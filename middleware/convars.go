package middleware

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/galaco/kero/framework/console"
	"github.com/galaco/kero/framework/input"
)

func AddInitialConvars() {
	console.AddCommand("set", "Sets a convar", "set <convar> <value int|string|bool>", func(options string) error {
		if options == "" || strings.Index(options, " ") < 1 {
			return nil
		}

		parts := strings.Split(options, " ")
		if parts[1] == "true" {
			console.SetConvarBoolean(parts[0], true)
			return nil
		}
		if parts[1] == "false" {
			console.SetConvarBoolean(parts[0], false)
			return nil
		}
		i, err := strconv.Atoi(parts[1])
		if err == nil {
			console.SetConvarInt(parts[0], i)
			return nil
		}

		console.SetConvarString(parts[0], parts[1])
		return nil
	})
	console.AddCommand("get", "Returns the current value of a convar", "get <convar>", func(options string) error {
		if options == "" {
			return nil
		}

		parts := strings.Split(options, " ")
		cv := console.GetConvar(parts[0])
		if cv != nil {
			console.PrintInterface(console.LevelInfo, fmt.Sprintf("%s: %s", parts[0], cv.Value))
		}

		return nil
	})

	console.AddConvarBool("developer", "Enable developer mode (more verbose logging)", false)
	console.AddConvarBool("hdr_enable", "Use HDR by default", true)

	// Performance metrics ConVars
	console.AddConvarBool("r_showperf", "Enable performance metrics collection and display", true)
	console.AddConvarInt("r_perfhistory", "Number of performance samples to keep in history", 300)
	console.AddConvarInt("r_perfgraphheight", "Performance graph height in pixels", 200)
	console.AddConvarInt("r_perfgraphwidth", "Performance graph width in pixels", 600)

	// Camera movement ConVars
	console.AddConvarFloat("cam_acceleration", "Camera acceleration rate (units/second^2)", 1024.0)
	console.AddConvarFloat("cam_deceleration", "Camera deceleration multiplier", 512.0)
	console.AddConvarFloat("cam_maxspeed", "Maximum camera movement speed (units/second)", 320.0)

	// Mouse look ConVars (Source semantics: degrees per count = m_yaw|m_pitch * m_sensitivity)
	console.AddConvarFloat("m_sensitivity", "Mouse sensitivity multiplier", input.DefaultMouseSensitivity)
	console.AddConvarFloat("m_yaw", "Mouse yaw factor (degrees per count)", input.DefaultMouseYaw)
	console.AddConvarFloat("m_pitch", "Mouse pitch factor (degrees per count, negative inverts)", input.DefaultMousePitch)

	// Player movement ConVars
	console.AddConvarBool("sv_noclip", "Enable noclip mode (fly through walls)", false)
	console.AddConvarFloat("sv_noclip_speed", "Noclip movement speed (units/second)", 500.0)

	// Noclip toggle command
	console.AddCommand("noclip", "Toggle noclip mode", "", func(options string) error {
		current := console.GetConvarBoolean("sv_noclip")
		console.SetConvarBoolean("sv_noclip", !current)
		if !current {
			console.PrintString(console.LevelSuccess, "noclip ON")
		} else {
			console.PrintString(console.LevelInfo, "noclip OFF")
		}
		return nil
	})

	// Player collision debugging ConVars
	console.AddConvarBool("r_drawplayercollision", "Draw player collision capsule", false)
	console.AddConvarBool("r_drawplayerhits", "Draw player collision hit points and normals", false)

	// Toggle command for player debug visuals
	console.AddCommand("r_toggleplayerdebug", "Toggle all player collision debug visuals", "", func(options string) error {
		current := console.GetConvarBoolean("r_drawplayercollision")
		console.SetConvarBoolean("r_drawplayercollision", !current)
		console.SetConvarBoolean("r_drawplayerhits", !current)
		if !current {
			console.PrintString(console.LevelSuccess, "Player collision debug ON")
		} else {
			console.PrintString(console.LevelInfo, "Player collision debug OFF")
		}
		return nil
	})
}
