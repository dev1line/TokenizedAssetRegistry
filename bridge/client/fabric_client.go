package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	"github.com/hyperledger/fabric-sdk-go/pkg/core/config"
	"github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"
)

type FabricClient struct {
	sdk    *fabsdk.FabricSDK
	client *channel.Client
}

type Asset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Owner       string `json:"owner"`
	Value       string `json:"value"`
	Status      string `json:"status"`
}

func NewFabricClient(configPath string, channelID string) (*FabricClient, error) {
	configOpt := config.FromFile(configPath)
	sdk, err := fabsdk.New(configOpt)
	if err != nil {
		return nil, fmt.Errorf("failed to create fabric SDK: %v", err)
	}

	clientChannelContext := sdk.ChannelContext(channelID, fabsdk.WithUser("User1"), fabsdk.WithOrg("Org1"))
	client, err := channel.New(clientChannelContext)
	if err != nil {
		return nil, fmt.Errorf("failed to create channel client: %v", err)
	}

	return &FabricClient{
		sdk:    sdk,
		client: client,
	}, nil
}

func (fc *FabricClient) CreateAsset(asset Asset) error {
	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return fmt.Errorf("failed to marshal asset: %v", err)
	}

	req := channel.Request{
		ChaincodeID: "asset",
		Fcn:         "CreateAsset",
		Args:        [][]byte{[]byte(asset.ID), assetJSON},
	}

	resp, err := fc.client.Execute(req)
	if err != nil {
		return fmt.Errorf("failed to execute transaction: %v", err)
	}

	log.Printf("Asset created on Fabric. TxID: %s", resp.TransactionID)
	return nil
}

func (fc *FabricClient) GetAsset(id string) (*Asset, error) {
	req := channel.Request{
		ChaincodeID: "asset",
		Fcn:         "GetAsset",
		Args:        [][]byte{[]byte(id)},
	}

	resp, err := fc.client.Query(req)
	if err != nil {
		return nil, fmt.Errorf("failed to query asset: %v", err)
	}

	var asset Asset
	if err := json.Unmarshal(resp.Payload, &asset); err != nil {
		return nil, fmt.Errorf("failed to unmarshal asset: %v", err)
	}

	return &asset, nil
}

func (fc *FabricClient) GetAllAssets() ([]Asset, error) {
	req := channel.Request{
		ChaincodeID: "asset",
		Fcn:         "GetAllAssets",
		Args:        [][]byte{},
	}

	resp, err := fc.client.Query(req)
	if err != nil {
		return nil, fmt.Errorf("failed to query assets: %v", err)
	}

	var assets []Asset
	payload := resp.Payload

	// Handle array of JSON strings
	if bytes.HasPrefix(payload, []byte("[")) {
		var payloadArray []string
		if err := json.Unmarshal(payload, &payloadArray); err != nil {
			return nil, fmt.Errorf("failed to unmarshal payload array: %v", err)
		}

		for _, assetJSON := range payloadArray {
			var asset Asset
			if err := json.Unmarshal([]byte(assetJSON), &asset); err != nil {
				continue // Skip invalid entries
			}
			assets = append(assets, asset)
		}
	} else {
		var asset Asset
		if err := json.Unmarshal(payload, &asset); err != nil {
			return nil, fmt.Errorf("failed to unmarshal asset: %v", err)
		}
		assets = append(assets, asset)
	}

	return assets, nil
}

func (fc *FabricClient) Close() {
	fc.sdk.Close()
}
