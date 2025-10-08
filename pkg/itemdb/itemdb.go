// Package itemdb provides functionality for reading and writing Ragnarok Online
// item database files (item_db.txt, item_db2.txt, etc.).
//
// The item database format is a tab-separated or comma-separated file with fields:
// ID, AegisName, Name, Type, Buy, Sell, Weight, ATK, DEF, Range, Slots, Job, Upper, Gender, Loc, wLV, eLV, Refineable, View, Script, OnEquipScript, OnUnequipScript
//
// Example usage:
//
//	data, err := os.ReadFile("item_db.txt")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	db, err := itemdb.Parse(data)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// Find item by ID
//	item, exists := db.GetByID(501)
//	if exists {
//		fmt.Printf("Item: %s (%s)\n", item.Name, item.AegisName)
//	}
//
//	// Find items by name
//	items := db.FindByName("Red Potion")
package itemdb

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// ItemType represents the type of item
type ItemType int

const (
	// ItemTypeHealing represents healing items (consumables)
	ItemTypeHealing ItemType = 0
	// ItemTypeUnknown represents unknown type items
	ItemTypeUnknown ItemType = 1
	// ItemTypeUsable represents usable items
	ItemTypeUsable ItemType = 2
	// ItemTypeEtc represents misc items
	ItemTypeEtc ItemType = 3
	// ItemTypeWeapon represents weapons
	ItemTypeWeapon ItemType = 4
	// ItemTypeArmor represents armor/equipment
	ItemTypeArmor ItemType = 5
	// ItemTypeCard represents cards
	ItemTypeCard ItemType = 6
	// ItemTypePetEgg represents pet eggs
	ItemTypePetEgg ItemType = 7
	// ItemTypePetArmor represents pet equipment
	ItemTypePetArmor ItemType = 8
	// ItemTypeAmmo represents ammunition
	ItemTypeAmmo ItemType = 10
	// ItemTypeDelayConsume represents delayed consume items
	ItemTypeDelayConsume ItemType = 11
	// ItemTypeCash represents cash shop items
	ItemTypeCash ItemType = 18
)

// Item represents a single item entry in the database
type Item struct {
	// ID is the unique item identifier
	ID int

	// AegisName is the internal script name (e.g., "Red_Potion")
	AegisName string

	// Name is the display name (e.g., "Red Potion")
	Name string

	// Type is the item type (0=healing, 4=weapon, 5=armor, etc.)
	Type ItemType

	// Buy is the NPC buy price (0 = not for sale)
	Buy int

	// Sell is the NPC sell price
	Sell int

	// Weight is the item weight (in units of 0.1)
	Weight int

	// ATK is the attack power (for weapons)
	ATK int

	// DEF is the defense power (for armor)
	DEF int

	// Range is the attack range (for weapons)
	Range int

	// Slots is the number of card slots
	Slots int

	// Job is the job restriction bitmask
	Job uint64

	// Upper is the job upper restriction
	Upper int

	// Gender is the gender restriction (0=female, 1=male, 2=both)
	Gender int

	// Loc is the equipment location bitmask
	Loc int

	// WeaponLV is the weapon level
	WeaponLV int

	// EquipLV is the required equip level (array for min/max)
	EquipLV [2]int

	// Refineable indicates if the item can be refined
	Refineable bool

	// View is the view sprite ID
	View int

	// Script is the item use script
	Script string

	// OnEquipScript is the script when equipped
	OnEquipScript string

	// OnUnequipScript is the script when unequipped
	OnUnequipScript string
}

// Database represents a collection of items
type Database struct {
	// Items contains all items indexed by ID
	Items map[int]*Item

	// NameIndex contains items indexed by AegisName for faster lookup
	NameIndex map[string]*Item
}

// Parse parses an item database file from raw bytes.
//
// The format supports both tab-separated and comma-separated values.
// Lines starting with // are treated as comments.
//
// Returns an error if the file format is invalid.
//
// Example:
//
//	data, _ := os.ReadFile("item_db.txt")
//	db, err := itemdb.Parse(data)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Loaded %d items\n", db.Count())
func Parse(data []byte) (*Database, error) {
	db := &Database{
		Items:     make(map[int]*Item),
		NameIndex: make(map[string]*Item),
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#") {
			continue
		}

		item, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNum, err)
		}

		db.Items[item.ID] = item
		db.NameIndex[item.AegisName] = item
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	return db, nil
}

