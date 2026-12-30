package emissionsv9

import (
	"testing"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

func TestRegisterInterfacesResolvesGlobalAndBulkMessages(t *testing.T) {
	registry := codectypes.NewInterfaceRegistry()
	RegisterInterfaces(registry)
	cdc := codec.NewProtoCodec(registry)

	testCases := []struct {
		name string
		msg  sdk.Msg
	}{
		{name: "update topic", msg: &UpdateTopicRequest{}},
		{name: "transfer actor ownership", msg: &TransferActorOwnershipRequest{}},
		{name: "add global worker", msg: &AddToGlobalWorkerWhitelistRequest{}},
		{name: "remove global worker", msg: &RemoveFromGlobalWorkerWhitelistRequest{}},
		{name: "add global reputer", msg: &AddToGlobalReputerWhitelistRequest{}},
		{name: "remove global reputer", msg: &RemoveFromGlobalReputerWhitelistRequest{}},
		{name: "add global admin", msg: &AddToGlobalAdminWhitelistRequest{}},
		{name: "remove global admin", msg: &RemoveFromGlobalAdminWhitelistRequest{}},
		{name: "bulk add global worker", msg: &BulkAddToGlobalWorkerWhitelistRequest{}},
		{name: "bulk remove global worker", msg: &BulkRemoveFromGlobalWorkerWhitelistRequest{}},
		{name: "bulk add global reputer", msg: &BulkAddToGlobalReputerWhitelistRequest{}},
		{name: "bulk remove global reputer", msg: &BulkRemoveFromGlobalReputerWhitelistRequest{}},
		{name: "bulk add topic worker", msg: &BulkAddToTopicWorkerWhitelistRequest{}},
		{name: "bulk remove topic worker", msg: &BulkRemoveFromTopicWorkerWhitelistRequest{}},
		{name: "bulk add topic reputer", msg: &BulkAddToTopicReputerWhitelistRequest{}},
		{name: "bulk remove topic reputer", msg: &BulkRemoveFromTopicReputerWhitelistRequest{}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resolved, err := registry.Resolve(sdk.MsgTypeURL(tc.msg))
			require.NoError(t, err)
			require.IsType(t, tc.msg, resolved)

			packed, err := codectypes.NewAnyWithValue(tc.msg)
			require.NoError(t, err)

			var decoded sdk.Msg
			require.NoError(t, cdc.UnpackAny(packed, &decoded))
			require.IsType(t, tc.msg, decoded)
		})
	}
}
