package api

import (
	"fmt"
)

type GenesisFileKey string

const (
	MainnetGenesisKey GenesisFileKey = "mainnet"
	TestnetGenesisKey GenesisFileKey = "testnet"
	FnetGenesisKey    GenesisFileKey = "fnet"
)

type GenesisFileResponse struct {
	ResponseCode   int
	ResponseStatus string
	JSON200        string
}

func (r GenesisFileResponse) StatusCode() int {
	return r.ResponseCode
}
func (r GenesisFileResponse) Status() string {
	return r.ResponseStatus
}
func GetGenesis(http HttpPkgInterface, key GenesisFileKey) {
	url := fmt.Sprintf("https://raw.githubusercontent.com/algorand/go-algorand/master/installer/genesis/%s/genesis.json", key)
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	fmt.Println(resp.StatusCode)

}
