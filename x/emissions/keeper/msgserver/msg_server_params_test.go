package msgserver_test

import (
	cosmosMath "cosmossdk.io/math"
	"github.com/cometbft/cometbft/crypto/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"

	alloraMath "github.com/allora-network/allora-chain/math"
	"github.com/allora-network/allora-chain/x/emissions/types"
)

func (s *MsgServerTestSuite) TestUpdateAllParams() {
	ctx, msgServer := s.Ctx(), s.EmissionsMsgServer()
	require := s.Require()

	adminPrivateKey := secp256k1.GenPrivKey()
	adminAddr := sdk.AccAddress(adminPrivateKey.PubKey().Address())

	err := s.WhitelistsKeeper().AddWhitelistAdmin(ctx, adminAddr.String())
	require.NoError(err)

	newParams := &types.OptionalParams{ //nolint:exhaustruct_v5
		Version:                             []string{"1234"},
		MinTopicWeight:                      []alloraMath.Dec{alloraMath.NewDecFromInt64(1234)},
		RequiredMinimumStake:                []cosmosMath.Int{cosmosMath.NewInt(1234)},
		RemoveStakeDelayWindow:              []int64{1234},
		MinEpochLength:                      []int64{1234},
		BetaEntropy:                         []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		LearningRate:                        []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		GradientDescentMaxIters:             []uint64{1234},
		MaxGradientThreshold:                []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		MinStakeFraction:                    []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		EpsilonReputer:                      []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		MaxUnfulfilledWorkerRequests:        []uint64{1234},
		MaxUnfulfilledReputerRequests:       []uint64{1234},
		TopicRewardStakeImportance:          []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		TopicRewardFeeRevenueImportance:     []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		TopicRewardAlpha:                    []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		TaskRewardAlpha:                     []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		ValidatorsVsAlloraPercentReward:     []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		MaxSamplesToScaleScores:             []uint64{1234},
		MinTopInferersToReward:              []uint64{3},
		MaxTopInferersToReward:              []uint64{1234},
		MaxTopForecastersToReward:           []uint64{1234},
		MaxTopReputersToReward:              []uint64{1234},
		CreateTopicFee:                      []cosmosMath.Int{cosmosMath.NewInt(1234)},
		RegistrationFee:                     []cosmosMath.Int{cosmosMath.NewInt(1234)},
		DefaultPageLimit:                    []uint64{1234},
		MaxPageLimit:                        []uint64{1234},
		MinEpochLengthRecordLimit:           []int64{1234},
		MaxSerializedMsgLength:              []int64{1234},
		PRewardInference:                    []alloraMath.Dec{alloraMath.NewDecFromInt64(1234)},
		PRewardForecast:                     []alloraMath.Dec{alloraMath.NewDecFromInt64(1234)},
		PRewardReputer:                      []alloraMath.Dec{alloraMath.NewDecFromInt64(1234)},
		CRewardInference:                    []alloraMath.Dec{alloraMath.NewDecFromInt64(1234)},
		CRewardForecast:                     []alloraMath.Dec{alloraMath.NewDecFromInt64(1234)},
		BlocksPerMonth:                      []uint64{1234},
		HalfMaxProcessStakeRemovalsEndBlock: []uint64{1234},
		DataSendingFee:                      []cosmosMath.Int{cosmosMath.NewInt(1234)},
		EpsilonSafeDiv:                      []alloraMath.Dec{alloraMath.MustNewDecFromString(".1234")},
		MaxElementsPerForecast:              []uint64{1234},
		MaxActiveTopicsPerBlock:             []uint64{1234},
		MaxStringLength:                     []uint64{1234},
		InitialRegretQuantile:               []alloraMath.Dec{alloraMath.ZeroDec()},
		PNormSafeDiv:                        []alloraMath.Dec{alloraMath.ZeroDec()},
		GlobalWhitelistEnabled:              []bool{true},
		TopicCreatorWhitelistEnabled:        []bool{true},
		MinExperiencedWorkerRegrets:         []uint64{1234},
		InferenceOutlierDetectionThreshold:  []alloraMath.Dec{alloraMath.MustNewDecFromString("11")},
		InferenceOutlierDetectionAlpha:      []alloraMath.Dec{alloraMath.MustNewDecFromString("0.2")},
		LambdaInitialScore:                  []alloraMath.Dec{alloraMath.MustNewDecFromString("2")},
		GlobalWorkerWhitelistEnabled:        []bool{true},
		GlobalReputerWhitelistEnabled:       []bool{true},
		GlobalForecasterWhitelistEnabled:    []bool{true},
		GlobalAdminWhitelistAppended:        []bool{true},
		MaxWhitelistInputArrayLength:        []uint64{10},
		MinWeightThresholdForStdnorm:        []alloraMath.Dec{alloraMath.MustNewDecFromString("0.000001")},
		MaxCanonicalLabelByteLength:         []uint64{128},
		MaxTopicLabelWhitelistSize:          []uint64{256},
		MaxEpochLabelRegistrySize:           []uint64{1024},
	}

	updateMsg := &types.UpdateParamsRequest{
		Sender: adminAddr.String(),
		Params: newParams,
	}

	response, err := msgServer.UpdateParams(ctx, updateMsg)
	require.NoError(err)
	require.NotNil(response)

	updatedParams, err := s.ParamsKeeper().GetParams(ctx)
	require.NoError(err)

	require.Equal(newParams.Version[0], updatedParams.Version)
	require.Equal(newParams.MinTopicWeight[0], updatedParams.MinTopicWeight)
	require.Equal(newParams.RequiredMinimumStake[0], updatedParams.RequiredMinimumStake)
	require.Equal(newParams.RemoveStakeDelayWindow[0], updatedParams.RemoveStakeDelayWindow)
	require.Equal(newParams.MinEpochLength[0], updatedParams.MinEpochLength)
	require.Equal(newParams.BetaEntropy[0], updatedParams.BetaEntropy)
	require.Equal(newParams.LearningRate[0], updatedParams.LearningRate)
	require.Equal(newParams.MaxGradientThreshold[0], updatedParams.MaxGradientThreshold)
	require.Equal(newParams.MinStakeFraction[0], updatedParams.MinStakeFraction)
	require.Equal(newParams.EpsilonReputer[0], updatedParams.EpsilonReputer)
	require.Equal(newParams.MaxUnfulfilledWorkerRequests[0], updatedParams.MaxUnfulfilledWorkerRequests)
	require.Equal(newParams.MaxUnfulfilledReputerRequests[0], updatedParams.MaxUnfulfilledReputerRequests)
	require.Equal(newParams.TopicRewardStakeImportance[0], updatedParams.TopicRewardStakeImportance)
	require.Equal(newParams.TopicRewardFeeRevenueImportance[0], updatedParams.TopicRewardFeeRevenueImportance)
	require.Equal(newParams.TopicRewardAlpha[0], updatedParams.TopicRewardAlpha)
	require.Equal(newParams.TaskRewardAlpha[0], updatedParams.TaskRewardAlpha)
	require.Equal(newParams.ValidatorsVsAlloraPercentReward[0], updatedParams.ValidatorsVsAlloraPercentReward)
	require.Equal(newParams.MaxSamplesToScaleScores[0], updatedParams.MaxSamplesToScaleScores)
	require.Equal(newParams.MinTopInferersToReward[0], updatedParams.MinTopInferersToReward)
	require.Equal(newParams.MaxTopInferersToReward[0], updatedParams.MaxTopInferersToReward)
	require.Equal(newParams.MaxTopForecastersToReward[0], updatedParams.MaxTopForecastersToReward)
	require.Equal(newParams.MaxTopReputersToReward[0], updatedParams.MaxTopReputersToReward)
	require.Equal(newParams.CreateTopicFee[0], updatedParams.CreateTopicFee)
	require.Equal(newParams.GradientDescentMaxIters[0], updatedParams.GradientDescentMaxIters)
	require.Equal(newParams.RegistrationFee[0], updatedParams.RegistrationFee)
	require.Equal(newParams.DefaultPageLimit[0], updatedParams.DefaultPageLimit)
	require.Equal(newParams.MaxPageLimit[0], updatedParams.MaxPageLimit)
	require.Equal(newParams.MinEpochLengthRecordLimit[0], updatedParams.MinEpochLengthRecordLimit)
	require.Equal(newParams.MaxSerializedMsgLength[0], updatedParams.MaxSerializedMsgLength)
	require.Equal(newParams.PRewardInference[0], updatedParams.PRewardInference)
	require.Equal(newParams.PRewardForecast[0], updatedParams.PRewardForecast)
	require.Equal(newParams.PRewardReputer[0], updatedParams.PRewardReputer)
	require.Equal(newParams.CRewardInference[0], updatedParams.CRewardInference)
	require.Equal(newParams.CRewardForecast[0], updatedParams.CRewardForecast)
	require.Equal(newParams.BlocksPerMonth[0], updatedParams.BlocksPerMonth)
	require.Equal(newParams.HalfMaxProcessStakeRemovalsEndBlock[0], updatedParams.HalfMaxProcessStakeRemovalsEndBlock)
	require.Equal(newParams.DataSendingFee[0], updatedParams.DataSendingFee)
	require.Equal(newParams.EpsilonSafeDiv[0], updatedParams.EpsilonSafeDiv)
	require.Equal(newParams.MaxElementsPerForecast[0], updatedParams.MaxElementsPerForecast)
	require.Equal(newParams.MaxActiveTopicsPerBlock[0], updatedParams.MaxActiveTopicsPerBlock)
	require.Equal(newParams.MaxStringLength[0], updatedParams.MaxStringLength)
	require.Equal(newParams.InitialRegretQuantile[0], updatedParams.InitialRegretQuantile)
	require.Equal(newParams.PNormSafeDiv[0], updatedParams.PNormSafeDiv)
	require.Equal(newParams.GlobalWhitelistEnabled[0], updatedParams.GlobalWhitelistEnabled)
	require.Equal(newParams.TopicCreatorWhitelistEnabled[0], updatedParams.TopicCreatorWhitelistEnabled)
	require.Equal(newParams.MinExperiencedWorkerRegrets[0], updatedParams.MinExperiencedWorkerRegrets)
	require.Equal(newParams.InferenceOutlierDetectionThreshold[0], updatedParams.InferenceOutlierDetectionThreshold)
	require.Equal(newParams.InferenceOutlierDetectionAlpha[0], updatedParams.InferenceOutlierDetectionAlpha)
	require.Equal(newParams.LambdaInitialScore[0], updatedParams.LambdaInitialScore)
	require.Equal(newParams.GlobalWorkerWhitelistEnabled[0], updatedParams.GlobalWorkerWhitelistEnabled)
	require.Equal(newParams.GlobalReputerWhitelistEnabled[0], updatedParams.GlobalReputerWhitelistEnabled)
	require.Equal(newParams.GlobalForecasterWhitelistEnabled[0], updatedParams.GlobalForecasterWhitelistEnabled)
	require.Equal(newParams.GlobalAdminWhitelistAppended[0], updatedParams.GlobalAdminWhitelistAppended)
	require.Equal(newParams.MaxWhitelistInputArrayLength[0], updatedParams.MaxWhitelistInputArrayLength)
	require.Equal(newParams.MinWeightThresholdForStdnorm[0], updatedParams.MinWeightThresholdForStdnorm)
	require.Equal(newParams.MaxCanonicalLabelByteLength[0], updatedParams.MaxCanonicalLabelByteLength)
	require.Equal(newParams.MaxTopicLabelWhitelistSize[0], updatedParams.MaxTopicLabelWhitelistSize)
	require.Equal(newParams.MaxEpochLabelRegistrySize[0], updatedParams.MaxEpochLabelRegistrySize)
}

