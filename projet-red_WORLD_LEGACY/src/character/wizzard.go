package character

import (
	"bufio"
	"fmt"
	"os"
)

func (c *Character) AccessWizzard() {
	fmt.Println("\n--- Wizzard ---")
	fmt.Println("1. Upgrade a Spell (200 golds)")
	fmt.Println("2. Change your Spell")
	fmt.Println("3. Back")

	var choice int
	fmt.Print("\nChoose an option : ")
	fmt.Scanln(&choice)

	switch choice {
	case 1:
		if c.Gold >= 200 {
			c.Gold -= 200
			fmt.Println("Spell Upgraded !")
		} else {
			fmt.Println("Not enought money.")
		}
	case 2:
		fmt.Println("Spell Changed!")
	case 3:
		return 
	default:
		bufio.NewReader(os.Stdin).ReadString('\n')
	}
}

// He is useless too