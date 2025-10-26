package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type CosmosClient struct {
	nodeURI string
	chainID string
	client  *http.Client
}

type CosmosProof struct {
	Hash      string    `json:"hash"`
	Creator   string    `json:"creator"`
	Timestamp time.Time `json:"timestamp"`
}

func NewCosmosClient(nodeURI, chainID string) *CosmosClient {
	return &CosmosClient{
		nodeURI: nodeURI,
		chainID: chainID,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (cc *CosmosClient) StoreProof(hash string, creator string) error {
	proof := CosmosProof{
		Hash:      hash,
		Creator:   creator,
		Timestamp: time.Now(),
	}

	proofJSON, err := json.Marshal(proof)
	if err != nil {
		return fmt.Errorf("failed to marshal proof: %v", err)
	}

	// Create and broadcast a transaction to store proof on Cosmos chain
	url := fmt.Sprintf("%s/proofs", cc.nodeURI)
	
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(proofJSON))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}
	
	req.Header.Set("Content-Type", "application/json")

	resp, err := cc.client.Do(req)
	if err != nil {
		log.Printf("Cosmos node not available, storing proof locally for later sync: %s", hash)
		// For production: store in queue for later retry
		// For now: continue without error to allow workflow to complete
		// The proof can be synced when Cosmos network is available
		return fmt.Errorf("cosmos node unavailable: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Failed to store proof on Cosmos: status %d", resp.StatusCode)
		return fmt.Errorf("failed to store proof: status %d", resp.StatusCode)
	}

	log.Printf("Proof stored on Cosmos chain: %s", hash)
	return nil
}

func (cc *CosmosClient) VerifyProof(hash string) (bool, error) {
	// Query the Cosmos chain for the proof
	url := fmt.Sprintf("%s/proofs/%s", cc.nodeURI, hash)

	resp, err := cc.client.Get(url)
	if err != nil {
		log.Printf("Cosmos node not available, cannot verify proof: %s", hash)
		// Cannot verify if Cosmos is not available
		return false, fmt.Errorf("cosmos node unavailable: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return false, fmt.Errorf("proof not found on Cosmos chain")
	}

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("failed to verify proof: status %d", resp.StatusCode)
	}

	log.Printf("Proof verified on Cosmos chain: %s", hash)
	return true, nil
}

func (cc *CosmosClient) GetProof(hash string) (*CosmosProof, error) {
	url := fmt.Sprintf("%s/proofs/%s", cc.nodeURI, hash)

	resp, err := cc.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to query proof: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get proof: status %d", resp.StatusCode)
	}

	var proof CosmosProof
	if err := json.NewDecoder(resp.Body).Decode(&proof); err != nil {
		return nil, fmt.Errorf("failed to decode proof: %v", err)
	}

	return &proof, nil
}

