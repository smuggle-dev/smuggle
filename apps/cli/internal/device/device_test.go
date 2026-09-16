package device

import "testing"

func isolateConfigDir(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
}

func TestGetIsStableAcrossCalls(t *testing.T) {
	isolateConfigDir(t)

	first, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == "" {
		t.Fatal("expected a non-empty ID")
	}
	if first.Name == "" {
		t.Fatal("expected a non-empty default name")
	}

	second, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID {
		t.Fatalf("device ID changed across calls: %q vs %q", first.ID, second.ID)
	}
	if second.Name != first.Name {
		t.Fatalf("device name changed across calls: %q vs %q", first.Name, second.Name)
	}
}

func TestSetNamePersists(t *testing.T) {
	isolateConfigDir(t)

	orig, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if err := SetName("Jamie's MacBook Pro"); err != nil {
		t.Fatal(err)
	}
	got, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Jamie's MacBook Pro" {
		t.Fatalf("name = %q, want %q", got.Name, "Jamie's MacBook Pro")
	}
	if got.ID != orig.ID {
		t.Fatalf("SetName changed the device ID: %q vs %q", got.ID, orig.ID)
	}
}