func (s *MsgServerTestSuite) TestUpdateParamsRejectsZeroMaxUnfulfilledRequests() {
	ctx, msgServer := s.Ctx(), s.EmissionsMsgServer()
	require := s.Require()

	adminPrivateKey := secp256k1.GenPrivKey()
	adminAddr := sdk.AccAddress(adminPrivateKey.PubKey().Address())
	require.NoError(s.WhitelistsKeeper().AddWhitelistAdmin(ctx, adminAddr.String()))

	before, err := s.ParamsKeeper().GetParams(ctx)
	require.NoError(err)

	testCases := []struct {
		name   string
		params *types.OptionalParams
	}{
		{
			name: "worker cap",
			params: &types.OptionalParams{ //nolint:exhaustruct_v5
				MaxUnfulfilledWorkerRequests: []uint64{0},
			},
		},
		{
			name: "reputer cap",
			params: &types.OptionalParams{ //nolint:exhaustruct_v5
				MaxUnfulfilledReputerRequests: []uint64{0},
			},
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			response, err := msgServer.UpdateParams(ctx, &types.UpdateParamsRequest{
				Sender: adminAddr.String(),
				Params: tc.params,
			})
			require.ErrorIs(err, types.ErrValidationMustBeGreaterthanZero)
			require.Nil(response)

			after, err := s.ParamsKeeper().GetParams(ctx)
			require.NoError(err)
			require.Equal(before, after)
		})
	}
}

