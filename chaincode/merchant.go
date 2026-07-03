package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing a merchant registry
type SmartContract struct {
	contractapi.Contract
}

// Merchant represents a registered merchant in the network
type Merchant struct {
	MerchantID string `json:"MerchantID"`
	Name       string `json:"Name"`
	Category   string `json:"Category"`
	Status     string `json:"Status"`
}

// RegisterMerchant creates a new merchant with status "ACTIVE".
func (s *SmartContract) RegisterMerchant(ctx contractapi.TransactionContextInterface, merchantID string, name string, category string) error {
	existing, err := ctx.GetStub().GetState(merchantID)
	if err != nil {
		return fmt.Errorf("failed to read from world state: %v", err)
	}
	if existing != nil {
		return fmt.Errorf("merchant %s already exists", merchantID)
	}

	merchant := Merchant{
		MerchantID: merchantID,
		Name:       name,
		Category:   category,
		Status:     "ACTIVE",
	}

	bytes, err := json.Marshal(merchant)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(merchantID, bytes)
}

// GetMerchant returns the merchant identified by merchantID.
func (s *SmartContract) GetMerchant(ctx contractapi.TransactionContextInterface, merchantID string) (*Merchant, error) {
	data, err := ctx.GetStub().GetState(merchantID)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if data == nil {
		return nil, fmt.Errorf("merchant %s does not exist", merchantID)
	}

	var merchant Merchant
	if err := json.Unmarshal(data, &merchant); err != nil {
		return nil, err
	}
	return &merchant, nil
}

// UpdateMerchantStatus sets the merchant's status to newStatus.
func (s *SmartContract) UpdateMerchantStatus(ctx contractapi.TransactionContextInterface, merchantID string, newStatus string) error {
	merchant, err := s.GetMerchant(ctx, merchantID)
	if err != nil {
		return err
	}

	merchant.Status = newStatus

	bytes, err := json.Marshal(merchant)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(merchantID, bytes)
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
