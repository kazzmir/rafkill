// Package checkpoint persists validated campaign state between missions.
package checkpoint

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

type checkpoint struct {
	Version int
	Ship    sim.Ship
}

func Read(path string) (*sim.Ship, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var save checkpoint
	if err := json.Unmarshal(b, &save); err != nil {
		return nil, err
	}
	s := save.Ship
	if save.Version != 1 || s.Stage < 1 || s.Stage > sim.StageCount || s.Difficulty < 1 || s.Difficulty > 5 || s.Rank < 1 || s.Rank > 3 || s.Credits < 0 || s.Life < 1 || s.Life > s.MaxLife() || s.Shield < 0 || s.Shield > s.MaxShield() || s.Guns[0] == 0 {
		return nil, fmt.Errorf("invalid Rafkill checkpoint")
	}
	for i, id := range s.Guns {
		if id < 0 || id > sim.WeaponCount || id != 0 && (i >= s.Slots() || sim.Weapons[id-1].Slot != i) {
			return nil, fmt.Errorf("invalid gun slot in checkpoint")
		}
	}
	seen := map[int]bool{}
	for _, id := range s.Accessories {
		if id < 0 || id > sim.WeaponCount || id != 0 && (sim.Weapons[id-1].Slot != 5 || seen[id]) {
			return nil, fmt.Errorf("invalid accessory slot in checkpoint")
		}
		seen[id] = true
	}
	for i, power := range s.Power {
		if power < 0 || power > 4 || power != 0 && !s.Equipped(i) {
			return nil, fmt.Errorf("invalid weapon strength in checkpoint")
		}
	}
	return &s, nil
}

func Write(path string, s sim.Ship) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".checkpoint-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(checkpoint{1, s})
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
