package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

/* =====================================================
   1. BASIC LAND REGISTRATION (Land Officer)
===================================================== */
func (c *LandContract) RegisterLand(
	ctx contractapi.TransactionContextInterface,
	parcelID string,
	ownerID string,
	titleHash string,
) error {

	ok, err := hasRole(ctx, "LAND_OFFICER")
	if err != nil || !ok {
		return fmt.Errorf("only land officers can register land")
	}

	exists, err := ctx.GetStub().GetState(parcelID)
	if err != nil {
		return err
	}
	if exists != nil {
		return fmt.Errorf("parcel already registered")
	}

	clientID, err := ctx.GetClientIdentity().GetID()
        if err != nil {
	      return fmt.Errorf("failed to get client identity")
        }

        parcel := LandParcel{
	      ParcelID:     parcelID,
	      OwnerID:      ownerID,
	      TitleHash:    titleHash,
	      Status:       "ACTIVE",
	      RegisteredBy: clientID,
	      CreatedAt:    time.Now().Format(time.RFC3339),
        }


	data, _ := json.Marshal(parcel)
	return ctx.GetStub().PutState(parcelID, data)
}

/* =====================================================
   2. TITLE TRANSFER (Citizen → Officer Approval)
===================================================== */
func (c *LandContract) InitiateTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID string,
	parcelID string,
	toOwner string,
) error {

	parcelBytes, err := ctx.GetStub().GetState(parcelID)
	if err != nil || parcelBytes == nil {
		return fmt.Errorf("parcel not found")
	}

	var parcel LandParcel
	json.Unmarshal(parcelBytes, &parcel)

	request := TransferRequest{
		TransferID: transferID,
		ParcelID:   parcelID,
		FromOwner:  parcel.OwnerID,
		ToOwner:    toOwner,
		Status:     "PENDING",
		Timestamp:  time.Now().Format(time.RFC3339),
	}

	data, _ := json.Marshal(request)
	return ctx.GetStub().PutState(transferID, data)
}

func (c *LandContract) ApproveTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID string,
) error {

	ok, err := hasRole(ctx, "LAND_OFFICER")
	if err != nil || !ok {
		return fmt.Errorf("only land officers can approve transfers")
	}

	reqBytes, err := ctx.GetStub().GetState(transferID)
	if err != nil || reqBytes == nil {
		return fmt.Errorf("transfer not found")
	}

	var request TransferRequest
	json.Unmarshal(reqBytes, &request)

	parcelBytes, _ := ctx.GetStub().GetState(request.ParcelID)
	var parcel LandParcel
	json.Unmarshal(parcelBytes, &parcel)

	parcel.OwnerID = request.ToOwner
	parcelBytes, _ = json.Marshal(parcel)
	ctx.GetStub().PutState(parcel.ParcelID, parcelBytes)

	request.Status = "APPROVED"
	reqBytes, _ = json.Marshal(request)
	return ctx.GetStub().PutState(transferID, reqBytes)
}

/* =====================================================
   3. LAND SEARCH
===================================================== */
func (c *LandContract) QueryLand(
	ctx contractapi.TransactionContextInterface,
	parcelID string,
) (*LandParcel, error) {

	bytes, err := ctx.GetStub().GetState(parcelID)
	if err != nil || bytes == nil {
		return nil, fmt.Errorf("parcel not found")
	}

	var parcel LandParcel
	json.Unmarshal(bytes, &parcel)
	return &parcel, nil
}

/* =====================================================
   4. OWNERSHIP VERIFICATION (Auditor)
===================================================== */
func (c *LandContract) VerifyOwnershipHistory(
	ctx contractapi.TransactionContextInterface,
	parcelID string,
) ([]string, error) {

	resultsIterator, err := ctx.GetStub().GetHistoryForKey(parcelID)
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var history []string
	for resultsIterator.HasNext() {
		mod, _ := resultsIterator.Next()
		history = append(history, string(mod.Value))
	}
	return history, nil
}