// TestUpdateGlobalForecasterWhitelistEnabled covers both transitions while
// ensuring that updating only this field leaves every other parameter unchanged.
func (s *MsgServerTestSuite) TestUpdateGlobalForecasterWhitelistEnabled() {
	ctx, msgServer := s.Ctx(), s.EmissionsMsgServer()
	require := s.Require()

	adminPrivateKey := secp256k1.GenPrivKey()
	adminAddr := sdk.AccAddress(adminPrivateKey.PubKey().Address())
	require.NoError(s.WhitelistsKeeper().AddWhitelistAdmin(ctx, adminAddr.String()))

	before, err := s.ParamsKeeper().GetParams(ctx)
	require.NoError(err)
	require.True(before.GlobalForecasterWhitelistEnabled)

	for _, want := range []bool{false, true} {
		_, err = msgServer.UpdateParams(ctx, &types.UpdateParamsRequest{
			Sender: adminAddr.String(),
			Params: &types.OptionalParams{ //nolint:exhaustruct_v5
				GlobalForecasterWhitelistEnabled: []bool{want},
			},
		})
		require.NoError(err)

		after, err := s.ParamsKeeper().GetParams(ctx)
		require.NoError(err)
		expected := before
		expected.GlobalForecasterWhitelistEnabled = want
		require.Equal(expected, after)
	}
}

