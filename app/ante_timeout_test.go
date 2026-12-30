package app

import (
	"testing"

	storetypes "cosmossdk.io/store/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"
	protov2 "google.golang.org/protobuf/proto"
)

type mockTimeoutTx struct {
	timeoutHeight uint64
}

func (m mockTimeoutTx) GetMsgs() []sdk.Msg                    { return nil }
func (m mockTimeoutTx) GetMsgsV2() ([]protov2.Message, error) { return nil, nil }
func (m mockTimeoutTx) GetTimeoutHeight() uint64              { return m.timeoutHeight }

type mockNonTimeoutTx struct{}

func (m mockNonTimeoutTx) GetMsgs() []sdk.Msg                    { return nil }
func (m mockNonTimeoutTx) GetMsgsV2() ([]protov2.Message, error) { return nil, nil }

func TestTxTimeoutHeightDecorator(t *testing.T) {
	tests := []struct {
		name            string
		timeoutHeight   uint64
		blockHeight     int64
		lastBlockHeight func() int64
		isCheckTx       bool
		isReCheckTx     bool
		simulate        bool
		expectedErr     error
	}{
		{
			name:            "no timeout (zero) passes CheckTx",
			timeoutHeight:   0,
			blockHeight:     10,
			lastBlockHeight: func() int64 { return 10 },
			isCheckTx:       true,
			isReCheckTx:     false,
			simulate:        false,
			expectedErr:     nil,
		},
		{
			name:            "future timeout passes CheckTx",
			timeoutHeight:   11,
			blockHeight:     10,
			lastBlockHeight: func() int64 { return 10 },
			isCheckTx:       true,
			isReCheckTx:     false,
			simulate:        false,
			expectedErr:     nil,
		},
		{
			name:            "same height passes DeliverTx",
			timeoutHeight:   10,
			blockHeight:     10,
			lastBlockHeight: func() int64 { return 10 },
			isCheckTx:       false,
			isReCheckTx:     false,
			simulate:        false,
			expectedErr:     nil,
		},
		{
			name:            "same height rejected during CheckTx (GHSA-m5cv-cwvp-25hg)",
			timeoutHeight:   10,
			blockHeight:     10,
			lastBlockHeight: func() int64 { return 10 },
			isCheckTx:       true,
			isReCheckTx:     false,
			simulate:        false,
			expectedErr:     sdkerrors.ErrTxTimeoutHeight,
		},
		{
			name:            "same height rejected during ReCheckTx (GHSA-m5cv-cwvp-25hg)",
			timeoutHeight:   10,
			blockHeight:     10,
			lastBlockHeight: func() int64 { return 10 },
			isCheckTx:       true,
			isReCheckTx:     true,
			simulate:        false,
			expectedErr:     sdkerrors.ErrTxTimeoutHeight,
		},
		{
			name:            "same height rejected during CheckTx with nil lastBlockHeight",
			timeoutHeight:   10,
			blockHeight:     10,
			lastBlockHeight: nil,
			isCheckTx:       true,
			isReCheckTx:     false,
			simulate:        false,
			expectedErr:     sdkerrors.ErrTxTimeoutHeight,
		},
		{
			name:            "same height allowed during initial block CheckTx before block 1 commits",
			timeoutHeight:   1,
			blockHeight:     1,
			lastBlockHeight: func() int64 { return 0 },
			isCheckTx:       true,
			isReCheckTx:     false,
			simulate:        false,
			expectedErr:     nil,
		},
		{
			name:            "past timeout rejected during DeliverTx",
			timeoutHeight:   9,
			blockHeight:     10,
			lastBlockHeight: func() int64 { return 10 },
			isCheckTx:       false,
			isReCheckTx:     false,
			simulate:        false,
			expectedErr:     sdkerrors.ErrTxTimeoutHeight,
		},
		{
			name:            "past timeout rejected during CheckTx",
			timeoutHeight:   9,
			blockHeight:     10,
			lastBlockHeight: func() int64 { return 10 },
			isCheckTx:       true,
			isReCheckTx:     false,
			simulate:        false,
			expectedErr:     sdkerrors.ErrTxTimeoutHeight,
		},
		{
			name:            "past timeout rejected during initial block CheckTx",
			timeoutHeight:   2,
			blockHeight:     3,
			lastBlockHeight: func() int64 { return 0 },
			isCheckTx:       true,
			isReCheckTx:     false,
			simulate:        false,
			expectedErr:     sdkerrors.ErrTxTimeoutHeight,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := testutil.DefaultContext(
				storetypes.NewKVStoreKey("test"),
				storetypes.NewTransientStoreKey("test-transient"),
			).WithBlockHeight(tc.blockHeight).WithIsCheckTx(tc.isCheckTx).WithIsReCheckTx(tc.isReCheckTx)

			decorator := NewTxTimeoutHeightDecorator(tc.lastBlockHeight)
			nextCalled := false
			next := func(ctx sdk.Context, _ sdk.Tx, _ bool) (sdk.Context, error) {
				nextCalled = true
				return ctx, nil
			}

			_, err := decorator.AnteHandle(ctx, mockTimeoutTx{timeoutHeight: tc.timeoutHeight}, tc.simulate, next)
			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.False(t, nextCalled)
			} else {
				require.NoError(t, err)
				require.True(t, nextCalled)
			}
		})
	}
}

func TestTxTimeoutHeightDecoratorRejectsNonTimeoutTx(t *testing.T) {
	ctx := testutil.DefaultContext(
		storetypes.NewKVStoreKey("test"),
		storetypes.NewTransientStoreKey("test-transient"),
	).WithBlockHeight(10).WithIsCheckTx(true)

	decorator := NewTxTimeoutHeightDecorator(func() int64 { return 10 })
	next := func(ctx sdk.Context, _ sdk.Tx, _ bool) (sdk.Context, error) {
		t.Fatal("next should not be called")
		return ctx, nil
	}

	_, err := decorator.AnteHandle(ctx, mockNonTimeoutTx{}, false, next)
	require.ErrorIs(t, err, sdkerrors.ErrTxDecode)
}
