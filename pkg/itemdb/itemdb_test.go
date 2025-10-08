package itemdb

import (
	"strings"
	"testing"
)

const sampleItemDB = `// Item Database
// Format: ID,AegisName,Name,Type,Buy,Sell,Weight,ATK,DEF,Range,Slots,Job,Upper,Gender,Loc,wLV,eLV,Refineable,View,Script,OnEquipScript,OnUnequipScript

501,Red_Potion,Red Potion,0,50,25,70,0,0,0,0,0xFFFFFFFF,7,2,0,0,0,0,0,{ itemheal rand(45,65),0; },{},{}
502,Orange_Potion,Orange Potion,0,200,100,100,0,0,0,0,0xFFFFFFFF,7,2,0,0,0,0,0,{ itemheal rand(105,145),0; },{},{}
503,Yellow_Potion,Yellow Potion,0,550,275,130,0,0,0,0,0xFFFFFFFF,7,2,0,0,0,0,0,{ itemheal rand(175,235),0; },{},{}

// Weapons
1101,Sword,Sword,4,100,50,500,25,0,1,3,0x000654E2,7,2,2,1,2,1,2,{},{},{}
1201,Knife,Knife,4,50,25,400,17,0,1,3,0x028F5EEE,7,2,2,1,1,1,1,{},{},{}

// Armor
2301,Cotton_Shirt,Cotton Shirt,5,10,5,100,0,10,0,0,0xFFFFFFFF,7,2,16,0,0,1,0,{},{},{}
2302,Cotton_Shirt_,Cotton Shirt [1],5,10,5,100,0,10,0,1,0xFFFFFFFF,7,2,16,0,0,1,0,{},{},{}

// Cards
4001,Poring_Card,Poring Card,6,20,10,10,0,0,0,0,0,0,0,16,0,0,0,0,{ bonus bLuk,2; bonus bFlee2,1; },{},{}
`

const sampleTabSeparated = `// Tab-separated format
501	Red_Potion	Red Potion	0	50	25	70
502	Orange_Potion	Orange Potion	0	200	100	100
`

func TestParse(t *testing.T) {
	tests := []struct {
		name      string
		data      string
		wantCount int
		wantErr   bool
	}{
		{
			name:      "valid database",
			data:      sampleItemDB,
			wantCount: 8,
			wantErr:   false,
		},
		{
			name:      "tab separated",
			data:      sampleTabSeparated,
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:      "empty file",
			data:      "",
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:      "only comments",
			data:      "// Comment 1\n// Comment 2\n",
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:      "invalid line - too few fields",
			data:      "501,Red_Potion\n",
			wantCount: 0,
			wantErr:   true,
		},
		{
			name:      "invalid ID",
			data:      "abc,Red_Potion,Red Potion\n",
			wantCount: 0,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := Parse([]byte(tt.data))
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if db == nil {
					t.Fatal("Parse() returned nil database without error")
				}
				if db.Count() != tt.wantCount {
					t.Errorf("Parse() count = %d, want %d", db.Count(), tt.wantCount)
				}
			}
		})
	}
}

func TestDatabase_GetByID(t *testing.T) {
	db, err := Parse([]byte(sampleItemDB))
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	tests := []struct {
		name   string
		id     int
		wantOK bool
	}{
		{
			name:   "existing item",
			id:     501,
			wantOK: true,
		},
		{
			name:   "non-existing item",
			id:     9999,
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, ok := db.GetByID(tt.id)
			if ok != tt.wantOK {
				t.Errorf("GetByID() ok = %v, want %v", ok, tt.wantOK)
			}
			if tt.wantOK && item == nil {
				t.Error("GetByID() returned nil item when expecting valid item")
			}
		})
	}
}

func TestDatabase_GetByAegisName(t *testing.T) {
	db, err := Parse([]byte(sampleItemDB))
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	tests := []struct {
		name      string
		aegisName string
		wantOK    bool
	}{
		{
			name:      "existing item",
			aegisName: "Red_Potion",
			wantOK:    true,
		},
		{
			name:      "non-existing item",
			aegisName: "Nonexistent_Item",
			wantOK:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, ok := db.GetByAegisName(tt.aegisName)
			if ok != tt.wantOK {
				t.Errorf("GetByAegisName() ok = %v, want %v", ok, tt.wantOK)
			}
			if tt.wantOK && item == nil {
				t.Error("GetByAegisName() returned nil item when expecting valid item")
			}
		})
	}
}

func TestDatabase_FindByName(t *testing.T) {
	db, err := Parse([]byte(sampleItemDB))
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	tests := []struct {
		name      string
		search    string
		wantCount int
	}{
		{
			name:      "find 'Potion'",
			search:    "Potion",
			wantCount: 3,
		},
		{
			name:      "find 'Red'",
			search:    "Red",
			wantCount: 1,
		},
		{
			name:      "find 'Shirt'",
			search:    "Shirt",
			wantCount: 2,
		},
		{
			name:      "find non-existing",
			search:    "Nonexistent",
			wantCount: 0,
		},
		{
			name:      "case insensitive",
			search:    "potion",
			wantCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := db.FindByName(tt.search)
			if len(results) != tt.wantCount {
				t.Errorf("FindByName() count = %d, want %d", len(results), tt.wantCount)
			}
		})
	}
}

func TestDatabase_FindByType(t *testing.T) {
	db, err := Parse([]byte(sampleItemDB))
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	tests := []struct {
		name      string
		itemType  ItemType
		wantCount int
	}{
		{
			name:      "healing items",
			itemType:  ItemTypeHealing,
			wantCount: 3,
		},
		{
			name:      "weapons",
			itemType:  ItemTypeWeapon,
			wantCount: 2,
		},
		{
			name:      "armor",
			itemType:  ItemTypeArmor,
			wantCount: 2,
		},
		{
			name:      "cards",
			itemType:  ItemTypeCard,
			wantCount: 1,
		},
		{
			name:      "non-existing type",
			itemType:  ItemType(99),
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := db.FindByType(tt.itemType)
			if len(results) != tt.wantCount {
				t.Errorf("FindByType() count = %d, want %d", len(results), tt.wantCount)
			}
		})
	}
}

