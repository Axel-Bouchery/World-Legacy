package characterfight

import (
	"projet-red_WORLD_LEGACY/src/character"
	"projet-red_WORLD_LEGACY/src/enemyfight"
)

func IsDead(c *character.Character) bool {
	result := false
	if c.HP <= 0 {
		result = true
	}
	return result
}

func YouAutoAttack(c *character.Character, e *enemyfight.Enemy) int { // Damage Auto
	e.HP -= c.Damage
	return e.HP
}
