package character

import "fmt"

func (c *Character) AccessBlacksmith() {
	for {
		fmt.Println("\n--- Blacksmith ---")
		fmt.Println("1. Upgrade a weapon (200 golds) -", c.EquippedWeapon) // Upgrade the Current Equipement
		fmt.Println("2. Upgrade an armor (200 golds) -", c.EquippedArmor) // Upgrade the Current Equipement
		fmt.Println("3. Back")

		var choice int
		fmt.Print("\nChoose an option : ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			if c.Gold >= 200 {	//Si Gold actuel supérieur au prix
				c.Gold -= 200 // Acheter 
				fmt.Println("Weapon Upgraded!")
			} else {
				fmt.Println("Not enough money.")
			}
		case 2:
			if c.Gold >= 200 {
				c.Gold -= 200
				fmt.Println("Armor Upgraded!")
			} else {
				fmt.Println("Not enough money.")
			}
		case 3:
			return
		default:
			fmt.Println("Invalid Option.")
		}
	}
}