func TestItem_Fields(t *testing.T) {
	db, err := Parse([]byte(sampleItemDB))
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	// Test Red Potion
	item, ok := db.GetByID(501)
	if !ok {
		t.Fatal("Red Potion not found")
	}

	if item.ID != 501 {
		t.Errorf("ID = %d, want 501", item.ID)
	}

	if item.AegisName != "Red_Potion" {
		t.Errorf("AegisName = %s, want Red_Potion", item.AegisName)
	}

	if item.Name != "Red Potion" {
		t.Errorf("Name = %s, want Red Potion", item.Name)
	}

	if item.Type != ItemTypeHealing {
		t.Errorf("Type = %d, want %d", item.Type, ItemTypeHealing)
	}

	if item.Buy != 50 {
		t.Errorf("Buy = %d, want 50", item.Buy)
	}

	if item.Sell != 25 {
		t.Errorf("Sell = %d, want 25", item.Sell)
	}

	if item.Weight != 70 {
		t.Errorf("Weight = %d, want 70", item.Weight)
	}

	if !strings.Contains(item.Script, "itemheal") {
		t.Error("Script should contain 'itemheal'")
	}
}

func TestItem_Weapon(t *testing.T) {
	db, err := Parse([]byte(sampleItemDB))
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	// Test Sword
	item, ok := db.GetByID(1101)
	if !ok {
		t.Fatal("Sword not found")
	}

	if item.Type != ItemTypeWeapon {
		t.Errorf("Type = %d, want %d (weapon)", item.Type, ItemTypeWeapon)
	}

	if item.ATK != 25 {
		t.Errorf("ATK = %d, want 25", item.ATK)
	}

	if item.Range != 1 {
		t.Errorf("Range = %d, want 1", item.Range)
	}

	if item.Slots != 3 {
		t.Errorf("Slots = %d, want 3", item.Slots)
	}

	if !item.Refineable {
		t.Error("Refineable should be true")
	}
}

func TestItem_Armor(t *testing.T) {
	db, err := Parse([]byte(sampleItemDB))
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	// Test Cotton Shirt [1]
	item, ok := db.GetByID(2302)
	if !ok {
		t.Fatal("Cotton Shirt [1] not found")
	}

	if item.Type != ItemTypeArmor {
		t.Errorf("Type = %d, want %d (armor)", item.Type, ItemTypeArmor)
	}

	if item.DEF != 10 {
		t.Errorf("DEF = %d, want 10", item.DEF)
	}

	if item.Slots != 1 {
		t.Errorf("Slots = %d, want 1", item.Slots)
	}
}

func TestDatabase_GetAllItems(t *testing.T) {
	db, err := Parse([]byte(sampleItemDB))
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	items := db.GetAllItems()

	if len(items) != db.Count() {
		t.Errorf("GetAllItems() returned %d items, want %d", len(items), db.Count())
	}

	// Check that all items are present
	for _, item := range items {
		dbItem, ok := db.GetByID(item.ID)
		if !ok {
			t.Errorf("Item %d not found in database", item.ID)
		}
		if dbItem != item {
			t.Errorf("Item pointer mismatch for ID %d", item.ID)
		}
	}
}

func TestParseLine_MinimalFields(t *testing.T) {
	line := "501,Red_Potion,Red Potion"
	item, err := parseLine(line)

	if err != nil {
		t.Fatalf("parseLine() error = %v", err)
	}

	if item.ID != 501 {
		t.Errorf("ID = %d, want 501", item.ID)
	}

	if item.AegisName != "Red_Potion" {
		t.Errorf("AegisName = %s, want Red_Potion", item.AegisName)
	}

	if item.Name != "Red Potion" {
		t.Errorf("Name = %s, want Red Potion", item.Name)
	}
}

func TestParseLine_InvalidCases(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		wantErr bool
	}{
		{
			name:    "too few fields",
			line:    "501,Red_Potion",
			wantErr: true,
		},
		{
			name:    "invalid ID",
			line:    "abc,Red_Potion,Red Potion",
			wantErr: true,
		},
		{
			name:    "missing AegisName",
			line:    "501,,Red Potion",
			wantErr: true,
		},
		{
			name:    "missing Name",
			line:    "501,Red_Potion,",
			wantErr: true,
		},
		{
			name:    "valid with spaces",
			line:    "  501  ,  Red_Potion  ,  Red Potion  ",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseLine(tt.line)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseLine() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseLine_EquipLV(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		wantMin int
		wantMax int
	}{
		{
			name:    "single value",
			line:    "501,Red_Potion,Red Potion,0,50,25,70,0,0,0,0,0,0,0,0,0,10",
			wantMin: 10,
			wantMax: 0,
		},
		{
			name:    "range value",
			line:    "501,Red_Potion,Red Potion,0,50,25,70,0,0,0,0,0,0,0,0,0,10:50",
			wantMin: 10,
			wantMax: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := parseLine(tt.line)
			if err != nil {
				t.Fatalf("parseLine() error = %v", err)
			}

			if item.EquipLV[0] != tt.wantMin {
				t.Errorf("EquipLV[0] = %d, want %d", item.EquipLV[0], tt.wantMin)
			}

			if item.EquipLV[1] != tt.wantMax {
				t.Errorf("EquipLV[1] = %d, want %d", item.EquipLV[1], tt.wantMax)
			}
		})
	}
}
