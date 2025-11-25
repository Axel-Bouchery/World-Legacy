package inventory

import (
	"fmt"
	"projet-red_WORLD_LEGACY/src/character"
	"projet-red_WORLD_LEGACY/src/enemyfight"
	"strings"
)

func AccessInventory(c *character.Character, e *enemyfight.Enemy) {
	for {
		fmt.Println("\n--- Inventory ---")
		if len(c.Inventory) == 0 {
			fmt.Println("Your inventory is empty.")
		} else {
			for i, item := range c.Inventory {
				fmt.Printf("%d. %s (%d)\n", i+1, item.Name, item.Quantity)
			}
		}
		fmt.Println("0. Exit inventory")

		var choice int
		fmt.Print("\nChoose an option: ")
		fmt.Scan(&choice)

		switch {
		case choice == 0:
			return
		case choice >= 1 && choice <= len(c.Inventory):
			UsePotion(c, e, choice-1)
		default:
			fmt.Println("Invalid option. Try again.")
		}
	}
}

func AddInventory(c *character.Character, itemName string) {
	for i, item := range c.Inventory {
		if item.Name == itemName {
			c.Inventory[i].Quantity++
			fmt.Printf("\n%s quantity increased to %d.\n", itemName, c.Inventory[i].Quantity)
			return
		}
	}
	c.Inventory = append(c.Inventory, character.InventoryItem{Name: itemName, Quantity: 1})
	fmt.Printf("\n%s has been added to your inventory.\n", itemName)
}

func RemoveInventory(c *character.Character, index int) {
	if index < 0 || index >= len(c.Inventory) {
		fmt.Println("Invalid index. Cannot remove item.")
		return
	}
	removedItem := &c.Inventory[index]
	removedItem.Quantity -= 1
	if removedItem.Quantity <= 0 {
		fmt.Printf("\n%s has been removed from your inventory.\n", removedItem.Name)
		c.Inventory = append(c.Inventory[:index], c.Inventory[index+1:]...)
	} else {
		fmt.Printf("\n%s quantity decreased to %d.\n", removedItem.Name, removedItem.Quantity)
	}
}

func UsePotion(c *character.Character, e *enemyfight.Enemy, index int) {
	item := c.Inventory[index]
	switch item.Name {
	case "Health Potion":
		c.HP += 100
		if c.HP > c.HPMax {
			c.HP = c.HPMax
		}
		fmt.Printf("You used a Health Potion ! HP: %d/%d\n", c.HP, c.HPMax)
	case "Poison Potion":
		if e != nil {
			e.HP -= 50
			if e.HP < 0 {
				e.HP = 0
			}
			fmt.Println("You used a Poison Potion !")
			fmt.Println("Enemy will lose 50 HP.")
			fmt.Printf("%d/%d\n", e.HP, e.HPMax)
		} else {
			fmt.Println("No enemy to poison!")
		}
	default:
		fmt.Println("You can't use this item.")
		return
	}
	RemoveInventory(c, index)
}

func EquipItem(c *character.Character, itemName string) bool {
    for _, item := range ItemInfo() {
        if item.Name == itemName {
            if strings.Contains(itemName, "Sword") {
                c.EquippedWeapon = itemName
                c.Damage = 200 + item.Damage
            } else if strings.Contains(itemName, "Armor") {
                c.EquippedArmor = itemName
                c.HPMax += item.HPMax
            }
            return true
        }
    }
    return false
}


func UpgradeWeapon(c *character.Character) {
	items := ItemInfo()
	for _, item := range items {
		if strings.Contains(item.Name, "Sword") {
			currentLevel := strings.Count(c.Inventory[0].Name, "☆")
			if currentLevel < 5 {
				newWeapon := items[currentLevel+1]
				c.Inventory[0] = character.InventoryItem{Name: newWeapon.Name, Quantity: 1}
				c.Damage = newWeapon.Damage
				fmt.Printf("Weapon upgraded to %s! Damage: +%d\n", newWeapon.Name, newWeapon.Damage)
			} else {
				fmt.Println("Weapon already at max level!")
			}
			return
		}
	}
}
