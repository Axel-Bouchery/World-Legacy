package lore

import (
	"fmt"
	"time"
)

func Epilogue() {
	time.Sleep(1 * time.Second)
	fmt.Println("\n--- Epilogue ---")
	fmt.Println("Well done ! The Nation has been slain !")
	time.Sleep(3 * time.Second)
	fmt.Println("You enter the temple, you take the Rune to bring it to your people.")
	time.Sleep(4 * time.Second)
	fmt.Println("You're the hero, the hero who had slain the Natio.")
	time.Sleep(3 * time.Second)
	fmt.Println("Everyone acclaims you, you are the saviors for their race.")
	time.Sleep(3 * time.Second)
	fmt.Println("You use the Rune... and everything becomes black.")
	time.Sleep(3 * time.Second)
	fmt.Println("You open your eyes and you are facing a flowered, green and war-free Earth.")
	time.Sleep(5 * time.Second)
	fmt.Println("Your people can from now on live in peace and harmony.")
	time.Sleep(6 * time.Second)
	fmt.Println("But the sky darkened and suddenly...")
	time.Sleep(5 * time.Second)
	fmt.Println("To be continued ->")
}

//le boss n'arrive pas, c'est useless