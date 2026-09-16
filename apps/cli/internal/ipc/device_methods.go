package ipc

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/device"
)

// RegisterDeviceMethods wires the device.* methods (this machine's identity)
// onto s. Distinct from device.link.* (internal/ipc/devicelink_methods.go),
// which pairs a new device to an account rather than naming this one.
func RegisterDeviceMethods(s *Server) {
	s.Handle("device.status", handleDeviceStatus)
	s.Handle("device.rename", handleDeviceRename)
}

type deviceStatusResult struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func handleDeviceStatus(_ context.Context, _ json.RawMessage) (any, error) {
	id, err := device.Get()
	if err != nil {
		return nil, err
	}
	return deviceStatusResult{ID: id.ID, Name: id.Name}, nil
}

type deviceRenameParams struct {
	Name string `json:"name"`
}

func handleDeviceRename(_ context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[deviceRenameParams](params)
	if err != nil {
		return nil, err
	}
	if p.Name == "" {
		return nil, fmt.Errorf("name must not be empty")
	}
	if err := device.SetName(p.Name); err != nil {
		return nil, err
	}
	return handleDeviceStatus(context.Background(), nil)
}
