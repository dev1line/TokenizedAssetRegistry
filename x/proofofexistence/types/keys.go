package types

import (
	"encoding/binary"
	"fmt"
)

const (
	ModuleName = "proofofexistence"
	StoreKey   = ModuleName
	RouterKey  = ModuleName
)

const (
	ProofKeyPrefix = "proof:"
)

// ProofKey returns the key under which a proof is stored
func ProofKey(hash string) []byte {
	return []byte(fmt.Sprintf("%s%s", ProofKeyPrefix, hash))
}

// GetProofHash extracts the hash from a proof key
func GetProofHash(key []byte) string {
	return string(key[len(ProofKeyPrefix):])
}

