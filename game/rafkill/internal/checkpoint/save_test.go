package checkpoint

import (
	"path/filepath"
	"testing"

	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func TestCheckpointRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "checkpoint.json")
	want := sim.NewShip(4)
	want.Stage = 3
	want.Credits = 250000
	if !want.BuyHull() || !want.BuyWeapon(19) {
		t.Fatal("could not prepare loadout")
	}
	if err := Write(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if *got != want {
		t.Fatalf("got %+v, want %+v", *got, want)
	}
	want.Guns[1] = want.Guns[0]
	if err := Write(path, want); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(path); err == nil {
		t.Fatal("accepted weapon in wrong slot")
	}
}
