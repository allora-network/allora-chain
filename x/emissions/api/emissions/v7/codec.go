package emissionsv7

import (
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

//nolint:exhaustruct
func RegisterInterfaces(registry types.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&UpdateParamsRequest{},
		&CreateNewTopicRequest{},
		&RegisterRequest{},
		&RemoveRegistrationRequest{},
		&AddStakeRequest{},
		&RemoveStakeRequest{},
		&CancelRemoveStakeRequest{},
		&DelegateStakeRequest{},
		&RewardDelegateStakeRequest{},
		&RemoveDelegateStakeRequest{},
		&CancelRemoveDelegateStakeRequest{},
		&FundTopicRequest{},
		&AddToWhitelistAdminRequest{},
		&RemoveFromWhitelistAdminRequest{},
		&InsertWorkerPayloadRequest{},
		&InsertReputerPayloadRequest{},
		&AddToGlobalWhitelistRequest{},
		&RemoveFromGlobalWhitelistRequest{},
		&AddToGlobalWorkerWhitelistRequest{},
		&RemoveFromGlobalWorkerWhitelistRequest{},
		&AddToGlobalReputerWhitelistRequest{},
		&RemoveFromGlobalReputerWhitelistRequest{},
		&AddToGlobalAdminWhitelistRequest{},
		&RemoveFromGlobalAdminWhitelistRequest{},
		&BulkAddToGlobalWorkerWhitelistRequest{},
		&BulkRemoveFromGlobalWorkerWhitelistRequest{},
		&BulkAddToGlobalReputerWhitelistRequest{},
		&BulkRemoveFromGlobalReputerWhitelistRequest{},
		&BulkAddToTopicWorkerWhitelistRequest{},
		&BulkRemoveFromTopicWorkerWhitelistRequest{},
		&BulkAddToTopicReputerWhitelistRequest{},
		&BulkRemoveFromTopicReputerWhitelistRequest{},
		&EnableTopicWorkerWhitelistRequest{},
		&DisableTopicWorkerWhitelistRequest{},
		&EnableTopicReputerWhitelistRequest{},
		&DisableTopicReputerWhitelistRequest{},
		&AddToTopicCreatorWhitelistRequest{},
		&RemoveFromTopicCreatorWhitelistRequest{},
		&AddToTopicWorkerWhitelistRequest{},
		&RemoveFromTopicWorkerWhitelistRequest{},
		&AddToTopicReputerWhitelistRequest{},
		&RemoveFromTopicReputerWhitelistRequest{},
	)
}

// So we need to register types like:
func RegisterTypes(registry *codec.LegacyAmino) {
	// Internal types used by requests
	registry.RegisterConcrete(&OptionalParams{}, "emissions/v7/OptionalParams", nil) //nolint:exhaustruct
}