// parseLine parses a single line of item data
func parseLine(line string) (*Item, error) {
	// Detect separator (comma or tab)
	separator := ","
	if strings.Contains(line, "\t") {
		separator = "\t"
	}

	// Split by separator
	fields := strings.Split(line, separator)

	// Minimum required fields
	if len(fields) < 3 {
		return nil, fmt.Errorf("insufficient fields (need at least 3, got %d)", len(fields))
	}

	item := &Item{}

	// Parse ID (required)
	id, err := strconv.Atoi(strings.TrimSpace(fields[0]))
	if err != nil {
		return nil, fmt.Errorf("invalid ID: %w", err)
	}
	item.ID = id

	// Parse AegisName (required)
	item.AegisName = strings.TrimSpace(fields[1])
	if item.AegisName == "" {
		return nil, fmt.Errorf("missing AegisName")
	}

	// Parse Name (required)
	item.Name = strings.TrimSpace(fields[2])
	if item.Name == "" {
		return nil, fmt.Errorf("missing Name")
	}

	// Parse optional fields
	if len(fields) > 3 {
		itemType, _ := strconv.Atoi(strings.TrimSpace(fields[3]))
		item.Type = ItemType(itemType)
	}

	if len(fields) > 4 {
		item.Buy, _ = strconv.Atoi(strings.TrimSpace(fields[4]))
	}

	if len(fields) > 5 {
		item.Sell, _ = strconv.Atoi(strings.TrimSpace(fields[5]))
	}

	if len(fields) > 6 {
		item.Weight, _ = strconv.Atoi(strings.TrimSpace(fields[6]))
	}

	if len(fields) > 7 {
		item.ATK, _ = strconv.Atoi(strings.TrimSpace(fields[7]))
	}

	if len(fields) > 8 {
		item.DEF, _ = strconv.Atoi(strings.TrimSpace(fields[8]))
	}

	if len(fields) > 9 {
		item.Range, _ = strconv.Atoi(strings.TrimSpace(fields[9]))
	}

	if len(fields) > 10 {
		item.Slots, _ = strconv.Atoi(strings.TrimSpace(fields[10]))
	}

	if len(fields) > 11 {
		job, _ := strconv.ParseUint(strings.TrimSpace(fields[11]), 0, 64)
		item.Job = job
	}

	if len(fields) > 12 {
		item.Upper, _ = strconv.Atoi(strings.TrimSpace(fields[12]))
	}

	if len(fields) > 13 {
		item.Gender, _ = strconv.Atoi(strings.TrimSpace(fields[13]))
	}

	if len(fields) > 14 {
		item.Loc, _ = strconv.Atoi(strings.TrimSpace(fields[14]))
	}

	if len(fields) > 15 {
		item.WeaponLV, _ = strconv.Atoi(strings.TrimSpace(fields[15]))
	}

	if len(fields) > 16 {
		// EquipLV can be in format "N" or "N:M" (min or min:max)
		equipLvStr := strings.TrimSpace(fields[16])
		if strings.Contains(equipLvStr, ":") {
			parts := strings.Split(equipLvStr, ":")
			if len(parts) >= 2 {
				item.EquipLV[0], _ = strconv.Atoi(strings.TrimSpace(parts[0]))
				item.EquipLV[1], _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		} else {
			item.EquipLV[0], _ = strconv.Atoi(equipLvStr)
		}
	}

	if len(fields) > 17 {
		ref, _ := strconv.Atoi(strings.TrimSpace(fields[17]))
		item.Refineable = ref != 0
	}

	if len(fields) > 18 {
		item.View, _ = strconv.Atoi(strings.TrimSpace(fields[18]))
	}

	if len(fields) > 19 {
		item.Script = strings.TrimSpace(fields[19])
	}

	if len(fields) > 20 {
		item.OnEquipScript = strings.TrimSpace(fields[20])
	}

	if len(fields) > 21 {
		item.OnUnequipScript = strings.TrimSpace(fields[21])
	}

	return item, nil
}

// Count returns the total number of items in the database.
//
// Example:
//
//	db, _ := itemdb.Parse(data)
//	fmt.Printf("Loaded %d items\n", db.Count())
func (db *Database) Count() int {
	return len(db.Items)
}

// GetByID retrieves an item by its ID.
//
// Returns the item and a boolean indicating if it was found.
//
// Example:
//
//	item, ok := db.GetByID(501)
//	if ok {
//		fmt.Println("Found:", item.Name)
//	}
func (db *Database) GetByID(id int) (*Item, bool) {
	item, exists := db.Items[id]
	return item, exists
}

// GetByAegisName retrieves an item by its AegisName.
//
// Returns the item and a boolean indicating if it was found.
//
// Example:
//
//	item, ok := db.GetByAegisName("Red_Potion")
//	if ok {
//		fmt.Println("Found:", item.Name)
//	}
func (db *Database) GetByAegisName(name string) (*Item, bool) {
	item, exists := db.NameIndex[name]
	return item, exists
}

// FindByName finds all items whose Name contains the search string (case-insensitive).
//
// Example:
//
//	results := db.FindByName("Potion")
//	fmt.Printf("Found %d matching items\n", len(results))
func (db *Database) FindByName(search string) []*Item {
	search = strings.ToLower(search)
	results := make([]*Item, 0)

	for _, item := range db.Items {
		if strings.Contains(strings.ToLower(item.Name), search) {
			results = append(results, item)
		}
	}

	return results
}

// FindByType finds all items of a specific type.
//
// Example:
//
//	weapons := db.FindByType(itemdb.ItemTypeWeapon)
//	fmt.Printf("Found %d weapons\n", len(weapons))
func (db *Database) FindByType(itemType ItemType) []*Item {
	results := make([]*Item, 0)

	for _, item := range db.Items {
		if item.Type == itemType {
			results = append(results, item)
		}
	}

	return results
}

// GetAllItems returns all items as a slice.
//
// The returned slice is a snapshot of the current database contents.
//
// Example:
//
//	for _, item := range db.GetAllItems() {
//		fmt.Println(item.Name)
//	}
func (db *Database) GetAllItems() []*Item {
	items := make([]*Item, 0, len(db.Items))
	for _, item := range db.Items {
		items = append(items, item)
	}
	return items
}
