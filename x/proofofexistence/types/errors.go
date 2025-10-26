package types

import (
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var (
	ErrHashExists = sdkerrors.Register(ModuleName, 2, "proof of existence hash already exists")
	ErrHashDoesNotExist = sdkerrors.Register(ModuleName, 3, "proof of existence hash does not exist")
)

