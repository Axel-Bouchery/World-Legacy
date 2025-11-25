package lore

import (
	"fmt"
	"time"
)

// Print History
func DisplayPrologue() {
	time.Sleep(1 * time.Second)
	fmt.Println("\n--- Prologue ---")
	fmt.Println("Millennia ago, when the heavens were still young, an ancient rune was forged by forgotten beings.")
	time.Sleep(5 * time.Second)
	fmt.Println("Engraved in a single stone, it was able to grant a single wish.")
	time.Sleep(4 * time.Second)
	fmt.Println(",")
	time.Sleep(3 * time.Second)
	fmt.Println("\nLegends tell that she was sealed in a lost temple, hidden in the heart of a cursed land, where no one could find her without shedding the blood of her enemies.")
	time.Sleep(11 * time.Second)
}

func HumanPrologue() {
	fmt.Println("\n--- Humans: The Collapse ---")
	fmt.Println("\nHumans once ruled the surface of the Earth. Their cities shone, their kingdoms stretched as far as the eye could see.")
	time.Sleep(8 * time.Second)
	fmt.Println("But their thirst for power corrupts them.")
	time.Sleep(3 * time.Second)
	fmt.Println("Wars succeeded, betrayals multiplied, and their own weapons turned against them.")
	time.Sleep(6 * time.Second)
	fmt.Println("Today, their kingdoms are nothing but ruins, their people wander, hungry and desperate.")
	time.Sleep(7 * time.Second)
	fmt.Println("\nYet, a glimmer of hope remains: the Rune of Time.")
	time.Sleep(4 * time.Second)
	fmt.Println("If a Human could seize it, they could erase the wars, restore order and bring back peace.")
	time.Sleep(5 * time.Second)
	fmt.Println("But for that, it would be necessary to cross the cursed lands of the Xal'Vars and face the anger of the Solaris...")
	fmt.Println("\n - Peace... but at what price ?")
	time.Sleep(8 * time.Second)
}

func XalVarsPrologue() {
	fmt.Println("\n--- Xal'Vars, The Fall ---")
	fmt.Println("\nLong before Humans, the Xal'Vars dominated this world.")
	time.Sleep(5 * time.Second)
	fmt.Println("Masters of the depths, they crafted mountains and tamed volcanoes.")
	time.Sleep(5 * time.Second)
	fmt.Println("The Humans, in their arrogance, drove them underground, condemning them to live in darkness.")
	time.Sleep(5 * time.Second)
	fmt.Println("Now, the Xal'Vars only dream of revenge. They want to take back what was stolen from them.")
	time.Sleep(5 * time.Second)
	fmt.Println("With the Rune, they could shake the Earth, engulf human cities and reduce their enemies to dust.")
	fmt.Println("\n - The surface belongs to us. And we will take it back in blood!")
	time.Sleep(10 * time.Second)
}

func SolarisPrologue() {
	fmt.Println("\n--- The Solaris: Exile ---")
	fmt.Println("\nThey came from the heavens, fleeing their dying world.")
	time.Sleep(5 * time.Second)
	fmt.Println("The Solaris, beings of light and magic, arrived on Earth aboard ships, looking for a new home.")
	time.Sleep(5 * time.Second)
	fmt.Println("But they found only a world already torn by war.")
	time.Sleep(4 * time.Second)
	fmt.Println("\nTheir home planet is now just a memory, destroyed by the explosion of a supernova.")
	time.Sleep(5 * time.Second)
	fmt.Println("Without the Rune, they are condemned to wander eternally, strangers on a land that does not want them.")
	time.Sleep(6 * time.Second)
	fmt.Println("\n - We only ask for one thing: a home. And if we must burn this world to build a new one, then so be it.")
	time.Sleep(12 * time.Second)
}

func YouPrologue() {
	fmt.Println("\nToday, the three races are fighting for the Rune.")
	time.Sleep(4 * time.Second)
	fmt.Println("You are only one among millions, chosen by fate to represent your people.")
	time.Sleep(4 * time.Second)
	fmt.Println("Your journey begins here, in the shadow of the cursed temple, where the Rune awaits you...")
	time.Sleep(3 * time.Second)
}
