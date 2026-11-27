package sim

import "testing"

func TestReplacingGunCreditsItsResaleValue(test *testing.T) {
	const starter, radix, beam, miniMissile = 0, 1, 4, 5
	for _, trade := range []struct{ old, new int }{{starter, radix}, {beam, miniMissile}} {
		ship := NewShip(2)
		slot := Weapons[trade.old].Slot
		ship.Guns[slot] = trade.old + 1
		ship.Power[trade.old] = 2
		price := Weapons[trade.new].Price
		ship.Credits = price - 1
		before := ship
		if ship.BuyWeapon(trade.new) || ship != before {
			test.Fatal("the shop should require full purchase price before the trade-in")
		}
		ship.Credits = price
		expected := Weapons[trade.old].Price * 3 / 2
		if !ship.BuyWeapon(trade.new) || ship.Credits != expected || ship.Guns[slot] != trade.new+1 || ship.Power[trade.old] != 0 || ship.Power[trade.new] != 0 {
			test.Fatalf("replacing %s did not credit its upgraded resale value: %+v", Weapons[trade.old].Name, ship)
		}
		ship.Credits = price
		if !ship.BuyWeapon(trade.new) || ship.Credits != 0 || ship.Power[trade.new] != 1 {
			test.Fatal("an upgrade should not sell the equipped gun")
		}
	}
}
