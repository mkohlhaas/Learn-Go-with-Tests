package main

import (
	"testing"
)

func TestWallet(t *testing.T) {
	assertBalance := func(t testing.TB, wallet Wallet, want Bitcoin) {
		t.Helper()

		got := wallet.Balance()

		if got != want {
			t.Errorf("got %s want %s", got, want)
		}
	}

	t.Run("deposit", func(t *testing.T) {
		// all the same:
		// wallet := Wallet{
		//  balance: 0,
		// }
		// wallet := Wallet{
		//  balance: Bitcoin(0),
		// }
		wallet := Wallet{}

		wallet.Deposit(Bitcoin(10))

		assertBalance(t, wallet, Bitcoin(10))
	})

	t.Run("withdraw", func(t *testing.T) {
		// wallet := Wallet{balance: Bitcoin(20)}
		wallet := Wallet{balance: 20}

		wallet.Withdraw(10)

		assertBalance(t, wallet, Bitcoin(10))
	})
}
