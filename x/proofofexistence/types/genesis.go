package types

import (
	"fmt"
)

// NewGenesisState creates a new genesis state
func NewGenesisState(params Params, proofs []Proof) *GenesisState {
	return &GenesisState{
		Params: params,
		Proofs: proofs,
	}
}

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params: DefaultParams(),
		Proofs: []Proof{},
	}
}

// Validate validates the genesis state
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}

	for _, proof := range gs.Proofs {
		if err := proof.Validate(); err != nil {
			return err
		}
	}

	return nil
}

