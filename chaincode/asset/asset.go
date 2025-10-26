package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-chaincode-go/shim"
	"github.com/hyperledger/fabric-protos-go/peer"
)

// AssetContract provides functions for managing assets
type AssetContract struct {
}

// Asset describes basic details of an asset
type Asset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Owner       string `json:"owner"`
	Value       string `json:"value"`
	Status      string `json:"status"`
}

// Init is called during chaincode instantiation
func (s *AssetContract) Init(stub shim.ChaincodeStubInterface) peer.Response {
	return shim.Success(nil)
}

// Invoke is called per transaction on the chaincode
func (s *AssetContract) Invoke(stub shim.ChaincodeStubInterface) peer.Response {
	fn, args := stub.GetFunctionAndParameters()

	var result string
	var err error
	if fn == "CreateAsset" {
		result, err = s.CreateAsset(stub, args)
	} else if fn == "GetAsset" {
		result, err = s.GetAsset(stub, args)
	} else if fn == "GetAllAssets" {
		result, err = s.GetAllAssets(stub, args)
	} else {
		return shim.Error("Invalid function name")
	}

	if err != nil {
		return shim.Error(err.Error())
	}

	return shim.Success([]byte(result))
}

// CreateAsset creates a new asset in the world state
func (s *AssetContract) CreateAsset(stub shim.ChaincodeStubInterface, args []string) (string, error) {
	if len(args) != 5 {
		return "", fmt.Errorf("Incorrect arguments. Expecting: id, name, description, owner, value")
	}

	asset := Asset{
		ID:          args[0],
		Name:        args[1],
		Description: args[2],
		Owner:       args[3],
		Value:       args[4],
		Status:      "pending",
	}

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return "", fmt.Errorf("failed to marshal asset: %v", err)
	}

	err = stub.PutState(args[0], assetJSON)
	if err != nil {
		return "", fmt.Errorf("failed to put asset to world state: %v", err)
	}

	// Emit event
	eventPayload := fmt.Sprintf("Asset created: %s", args[0])
	err = stub.SetEvent("AssetCreated", []byte(eventPayload))
	if err != nil {
		return "", fmt.Errorf("failed to emit event: %v", err)
	}

	return stub.GetTxID(), nil
}

// GetAsset returns the asset stored in the world state
func (s *AssetContract) GetAsset(stub shim.ChaincodeStubInterface, args []string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("Incorrect arguments. Expecting: id")
	}

	assetJSON, err := stub.GetState(args[0])
	if err != nil {
		return "", fmt.Errorf("failed to read from world state: %v", err)
	}
	if assetJSON == nil {
		return "", fmt.Errorf("the asset %s does not exist", args[0])
	}

	return string(assetJSON), nil
}

// GetAllAssets returns all assets found in world state
func (s *AssetContract) GetAllAssets(stub shim.ChaincodeStubInterface, args []string) (string, error) {
	resultsIterator, err := stub.GetStateByRange("", "")
	if err != nil {
		return "", fmt.Errorf("failed to get state iterator: %v", err)
	}
	defer resultsIterator.Close()

	var assets []Asset
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return "", fmt.Errorf("failed to get next key: %v", err)
		}

		var asset Asset
		err = json.Unmarshal(queryResponse.Value, &asset)
		if err != nil {
			continue // Skip invalid entries
		}
		assets = append(assets, asset)
	}

	assetsJSON, err := json.Marshal(assets)
	if err != nil {
		return "", fmt.Errorf("failed to marshal assets: %v", err)
	}

	return string(assetsJSON), nil
}

func main() {
	err := shim.Start(&AssetContract{})
	if err != nil {
		fmt.Printf("Error starting AssetContract chaincode: %v", err)
	}
}