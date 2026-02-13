package main

import (
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// LandContract defines the smart contract
type LandContract struct {
	contractapi.Contract
}

// ---- Role-Based Access Control ----
func hasRole(
	ctx contractapi.TransactionContextInterface,
	role string,
) (bool, error) {

	attr, found, err := ctx.GetClientIdentity().GetAttributeValue("role")
	if err != nil {
		return false, err
	}
	return found && attr == role, nil
}
