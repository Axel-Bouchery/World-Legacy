package character

import (
	"fmt"
	"strings"
)

// Race Available
type Race string

const (
	Human   Race = "Human"
	XalVars Race = "Xal'Vars"
	Solaris Race = "Solaris"
)

type InventoryItem struct {
	Name     string
	Quantity int
}

// Stats Main Player
type Character struct {
	Name           string
	Race           Race
	Level          int
	XP             int
	ManaMax        int
	Mana           int
	HPMax          int
	HP             int
	Gold           int
	Inventory      []InventoryItem
	Damage         int
	BaseDamage     int
	Spells         []Spell
	EquippedWeapon string
	EquippedArmor  string
}

// Initialisation Character
func InitCharacter(name string, race Race) Character {
	name = strings.ToTitle(name[:1]) + strings.ToLower(name[1:])
	// Basics Stats
	var hpMax, damage, mana int
	switch race {
		// Balanced based on Race
	case Human:
		hpMax = 1000
		mana = 100
		damage = 200
	case XalVars:
		hpMax = 800
		mana = 100
		damage = 250
	case Solaris:
		hpMax = 1200
		mana = 100
		damage = 150
	}
	spells := []Spell{ //Spell Dispo
        {Name: "Fireball", ManaCost: 50, BaseDamage: 100},
        {Name: "Lightning", ManaCost: 40, BaseDamage: 80},
	}
	return Character{
		// Show Stats
        Name:           name,
        Race:           race,
        Level:          1,
        XP:             0,
        ManaMax:        100,
        Mana:           mana,
        HPMax:          hpMax,
        HP:             hpMax,
        Gold:           100,
        Damage:         damage,
        BaseDamage:     damage,
        Spells:         spells,
        EquippedWeapon: "Sword",
        EquippedArmor:  "Armor",
        Inventory: []InventoryItem{
            {Name: "Health Potion", Quantity: 1},
		},
	}
}

func (c *Character) DisplayInfo() {
	for {
		fmt.Println("\n--- Character Information ---")
		fmt.Printf("Name:    %s\n", c.Name)
		fmt.Printf("Race:    %s\n", c.Race)
		fmt.Printf("Level:   %d\n", c.Level)
		fmt.Printf("HP:      %d / %d\n", c.HP, c.HPMax)
		fmt.Printf("Damage : %d\n", c.Damage)
		fmt.Printf("Gold:    %d\n", c.Gold)

		fmt.Println("\nInventory:")
		if len(c.Inventory) == 0 {
			fmt.Println("  (empty)") // if there nothing is the inventory, return empty
		} else {
			for i, item := range c.Inventory {
				fmt.Printf("  %d. %s (x%d)\n", i+1, item.Name, item.Quantity) // %d, %s and (x%) will say the type of var. Var are after
			}
		}

		fmt.Println("\n0. Back")
		var choice int
		fmt.Print("\nEnter 0 to return: ")
		fmt.Scan(&choice)
		if choice == 0 { // exit Character information
			break
		} else {
			fmt.Println("Invalid choice. Enter 0 to go back.")
		}
	}
}

func LevelUp(c *Character) {
	if c.XP >= 100 {
		c.Level += 1
		c.XP = c.XP % 100
		c.HPMax += 100
		c.Damage += 25
		c.HP += 50
		c.ManaMax += 20
		c.Mana = c.ManaMax
	}
}
