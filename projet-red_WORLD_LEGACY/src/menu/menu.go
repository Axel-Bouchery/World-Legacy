package menu

import (
	"fmt"
	"os"
	"projet-red_WORLD_LEGACY/src/character"
	"projet-red_WORLD_LEGACY/src/enemyfight"
	"projet-red_WORLD_LEGACY/src/lore"
	//"projet-red_WORLD_LEGACY/src/rules"
)

// Main Menu
func DisplayMainMenu() int {
	fmt.Println("\n--- World Legacy : The Rune of Time ---")
	fmt.Println("1. Prologue")
	fmt.Println("2. New Game")
	fmt.Println("3. Rules")
	fmt.Println("4. Leave")

	var choice int
	fmt.Print("\nChoose an option : ")
	fmt.Scan(&choice)
	return choice
}

// Race Choice
func DisplayRaceSelection() (character.Race, []enemyfight.Enemy) {
	fmt.Println("\n--- Race Choice ---")
	fmt.Println("1. Human")
	fmt.Println("2. Xal'Vars")
	fmt.Println("3. Solaris")

	var raceChoice int
	fmt.Print("\nRace Choice : ")
	fmt.Scan(&raceChoice)

	switch raceChoice {
	case 1:
		return character.Human, enemyfight.HumanEnemyInfo()
	case 2:
		return character.XalVars, enemyfight.XalVarsEnemyInfo()
	case 3:
		return character.Solaris, enemyfight.SolarisEnemyInfo()
	default:
		fmt.Println("Invalid choice. Human by default.")
		return character.Human, enemyfight.HumanEnemyInfo()
	}
}

func DisplayStartMenu() {
	for {
		choice := DisplayMainMenu()

		switch choice {
		case 1:
			lore.DisplayPrologue()
			lore.HumanPrologue()
			lore.XalVarsPrologue()
			lore.SolarisPrologue()
			lore.YouPrologue()
		case 2:
			playerRace, ennemies := DisplayRaceSelection()
			if len(ennemies) == 0 {
				ennemies = enemyfight.HumanEnemyInfo()
				playerRace = character.Human
			}
			var name string
			fmt.Print("\nWhat is your name? : ")
			fmt.Scan(&name)
			player := character.InitCharacter(name, playerRace)
			firstEnnemy := &ennemies[0]
			DisplayGameMenu(&player, firstEnnemy)
		case 3:
			// rules.DisplayRules1()
			// rules.DisplayRules2()
			// rules.DisplayRules3()
			// rules.HaveaNiceGame()
		case 4:
			fmt.Println("\nThank's for your participation !")
			os.Exit(0)
		default:
			fmt.Println("\nInvalid Option. Retry.")
		}
	}
}
