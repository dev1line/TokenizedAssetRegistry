package types

import (
	paramtypes "github.com/cosmos/cosmos-sdk/x/params/types"
)

var (
	KeyMaxHashLength = []byte("MaxHashLength")
	KeyMinHashLength = []byte("MinHashLength")
)

// Params defines the parameters for the module
type Params struct {
	MaxHashLength uint64 `protobuf:"varint,1,opt,name=maxHashLength,proto3" json:"maxHashLength,omitempty"`
	MinHashLength uint64 `protobuf:"varint,2,opt,name=minHashLength,proto3" json:"minHashLength,omitempty"`
}

// NewParams creates a new Params instance
func NewParams(maxHashLength, minHashLength uint64) Params {
	return Params{
		MaxHashLength: maxHashLength,
		MinHashLength: minHashLength,
	}
}

// DefaultParams returns a default set of parameters
func DefaultParams() Params {
	return NewParams(64, 32) // Default max 64 chars, min 32 chars
}

// ParamSetPairs returns the parameter set pairs
func (p *Params) ParamSetPairs() paramtypes.ParamSetPairs {
	return paramtypes.ParamSetPairs{
		paramtypes.NewParamSetPair(KeyMaxHashLength, &p.MaxHashLength, validateHashLength),
		paramtypes.NewParamSetPair(KeyMinHashLength, &p.MinHashLength, validateHashLength),
	}
}

// Validate performs basic validation on parameters
func (p Params) Validate() error {
	if p.MaxHashLength < p.MinHashLength {
		return fmt.Errorf("max hash length (%d) should be greater than or equal to min hash length (%d)", p.MaxHashLength, p.MinHashLength)
	}
	if p.MinHashLength == 0 {
		return fmt.Errorf("min hash length should be greater than 0")
	}
	return nil
}

func validateHashLength(i interface{}) error {
	_, ok := i.(uint64)
	if !ok {
		return fmt.Errorf("invalid parameter type: %T", i)
	}
	return nil
}

