package fight

import (
	"fmt"
	"os"
	"projet-red_WORLD_LEGACY/src/character"
	"projet-red_WORLD_LEGACY/src/characterfight"
	"projet-red_WORLD_LEGACY/src/enemyfight"
	"projet-red_WORLD_LEGACY/src/inventory"
)

func DisplayFight(c *character.Character, e *enemyfight.Enemy) {
	fmt.Printf("\n--- COMBAT: %s (Level %d) ---\n", e.Name, e.Level)

	for !characterfight.IsDead(c) && !enemyfight.IsDeadEnnemy(e, c) {
		YourTurn(c, e)
		if characterfight.IsDead(c) || enemyfight.IsDeadEnnemy(e, c) {
			break
		}
		EnemyTurn(c, e)
	}

	FightEnd(c, e)
}

func YourTurn(c *character.Character, e *enemyfight.Enemy) int {
	for {
		choice := DislayFightMenu(c, e)
		switch choice {
		case 1:
			c.DisplayInfo()
			return c.HP
		case 2:
			enemyfight.DisplayEnemyInfo(e)
			return c.HP
		case 3:
			characterfight.YouAutoAttack(c, e)
			fmt.Printf("You deal %d damage! Enemy HP: %d/%d\n", c.Damage, e.HP, e.HPMax)
			return c.HP
		case 4:
			if !characterfight.CastSpell(c, e, 0) {
				return c.HP
			}
			return c.HP
		case 5:
			if !characterfight.CastSpell(c, e, 1) {
				return c.HP
			}
			return c.HP
		case 6:
			inventory.AccessInventory(c, e)
			return c.HP
		case 7:
			if characterfight.Flee(c) {
				os.Exit(0)
			}
			return c.HP
		case 8:
			fmt.Println("Coward!")
			os.Exit(0)
		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}


func DislayFightMenu(c *character.Character, e *enemyfight.Enemy) int {
	fmt.Println("\n--- Combat Menu ---")
	fmt.Printf("HP: %d/%d | Mana: %d/%d | Gold: %d\n", c.HP, c.HPMax, c.Mana, c.ManaMax, c.Gold)
	fmt.Println("1. Character Info")
	fmt.Println("2. Enemy Info")
	fmt.Println("3. Auto Attack")
	fmt.Println("4. Cast Fireball (50 Mana)")
	fmt.Println("5. Cast Lightning (40 Mana)")
	fmt.Println("6. Use Item")
	fmt.Println("7. Flee (50% chance)")
	fmt.Println("8. Quit Game")

	var choice int
	fmt.Print("\nChoose an action: ")
	fmt.Scan(&choice)
	return choice
}

func EnemyTurn(c *character.Character, e *enemyfight.Enemy) int {
	fmt.Printf("\n%s attacks! ", e.Name)
	enemyfight.EnnemyAttack(c, e)
	fmt.Printf("You take %d damage! HP: %d/%d\n", e.Dommage, c.HP, c.HPMax)
	return e.HP
}

func FightEnd(c *character.Character, e *enemyfight.Enemy) {
	if characterfight.IsDead(c) {
		fmt.Println("\n--- DEFEAT ---")
		fmt.Println("You have been slain.")
		os.Exit(0)
	} else {
		fmt.Printf("\n--- VICTORY ---\n")
		fmt.Printf("You gained %d XP and %d gold!\n", e.Level*10, e.Level*50)
	}
}
