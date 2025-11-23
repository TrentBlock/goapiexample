package tools

import "time"

type mockDB struct{}

var mockLoginDetails = map[string]LoginDetails{
	"alice": {
		AuthToken: "token_alice_123",
		Username:  "alice",
	},
	"bob": {
		AuthToken: "token_bob_456",
		Username:  "bob",
	},
}
var mockCoinDetails = map[string]CoinDetails{
	"alice": {
		Coins:    1000,
		Username: "alice",
	},
	"bob": {
		Coins:    500,
		Username: "bob",
	},
}

func (d *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	time.Sleep(time.Second * 1) // simulate database delay

	var clientData = LoginDetails{}
	clientData, ok := mockLoginDetails[username]
	if !ok {
		return nil
	}
	return &clientData

}
func (d *mockDB) GetUserCoins(username string) *CoinDetails {
	time.Sleep(time.Second * 1) // simulate database delay

	var clientData = CoinDetails{}
	clientData, ok := mockCoinDetails[username]
	if !ok {
		return nil
	}
	return &clientData

}
func (d *mockDB) SetupDatabase() error {
	// No setup needed for mock database
	return nil
}
