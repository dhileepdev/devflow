package engine

import "testing"

func TestSelectRegistry(t *testing.T) {
	source, err := DefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}

	selected, err := SelectRegistry(
		source,
		[]string{"SG004", "SG001", "SG004"},
	)

	if err != nil {
		t.Fatal(err)
	}

	rules := selected.List()

	if len(rules) != 2 {
		t.Fatalf("got %d rules", len(rules))
	}

	if rules[0].Metadata().ID != "SG001" {
		t.Fatal("incorrect first rule")
	}

	if rules[1].Metadata().ID != "SG004" {
		t.Fatal("incorrect second rule")
	}
}

func TestSelectUnknownRule(t *testing.T) {
	source, err := DefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}

	_, err = SelectRegistry(
		source,
		[]string{"SG999"},
	)

	if err == nil {
		t.Fatal("expected unknown rule error")
	}
}

func TestSelectAllRules(t *testing.T) {
	source, err := DefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}

	selected, err := SelectRegistry(source, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(selected.List()) != len(source.List()) {
		t.Fatal("expected all registered rules")
	}
}