func (s *MsgServerTestSuite) TestUpdateParamsRejectsZeroMaxActiveTopicsPerBlock() {
	ctx, msgServer := s.Ctx(), s.EmissionsMsgServer()
	require := s.Require()

	adminPrivateKey := secp256k1.GenPrivKey()
	adminAddr := sdk.AccAddress(adminPrivateKey.PubKey().Address())
	require.NoError(s.WhitelistsKeeper().AddWhitelistAdmin(ctx, adminAddr.String()))

	before, err := s.ParamsKeeper().GetParams(ctx)
	require.NoError(err)

	response, err := msgServer.UpdateParams(ctx, &types.UpdateParamsRequest{
		Sender: adminAddr.String(),
		Params: &types.OptionalParams{ //nolint:exhaustruct
			MaxActiveTopicsPerBlock: []uint64{0},
		},
	})
	require.ErrorIs(err, types.ErrValidationMustBeGreaterthanZero)
	require.Nil(response)

	after, err := s.ParamsKeeper().GetParams(ctx)
	require.NoError(err)
	require.Equal(before, after)
}

// TestUpdateMinTopInferersToReward covers updating only the floor: it changes and
// the ceiling is left untouched. Zero is accepted, meaning no floor.
func (s *MsgServerTestSuite) TestUpdateMinTopInferersToReward() {
	ctx, msgServer := s.Ctx(), s.EmissionsMsgServer()
	require := s.Require()

	adminPrivateKey := secp256k1.GenPrivKey()
	adminAddr := sdk.AccAddress(adminPrivateKey.PubKey().Address())
	require.NoError(s.WhitelistsKeeper().AddWhitelistAdmin(ctx, adminAddr.String()))

	before, err := s.ParamsKeeper().GetParams(ctx)
	require.NoError(err)

	for _, want := range []uint64{5, 0} {
		_, err = msgServer.UpdateParams(ctx, &types.UpdateParamsRequest{
			Sender: adminAddr.String(),
			Params: &types.OptionalParams{ //nolint:exhaustruct_v5
				MinTopInferersToReward: []uint64{want},
			},
		})
		require.NoError(err)

		after, err := s.ParamsKeeper().GetParams(ctx)
		require.NoError(err)
		require.Equal(want, after.MinTopInferersToReward)
		require.Equal(before.MaxTopInferersToReward, after.MaxTopInferersToReward)
	}
}

