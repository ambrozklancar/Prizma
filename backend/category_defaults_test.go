package main

import "testing"

func TestStarterProfileIsUsableInBothLanguages(t *testing.T) {
	for language, want := range map[string][3]string{"sl": {"Gotovina", "Prihodek", "Živila"}, "en": {"Cash", "Income", "Groceries"}} {
		accounts, categories := starterAccounts(language), starterCategories(language)
		if len(accounts) != 3 || accounts[0].Name != want[0] || categories[0].Name != want[1] || categories[1].Name != want[2] {
			t.Fatalf("%s: unexpected names %+v %+v", language, accounts, categories)
		}
		kinds, names := map[string]int{}, map[string]bool{}
		for index, item := range categories {
			kinds[item.Type]++
			if names[item.Name] || !item.Active || item.Order != index+1 || item.System != (item.Type == "investment" || item.Type == "transfer") {
				t.Fatalf("%s: unexpected category %+v", language, item)
			}
			names[item.Name] = true
		}
		if kinds["income"] == 0 || kinds["expense"] == 0 || kinds["investment"] != 1 || kinds["transfer"] != 1 {
			t.Fatalf("%s: a transaction type has no category: %v", language, kinds)
		}
	}
}

func TestCategoryForTypeKeepsExistingUserLabel(t *testing.T) {
	categories := []Category{{Name: "Naložbe", Type: "investment", Active: true}, {Name: "Naložba", Type: "investment", Active: true}}
	if got := categoryNameForType(categories, "investment", "Naložbe"); got != "Naložbe" {
		t.Fatalf("existing category changed to %q", got)
	}
	if got := categoryNameForType(starterCategories("sl"), "investment", "Naložbe"); got != "Naložba" {
		t.Fatalf("new user category was %q", got)
	}
}
