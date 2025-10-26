package types

import (
	"encoding/json"
	"fmt"
	"time"
)

// Proof represents a proof of existence
type Proof struct {
	Hash      string    `json:"hash"`
	Creator   string    `json:"creator"`
	Timestamp time.Time `json:"timestamp"`
}

// NewProof creates a new proof
func NewProof(hash, creator string) Proof {
	return Proof{
		Hash:      hash,
		Creator:   creator,
		Timestamp: time.Now(),
	}
}

// Validate performs basic validation
func (p Proof) Validate() error {
	if len(p.Hash) == 0 {
		return fmt.Errorf("hash cannot be empty")
	}
	if len(p.Creator) == 0 {
		return fmt.Errorf("creator cannot be empty")
	}
	return nil
}

// MustMarshalProof marshals a proof to JSON
func MustMarshalProof(proof Proof) []byte {
	proofJSON, err := json.Marshal(proof)
	if err != nil {
		panic(err)
	}
	return proofJSON
}

// MustUnmarshalProof unmarshals JSON to a proof
func MustUnmarshalProof(bz []byte) Proof {
	var proof Proof
	err := json.Unmarshal(bz, &proof)
	if err != nil {
		panic(err)
	}
	return proof
}

