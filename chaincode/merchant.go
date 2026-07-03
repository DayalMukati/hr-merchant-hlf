package main

import (
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing a merchant registry
type SmartContract struct {
	contractapi.Contract
}

// Merchant represents a registered merchant in the network
type Merchant struct {
	MerchantID string `json:"MerchantID"` // unique merchant id, e.g. "m1"
	Name       string `json:"Name"`       // merchant name
	Category   string `json:"Category"`   // merchant category, e.g. "Grocery"
	Status     string `json:"Status"`     // ACTIVE | INACTIVE
}

// RegisterMerchant creates a new merchant with status "ACTIVE".
// It must fail if a merchant with the same merchantID already exists.
func (s *SmartContract) RegisterMerchant(ctx contractapi.TransactionContextInterface, merchantID string, name string, category string) error {

	return nil
}

// GetMerchant returns the merchant identified by merchantID.
// It must fail if the merchant does not exist.
func (s *SmartContract) GetMerchant(ctx contractapi.TransactionContextInterface, merchantID string) (*Merchant, error) {

	return nil, nil
}

// UpdateMerchantStatus sets the merchant's status to newStatus.
// It must fail if the merchant does not exist.
func (s *SmartContract) UpdateMerchantStatus(ctx contractapi.TransactionContextInterface, merchantID string, newStatus string) error {

	return nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		panic("Error creating merchant chaincode: " + err.Error())
	}

	if err := chaincode.Start(); err != nil {
		panic("Error starting merchant chaincode: " + err.Error())
	}
}
