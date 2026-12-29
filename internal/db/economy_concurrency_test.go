package db

import (
	"sync"
	"testing"
)

func TestScopedEconomySurvivesParallelMessages(t *testing.T) {
	d, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	const scope, jid, n = "g@g.us", "5511999990000@s.whatsapp.net", 60
	var wg sync.WaitGroup
	for range n {
		wg.Add(2)
		go func() { defer wg.Done(); d.AddScopedCoins(scope, jid, 10) }()
		go func() { defer wg.Done(); d.AddScopedXP(scope, jid, 1, 1000000, 2) }()
	}
	wg.Wait()

	u := d.GetScopedUser(scope, jid)
	if u.Coins != n*10 || u.XP != n {
		t.Fatalf("coins=%d xp=%d, want %d and %d", u.Coins, u.XP, n*10, n)
	}

	// Parallel spending must never go past the balance, even while XP is being written.
	spent := make(chan bool, n*2)
	for range n * 2 {
		wg.Add(2)
		go func() { defer wg.Done(); _, ok := d.SpendScopedCoins(scope, jid, 10); spent <- ok }()
		go func() { defer wg.Done(); d.AddScopedXP(scope, jid, 1, 1000000, 2) }()
	}
	wg.Wait()
	close(spent)
	paid := 0
	for ok := range spent {
		if ok {
			paid++
		}
	}
	if got := d.GetScopedUser(scope, jid).Coins; paid != n || got != 0 {
		t.Fatalf("paid=%d coins=%d, want %d and 0", paid, got, n)
	}
}
