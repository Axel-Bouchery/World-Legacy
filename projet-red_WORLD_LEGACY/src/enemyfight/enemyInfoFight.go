package enemyfight

import (
	//"strings"
	"fmt"
	"projet-red_WORLD_LEGACY/src/character"
)

type Race string

const (
	Human    Race = "Human"
	XalVars  Race = "Xal'Vars"
	Solaris  Race = "Solaris"
	Guardian Race = "Guardian"
)

type Enemy struct {
	Name    string
	Race    Race
	Level   int
	HPMax   int
	HP      int
	Dommage int
}

// ennemy if character race is human
func HumanEnemyInfo() []Enemy {
	return []Enemy{
		Enemy{"Duranki", XalVars, 1, 700, 700, 150},
		Enemy{"Gloomer", XalVars, 5, 1300, 1300, 270},
		Enemy{"Zarveths", XalVars, 20, 1700, 1700, 440},
		Enemy{"Tæ-khûn", Solaris, 3, 1150, 1150, 200},
		Enemy{"Vrækh ûnïs", Solaris, 10, 1400, 1400, 170},
		Enemy{"Cosmirans", Solaris, 50, 2300, 2300, 500},
		Enemy{"The Natio", Guardian, 100, 5000, 5000, 700},
	}
}

// ennemy if character race is XalVars
func XalVarsEnemyInfo() []Enemy {
	return []Enemy{
		Enemy{"Tæ-khûn", Solaris, 1, 1150, 1150, 75},
		Enemy{"Vrækh ûnïs", Solaris, 3, 1400, 1400, 150},
		Enemy{"Cosmirans", Solaris, 5, 1800, 1800, 200},
		Enemy{"Santa Claus", Human, 10, 1300, 1300, 210},
		Enemy{"Doriannus", Human, 20, 1500, 1500, 255},
		Enemy{"Guigui-Gangster", Human, 50, 2000, 2000, 560},
		Enemy{"The Natio", Guardian, 100, 5000, 5000, 700},
	}
}

func SolarisEnemyInfo() []Enemy {
	return []Enemy{
		Enemy{"Duranki", XalVars, 1, 1000, 1000, 150},
		Enemy{"Gloomer", XalVars, 5, 1050, 1050, 160},
		Enemy{"Zarveths", XalVars, 20, 1150, 1150, 200},
		Enemy{"Santa Claus", Human, 10, 1300, 1300, 210},
		Enemy{"Doriannus", Human, 20, 1500, 1500, 255},
		Enemy{"Guigui-Gangster", Human, 50, 2000, 2000, 560},
		Enemy{"The Natio", Guardian, 100, 5000, 5000, 700},
	}
}

// ça aussi c'est useless mais ça allait etre marrant

func EnnemyAttack(c *character.Character, e *Enemy) int {
	c.HP -= e.Dommage
	return c.HP
}

func IsDeadEnnemy(e *Enemy, c *character.Character) bool {
	if e.HP <= 0 {
		fmt.Println("Enemy Slain. \nWell Done !")
		c.XP += e.Level * 10
		c.Gold += e.Level * 50
		return true
	}
	return false
}

func DisplayEnemyInfo(e *Enemy) {
	fmt.Println("\n--- Enemy Information ---")
	fmt.Printf("Name:  %s\n", e.Name)
	fmt.Printf("Race:  %s\n", e.Race)
	fmt.Printf("Level: %d\n", e.Level)
	fmt.Printf("HP:    %d / %d\n", e.HP, e.HPMax)
	fmt.Printf("Damage: %d\n", e.Dommage)
}
