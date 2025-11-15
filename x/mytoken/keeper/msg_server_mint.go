package keeper

import (
	"context"

	"learn-chain/x/mytoken/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) Mint(ctx context.Context, msg *types.MsgMint) (*types.MsgMintResponse, error) {
	// Validate creator address (kept mostly for sanity / potential future auth checks)
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// Parse the amount string (e.g. "1000token") into sdk.Coins
	coins, err := sdk.ParseCoinsNormalized(msg.Amount)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid amount")
	}

	// Mint coins into the mytoken module account
	if err := k.bankKeeper.MintCoins(ctx, types.ModuleName, coins); err != nil {
		return nil, err
	}

	// Convert receiver bech32 string into an address
	receiverBz, err := k.addressCodec.StringToBytes(msg.Receiver)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid receiver address")
	}

	receiverAddr := sdk.AccAddress(receiverBz)

	// Send minted coins from the module account to the receiver account
	if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, receiverAddr, coins); err != nil {
		return nil, err
	}

	return &types.MsgMintResponse{}, nil
}
