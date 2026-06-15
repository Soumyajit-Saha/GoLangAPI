package tools

import (
	"time"
)

type mockDB struct {}

var mockLoginDetails = map[string]LoginDetails{
	"user1": {
		AuthToken: "token1",
		Username: "user1",
	},
	"user2": {
		AuthToken: "token2",
		Username: "user2",
	},
}

var mockCoinDetails = map[string]CoinDetails{
	"user1": {
		Coins: 100,
		Username: "user1",
	},
	"user2": {
		Coins: 200,
		Username: "user2",
	},
}	


func (d *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	time.Sleep(100 * time.Millisecond)
	var clientDetails = LoginDetails{}
	clientDetails, ok := mockLoginDetails[username]
	if !ok {
		return nil
	}
	return &clientDetails
}

func (d *mockDB) GetUserCoinDetails(username string) *CoinDetails {
	time.Sleep(100 * time.Millisecond)
	var coinDetails = CoinDetails{}
	coinDetails, ok := mockCoinDetails[username]
	if !ok {
		return nil
	}
	return &coinDetails
}


func (d *mockDB) SetupDatabase() error {
	return nil
}