func (s *MsgServerTestSuite) TestUpdateMaxCanonicalLabelByteLength() {
	ctx, msgServer := s.Ctx(), s.EmissionsMsgServer()
	require := s.Require()

	adminPrivateKey := secp256k1.GenPrivKey()
	adminAddr := sdk.AccAddress(adminPrivateKey.PubKey().Address())

	err := s.WhitelistsKeeper().AddWhitelistAdmin(ctx, adminAddr.String())
	require.NoError(err)

	before, err := s.ParamsKeeper().GetParams(ctx)
	require.NoError(err)
	require.Equal(types.DefaultParams().MaxCanonicalLabelByteLength, before.MaxCanonicalLabelByteLength)

	cases := []struct {
		name    string
		params  *types.OptionalParams
		wantErr bool
		apply   func(preUpdate types.Params) uint64
	}{
		{
			name: "valid update",
			params: &types.OptionalParams{ //nolint:exhaustruct_v5
				MaxCanonicalLabelByteLength: []uint64{32},
			},
			wantErr: false,
			apply:   func(types.Params) uint64 { return 32 },
		},
		{
			name: "empty repeated leaves value unchanged",
			params: &types.OptionalParams{ //nolint:exhaustruct_v5
				Version: []string{"proto-01-no-op"},
			},
			wantErr: false,
			apply: func(preUpdate types.Params) uint64 {
				return preUpdate.MaxCanonicalLabelByteLength
			},
		},
		{
			name: "zero rejected",
			params: &types.OptionalParams{ //nolint:exhaustruct_v5
				MaxCanonicalLabelByteLength: []uint64{0},
			},
			wantErr: true,
			apply: func(preUpdate types.Params) uint64 {
				return preUpdate.MaxCanonicalLabelByteLength
			},
		},
		{
			name: "above max rejected",
			params: &types.OptionalParams{ //nolint:exhaustruct_v5
				MaxCanonicalLabelByteLength: []uint64{types.MaxMaxCanonicalLabelByteLength + 1},
			},
			wantErr: true,
			apply: func(preUpdate types.Params) uint64 {
				return preUpdate.MaxCanonicalLabelByteLength
			},
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			preUpdate, err := s.ParamsKeeper().GetParams(ctx)
			require.NoError(err)
			wantStored := tc.apply(preUpdate)

			response, err := msgServer.UpdateParams(ctx, &types.UpdateParamsRequest{
				Sender: adminAddr.String(),
				Params: tc.params,
			})
			if tc.wantErr {
				require.Error(err)
				require.Nil(response)
			} else {
				require.NoError(err)
				require.NotNil(response)
			}

			got, err := s.ParamsKeeper().GetParams(ctx)
			require.NoError(err)
			require.Equal(wantStored, got.MaxCanonicalLabelByteLength)
		})
	}
}

func (s *MsgServerTestSuite) TestUpdateParamsNonWhitelistedUser() {
	ctx, msgServer := s.Ctx(), s.EmissionsMsgServer()
	require := s.Require()

	// Setup a non-whitelisted sender address
	nonAdminPrivateKey := secp256k1.GenPrivKey()
	nonAdminAddr := sdk.AccAddress(nonAdminPrivateKey.PubKey().Address())

	// Define new parameters to update
	newParams := &types.OptionalParams{ //nolint:exhaustruct_v5
		Version: []string{"2.0"}, // example of changing the version
		// don't update the other params
	}

	// Creating the UpdateParamsRequest message with a non-whitelisted user
	updateMsg := &types.UpdateParamsRequest{
		Sender: nonAdminAddr.String(),
		Params: newParams,
	}

	// Attempt to call UpdateParams with a non-whitelisted sender
	response, err := msgServer.UpdateParams(ctx, updateMsg)

	// Expect an error since the sender is not whitelisted
	require.Nil(response, "Response should be nil when access is denied")
	require.ErrorIs(err, types.ErrNotPermittedToUpdateParams, "Expected an error for non-whitelisted sender")
}
