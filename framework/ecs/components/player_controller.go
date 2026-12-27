package components

import "github.com/galaco/kero/framework/ecs"

// PlayerController marks an entity as player-controlled and stores rotation state.
// This component handles player-specific state like yaw/pitch rotation and player index.
type PlayerController struct {
	// Player identification
	PlayerIndex int // For multiplayer support (0 = first player)

	// Rotation state (in radians), as a camera's orientation holds it (see graphics.ViewAnglesFromSource)
	Yaw   float32 // Horizontal rotation (unbounded)
	Pitch float32 // Vertical rotation, π when level (clamped to [π/2, 3π/2])
}

// IsComponent implements the ecs.Component marker interface
func (PlayerController) IsComponent() {}

// Register PlayerController component with the ECS system
func init() {
	ecs.RegisterComponent[PlayerController](ecs.ComponentTypePlayerController)
}

// NewPlayerController creates a PlayerController component looking in the given direction
func NewPlayerController(playerIndex int, yaw, pitch float32) PlayerController {
	return PlayerController{
		PlayerIndex: playerIndex,
		Yaw:         yaw,
		Pitch:       pitch,
	}
}
