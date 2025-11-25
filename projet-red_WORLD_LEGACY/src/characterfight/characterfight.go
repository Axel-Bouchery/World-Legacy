package characterfight

import (
	"fmt"
	"projet-red_WORLD_LEGACY/src/character"
	"projet-red_WORLD_LEGACY/src/enemyfight"
	"math/rand"
)

func CastSpell(c *character.Character, e *enemyfight.Enemy, spellIndex int) bool {
	if spellIndex < 0 || spellIndex >= len(c.Spells) {
		fmt.Println("Invalid spell!")
		return false
	}
	spell := c.Spells[spellIndex]
	if c.Mana < spell.ManaCost {
		fmt.Println("Not enough mana!")
		return false
	}
	c.Mana -= spell.ManaCost
	if spell.BaseDamage > 0 {
		e.HP -= spell.BaseDamage
		if e.HP < 0 {
			e.HP = 0
		}
		fmt.Printf("You cast %s! Enemy loses %d HP.\n", spell.Name, spell.BaseDamage)
		fmt.Printf("Enemy HP: %d/%d\n", e.HP, e.HPMax)
		return true
	}
	return false
}

func Flee (c *character.Character) bool {
	if rand.Intn(2) == 0 {
		fmt.Println("Are you scared ? Seriously ? For what ? You wouldn't die ? But think about it :")
		fmt.Println("Without death there is no life, as long as there are victors, there will be vanquished...")
		fmt.Println("Facing danger is a source of courage, and courage will allow you to go far in life, to find a job, a woman or a man and maybe children.\n")
		fmt.Println("But you can lose everything overnight.")
		fmt.Println("The person with whom you share your life can leave you.")
		fmt.Println("You can lose your job and end up on the street and end up homeless.")
		fmt.Println("Just because you didn’t have the courage to confront the danger...")
		fmt.Println("Your family may disown you and be socially excluded.")
		fmt.Println("Just 'cause you're fled...")
		fmt.Println("How do you find yourself now ")
		fmt.Println("Do you feel bad and lowered?")
		fmt.Println("It’s normal, 'cause you don’t trust yourself because you are nothing.")
		fmt.Println("Just one person among billions...")
		fmt.Println("While your people believe in you, and you were their only hope...")
		fmt.Println("Now you just gonna go back to your life of less than nothing, trying to save your people who don’t want you anymore...")
		fmt.Println("You have the right to cry, but keep them to drink when you are alone in the desert because you will no longer have friends or people to rely on.")
		fmt.Println("Cry now.")
		fmt.Println("And retry...")
		return true
	}
	fmt.Println("Gotcha ! Nice try coward... Come back here !")
	return true

}
