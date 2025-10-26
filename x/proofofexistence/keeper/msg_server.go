package keeper

import (
	"context"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/hybridrwa/x/proofofexistence/types"
)

var _ types.MsgServer = msgServer{}

type msgServer struct {
	keeper Keeper
}

func NewMsgServerImpl(keeper Keeper) types.MsgServer {
	return &msgServer{keeper: keeper}
}

func (k msgServer) CreateProof(goCtx context.Context, msg *types.MsgCreateProof) (*types.MsgCreateProofResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	
	proof := types.NewProof(msg.Hash, msg.Creator)
	
	if err := k.keeper.CreateProof(ctx, proof); err != nil {
		return nil, err
	}
	
	return &types.MsgCreateProofResponse{}, nil
}

