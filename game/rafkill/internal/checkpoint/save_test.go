package checkpoint

import (
	"path/filepath"
	"testing"

	"github.com/kazzmir/rafkill/game/rafkill/internal/sim"
)

func TestCheckpointRoundTrip(test *testing.T) {
	path := filepath.Join(test.TempDir(), "config", "checkpoint.json")
	want := sim.NewShip(4)
	want.Stage = 3
	want.Credits = 250000
	if !want.BuyHull() || !want.BuyWeapon(19) {
		test.Fatal("could not prepare loadout")
	}
	if err := Write(path, want); err != nil {
		test.Fatal(err)
	}
	got, err := Read(path)
	if err != nil {
		test.Fatal(err)
	}
	if *got != want {
		test.Fatalf("got %+v, want %+v", *got, want)
	}
	want.Guns[1] = want.Guns[0]
	if err := Write(path, want); err != nil {
		test.Fatal(err)
	}
	if _, err := Read(path); err == nil {
		test.Fatal("accepted weapon in wrong slot")
	}
}
