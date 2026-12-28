package app

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	authante "github.com/cosmos/cosmos-sdk/x/auth/ante"
)

// TxTimeoutHeightDecorator backports Cosmos SDK GHSA-m5cv-cwvp-25hg (fixed
// upstream in cosmos-sdk v0.53.9; the v0.50.x line is EOL).
//
// In addition to rejecting transactions whose non-zero timeout_height is
// strictly less than the current block height, it rejects transactions during
// CheckTx / ReCheckTx whose timeout_height equals the last committed block
// height, because the transaction cannot execute before height+1.
// Before the first block has committed (lastBlockHeight() == 0), InitChain sets
// checkState's block height to InitialHeight and a tx targeting InitialHeight
// can still execute in the initial block, so equality is permitted then.
type TxTimeoutHeightDecorator struct {
	lastBlockHeight func() int64
}

// NewTxTimeoutHeightDecorator returns a TxTimeoutHeightDecorator that rejects
// already-expired transactions during CheckTx and ReCheckTx.
func NewTxTimeoutHeightDecorator(lastBlockHeight func() int64) TxTimeoutHeightDecorator {
	return TxTimeoutHeightDecorator{
		lastBlockHeight: lastBlockHeight,
	}
}

// AnteHandle rejects transactions whose non-zero timeout_height has passed, or
// equals the current block height during CheckTx/ReCheckTx after block 1.
func (txh TxTimeoutHeightDecorator) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	timeoutTx, ok := tx.(authante.TxWithTimeoutHeight)
	if !ok {
		return ctx, errorsmod.Wrap(sdkerrors.ErrTxDecode, "expected tx to implement TxWithTimeoutHeight")
	}

	timeoutHeight := timeoutTx.GetTimeoutHeight()
	if timeoutHeight > 0 && ctx.BlockHeight() >= 0 {
		blockHeight := uint64(ctx.BlockHeight())
		isCheckTx := ctx.IsCheckTx() || ctx.IsReCheckTx()
		isInitialBlockCheck := isCheckTx && txh.lastBlockHeight != nil && txh.lastBlockHeight() == 0
		if blockHeight > timeoutHeight || (isCheckTx && !isInitialBlockCheck && blockHeight == timeoutHeight) {
			return ctx, errorsmod.Wrapf(
				sdkerrors.ErrTxTimeoutHeight, "block height: %d, timeout height: %d", ctx.BlockHeight(), timeoutHeight,
			)
		}
	}

	return next(ctx, tx, simulate)
}
