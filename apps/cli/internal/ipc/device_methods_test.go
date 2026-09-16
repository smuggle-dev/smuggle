package ipc

import (
	"context"
	"testing"
)

func TestDeviceStatusAndRename(t *testing.T) {
	isolateConfigDir(t)
	s := NewServer()
	RegisterDeviceMethods(s)

	first := call[deviceStatusResult](t, s, "device.status", nil)
	if first.ID == "" || first.Name == "" {
		t.Fatalf("expected non-empty id/name, got %+v", first)
	}

	renamed := call[deviceStatusResult](t, s, "device.rename", deviceRenameParams{Name: "Test Machine"})
	if renamed.Name != "Test Machine" {
		t.Fatalf("name = %q, want %q", renamed.Name, "Test Machine")
	}
	if renamed.ID != first.ID {
		t.Fatalf("rename changed the device ID: %q vs %q", renamed.ID, first.ID)
	}

	again := call[deviceStatusResult](t, s, "device.status", nil)
	if again.Name != "Test Machine" {
		t.Fatalf("rename did not persist: got %q", again.Name)
	}
}

func TestDeviceRenameRejectsEmptyName(t *testing.T) {
	isolateConfigDir(t)
	s := NewServer()
	RegisterDeviceMethods(s)

	if _, err := s.handlers["device.rename"](context.Background(), []byte(`{"name":""}`)); err == nil {
		t.Fatal("expected an error for an empty name")
	}
}
