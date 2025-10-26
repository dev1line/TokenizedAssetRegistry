package keeper

import (
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/hybridrwa/x/proofofexistence/types"
)

type Keeper struct {
	cdc      codec.Codec
	storeKey sdk.StoreKey
}

func NewKeeper(cdc codec.Codec, storeKey sdk.StoreKey) *Keeper {
	return &Keeper{
		cdc:      cdc,
		storeKey: storeKey,
	}
}

// CreateProof creates a new proof of existence
func (k Keeper) CreateProof(ctx sdk.Context, proof types.Proof) error {
	store := ctx.KVStore(k.storeKey)
	
	// Check if proof already exists
	if k.ProofExists(ctx, proof.Hash) {
		return types.ErrHashExists
	}
	
	// Store the proof
	store.Set(types.ProofKey(proof.Hash), k.cdc.MustMarshal(&proof))
	
	return nil
}

// GetProof retrieves a proof by hash
func (k Keeper) GetProof(ctx sdk.Context, hash string) (types.Proof, error) {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.ProofKey(hash))
	
	if bz == nil {
		return types.Proof{}, types.ErrHashDoesNotExist
	}
	
	var proof types.Proof
	k.cdc.MustUnmarshal(bz, &proof)
	
	return proof, nil
}

// ProofExists checks if a proof exists
func (k Keeper) ProofExists(ctx sdk.Context, hash string) bool {
	store := ctx.KVStore(k.storeKey)
	return store.Has(types.ProofKey(hash))
}

// GetAllProofs returns all proofs
func (k Keeper) GetAllProofs(ctx sdk.Context) []types.Proof {
	store := ctx.KVStore(k.storeKey)
	iterator := sdk.KVStorePrefixIterator(store, types.ProofKeyPrefix)
	defer iterator.Close()
	
	var proofs []types.Proof
	for ; iterator.Valid(); iterator.Next() {
		var proof types.Proof
		k.cdc.MustUnmarshal(iterator.Value(), &proof)
		proofs = append(proofs, proof)
	}
	
	return proofs
}

