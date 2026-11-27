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
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var save checkpoint
	if err := json.Unmarshal(contents, &save); err != nil {
		return nil, err
	}
	ship := save.Ship
	if save.Version != 1 || ship.Stage < 1 || ship.Stage > sim.StageCount || ship.Difficulty < 1 || ship.Difficulty > 5 || ship.Rank < 1 || ship.Rank > 3 || ship.Credits < 0 || ship.Life < 1 || ship.Life > ship.MaxLife() || ship.Shield < 0 || ship.Shield > ship.MaxShield() || ship.Guns[0] == 0 {
		return nil, fmt.Errorf("invalid Rafkill checkpoint")
	}
	if ship.PowerBonus < 0 || ship.PowerBonusGoal < 0 || ship.PowerBonus > ship.PowerBonusGoal {
		return nil, fmt.Errorf("invalid power bonus in checkpoint")
	}
	for slot, id := range ship.Guns {
		if id < 0 || id > sim.WeaponCount || id != 0 && (slot >= ship.Slots() || sim.Weapons[id-1].Slot != slot) {
			return nil, fmt.Errorf("invalid gun slot in checkpoint")
		}
	}
	seen := map[int]bool{}
	for _, id := range ship.Accessories {
		if id < 0 || id > sim.WeaponCount || id != 0 && (sim.Weapons[id-1].Slot != 5 || seen[id]) {
			return nil, fmt.Errorf("invalid accessory slot in checkpoint")
		}
		seen[id] = true
	}
	for index, power := range ship.Power {
		if power != sim.Weapons[index].ClampPower(power) || power != 0 && !ship.Equipped(index) {
			return nil, fmt.Errorf("invalid weapon strength in checkpoint")
		}
	}
	return &ship, nil
}

func Write(path string, ship sim.Ship) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".checkpoint-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(checkpoint{1, ship})
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
