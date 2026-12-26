package ecs

// Entity is a unique identifier for an entity in the world.
// It's just an ID - all data is stored in components.
//
// Its low 32 bits are the entity's index in the world, and its high 32 bits the generation of that index, which
// changes each time a destroyed entity's index is reused. A handle kept after its entity was destroyed therefore
// never refers to the entity that reuses its index: the world treats it as dead.
type Entity uint64

// newEntity makes the handle of the entity at index, in its given generation
func newEntity(index, generation uint32) Entity {
	return Entity(uint64(generation)<<32 | uint64(index))
}

// Index returns the entity's index in its world
func (e Entity) Index() uint32 {
	return uint32(e)
}

// Generation returns how many times the entity's index had been reused when it was created
func (e Entity) Generation() uint32 {
	return uint32(e >> 32)
}

const (
	// NullEntity represents an invalid/non-existent entity
	NullEntity Entity = 0
)

// EntityEntry tracks the lifecycle of an entity
type EntityEntry struct {
	ID         Entity // The handle of the entity using this entry, in its current generation
	Generation uint32 // Incremented each time the entry is reused
	Alive      bool
}

// IsAlive returns true if this entity ID is currently valid
func (e EntityEntry) IsAlive() bool {
	return e.Alive
}

// IsNull returns true if this is the null entity
func (e Entity) IsNull() bool {
	return e == NullEntity
}
