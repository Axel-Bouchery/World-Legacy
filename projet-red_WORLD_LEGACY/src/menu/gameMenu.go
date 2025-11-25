package menu

import (
	"fmt"
	"projet-red_WORLD_LEGACY/src/character"
	"projet-red_WORLD_LEGACY/src/enemyfight"
	"projet-red_WORLD_LEGACY/src/inventory"
	"projet-red_WORLD_LEGACY/src/trader"
	"os"
	"projet-red_WORLD_LEGACY/src/fight"
)
// Menu
func DisplayGameMenu(c *character.Character, e *enemyfight.Enemy) {
	for {
		fmt.Println("\n--- Game Menu ---")
		fmt.Println("1. Character information")
		fmt.Println("2. Continue")
		fmt.Println("3. Inventory")
		fmt.Println("4. Trader")
		fmt.Println("5. Blacksmith")
		fmt.Println("6. Back")
		fmt.Println("7. Exit Game")

		var choice int
		fmt.Print("\nChoose an option : ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			c.DisplayInfo()
		case 2:
    	fmt.Println("\nContinue")
    	fight.DisplayFight(c, e)
		case 3:
			inventory.AccessInventory(c, e)
		case 4:
			trader.AccessTrader(c)
		case 5:
			c.AccessBlacksmith()
		case 6:
			fmt.Println("\nReturning to previous menu...")
			return
		case 7:
			fmt.Println("\nThanks for playing!")
			os.Exit(0)
		default:
			fmt.Println("Invalid Option. Try again.")
		}
	}
}
