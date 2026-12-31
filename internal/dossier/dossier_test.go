package dossier

import "testing"

func TestEntriesAreCompleteAndUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range Entries {
		if e.ID == "" || e.Name == "" || e.Text == "" || len(e.Facts) == 0 {
			t.Errorf("incomplete entry %+v", e)
		}
		if seen[e.ID] || seen[e.Name] {
			t.Errorf("duplicate entry %q", e.Name)
		}
		seen[e.ID], seen[e.Name] = true, true
	}
}

func TestEveryCategoryHasEntriesInOrder(t *testing.T) {
	last, count := Category(0), map[Category]int{}
	for _, e := range Entries {
		if e.Category < last {
			t.Fatalf("%s is out of category order", e.Name)
		}
		last = e.Category
		count[e.Category]++
	}
	for c := range Category(len(CategoryNames)) {
		if count[c] == 0 {
			t.Errorf("category %s is empty", CategoryNames[c])
		}
	}
}
