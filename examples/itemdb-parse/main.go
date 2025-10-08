package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhaori96/ro-toolkit/pkg/itemdb"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: itemdb-parse <item_db.txt>")
		os.Exit(1)
	}

	filename := os.Args[1]

	// Read item database file
	data, err := os.ReadFile(filename)
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	// Parse database
	db, err := itemdb.Parse(data)
	if err != nil {
		log.Fatalf("Failed to parse database: %v", err)
	}

	fmt.Printf("Loaded %d items from %s\n\n", db.Count(), filename)

	// Example 1: Get item by ID
	if item, ok := db.GetByID(501); ok {
		fmt.Printf("Item #501:\n")
		fmt.Printf("  AegisName: %s\n", item.AegisName)
		fmt.Printf("  Name: %s\n", item.Name)
		fmt.Printf("  Type: %d\n", item.Type)
		fmt.Printf("  Buy: %d\n", item.Buy)
		fmt.Printf("  Sell: %d\n", item.Sell)
		fmt.Printf("  Weight: %d\n", item.Weight)
		fmt.Println()
	}

	// Example 2: Get item by AegisName
	if item, ok := db.GetByAegisName("Red_Potion"); ok {
		fmt.Printf("Found item by AegisName 'Red_Potion': %s (ID: %d)\n\n", item.Name, item.ID)
	}

	// Example 3: Find items by name
	results := db.FindByName("Potion")
	fmt.Printf("Found %d items matching 'Potion':\n", len(results))
	for i, item := range results {
		if i >= 5 {
			fmt.Printf("  ... and %d more\n", len(results)-5)
			break
		}
		fmt.Printf("  - %s (ID: %d, Buy: %d)\n", item.Name, item.ID, item.Buy)
	}
	fmt.Println()

	// Example 4: Find items by type
	weapons := db.FindByType(itemdb.ItemTypeWeapon)
	fmt.Printf("Found %d weapons:\n", len(weapons))
	for i, item := range weapons {
		if i >= 5 {
			fmt.Printf("  ... and %d more\n", len(weapons)-5)
			break
		}
		fmt.Printf("  - %s (ID: %d, ATK: %d)\n", item.Name, item.ID, item.ATK)
	}
	fmt.Println()

	// Example 5: Statistics
	allItems := db.GetAllItems()
	var totalWeapons, totalArmor, totalCards, totalConsumables int
	for _, item := range allItems {
		switch item.Type {
		case itemdb.ItemTypeWeapon:
			totalWeapons++
		case itemdb.ItemTypeArmor:
			totalArmor++
		case itemdb.ItemTypeCard:
			totalCards++
		case itemdb.ItemTypeHealing, itemdb.ItemTypeUsable:
			totalConsumables++
		}
	}

	fmt.Println("Database Statistics:")
	fmt.Printf("  Total Items: %d\n", db.Count())
	fmt.Printf("  Weapons: %d\n", totalWeapons)
	fmt.Printf("  Armor: %d\n", totalArmor)
	fmt.Printf("  Cards: %d\n", totalCards)
	fmt.Printf("  Consumables: %d\n", totalConsumables)
}
