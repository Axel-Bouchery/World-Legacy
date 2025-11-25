package trader

import (
	"fmt"
	"projet-red_WORLD_LEGACY/src/inventory"
	"projet-red_WORLD_LEGACY/src/character"
)

// AccessTrader affiche le menu du trader et permet d'acheter des objets
func AccessTrader(c *character.Character) {
	for {
		fmt.Println("\n--- Trader ---")
		fmt.Println("1. Health Potion (50 golds)")
		fmt.Println("2. Poison Potion (30 golds)")
		fmt.Println("3. Upgrade Inventory (100 golds)")
		fmt.Println("4. Back")

		var choice int
		fmt.Print("\nChoose an option : ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			if c.Gold >= 50 {
				c.Gold -= 50
				inventory.AddInventory(c, "Health Potion") // add inventory
			} else {
				fmt.Println("Not enough money.")
			}
		case 2:
			if c.Gold >= 30 {
				c.Gold -= 30
				inventory.AddInventory(c, "Poison Potion") // add inventory
				fmt.Println("Poison Potion bought!")
			} else {
				fmt.Println("Not enough money.")
			}
		case 3:
			if c.Gold >= 100 {
				c.Gold -= 100
				inventory.AddInventory(c, "Inventory Upgrade")
				fmt.Println("Inventory Upgraded!")
			} else {
				fmt.Println("Not enough money.")
			}
		case 4:
			return // trader leave
		default:
			fmt.Println("Invalid Option.")
		}
	}
}