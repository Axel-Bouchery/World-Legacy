package inventory

import (
	//"fmt"
	"projet-red_WORLD_LEGACY/src/character"
)

type Item struct {
	Name       string
	Damage	   int
	HPMax      int
}

func ItemInfo() []Item {
	return []Item{
		//☆ = Equipement Level
		Item{"Sword", 30, 0},
		Item{"Sword ☆", 70, 0},
		Item{"Sword ☆☆", 110, 0},
		Item{"Sword ☆☆☆", 160, 0},
		Item{"Sword ☆☆☆☆", 230, 0},
		Item{"Sword ☆☆☆☆☆", 300, 0},

		Item{"Armor", 0, 150},
		Item{"Armor ☆", 0, 300},
		Item{"Armor ☆☆", 0, 600},
		Item{"Armor ☆☆☆", 0, 1050},
		Item{"Armor ☆☆☆☆", 0, 1550},
		Item{"Armor ☆☆☆☆☆", 0, 2200},
	}
}

func CharacterSword(c *character.Character, i *Item) {
    c.Damage += i.Damage
    c.HPMax += i.HPMax
}
