package character

import (
	//"fmt"
	//"math/rand"
)

type Spell struct {
	Name       string
	ManaCost   int
	BaseDamage int
}

func SpellsInfo() []Spell {
	return []Spell {
	//☆ = Level du Sort	
	Spell{"Fireball", 50, 300},
	Spell{"Fireball ☆", 51, 310},
	Spell{"Fireball ☆☆", 52, 330},
	Spell{"Fireball ☆☆☆", 53, 360},
	Spell{"Fireball ☆☆☆☆", 54, 400},
	Spell{"Fireball ☆☆☆☆☆", 55, 450},
	
	Spell{"Lightning ", 40, 260},
	Spell{"Lightning ☆", 41, 260},
	Spell{"Lightning ☆☆", 42, 260},
	Spell{"Lightning ☆☆☆", 43, 260},
	Spell{"Lightning ☆☆☆☆", 44, 260},
	Spell{"Lightning ☆☆☆☆☆", 45, 260},

	Spell{"Apocalypse", 95, 650},
	Spell{"Apocalypse ☆", 96, 650},
	Spell{"Apocalypse ☆☆", 97, 650},
	Spell{"Apocalypse ☆☆☆", 98, 650},
	Spell{"Apocalypse ☆☆☆☆", 99, 650},
	Spell{"Apocalypse ☆☆☆☆☆", 100, 650},	
	}
}

// On a galéré du coup c'est useless ça, dsl
