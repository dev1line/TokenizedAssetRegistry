package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgCreateProof{}

type MsgCreateProof struct {
	Hash    string `protobuf:"bytes,1,opt,name=hash,proto3" json:"hash,omitempty"`
	Creator string `protobuf:"bytes,2,opt,name=creator,proto3" json:"creator,omitempty"`
}

func NewMsgCreateProof(hash string, creator string) *MsgCreateProof {
	return &MsgCreateProof{
		Hash:    hash,
		Creator: creator,
	}
}

func (msg *MsgCreateProof) Route() string {
	return RouterKey
}

func (msg *MsgCreateProof) Type() string {
	return "CreateProof"
}

func (msg *MsgCreateProof) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgCreateProof) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgCreateProof) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}

type MsgCreateProofResponse struct {
}

func NewMsgCreateProofResponse() *MsgCreateProofResponse {
	return &MsgCreateProofResponse{}
}

