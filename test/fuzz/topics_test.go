package fuzz_test

import (
	"context"
	"fmt"

	cosmossdk_io_math "cosmossdk.io/math"

	alloraMath "github.com/allora-network/allora-chain/math"
	testcommon "github.com/allora-network/allora-chain/test/common"
	fuzzcommon "github.com/allora-network/allora-chain/test/fuzz/common"
	emissionstypes "github.com/allora-network/allora-chain/x/emissions/types"
)

// Use actor to create a new topic
func createTopic(
	m *testcommon.TestConfig,
	actor Actor,
	_ Actor,
	_ *cosmossdk_io_math.Int,
	_ uint64,
	data *SimulationData,
	iteration int,
) (success bool) {
	iterLog(m.T, iteration, actor, "creating new topic")
	ctx := context.Background()
	paramsResp, err := m.Client.QueryEmissions().GetParams(ctx, &emissionstypes.GetParamsRequest{})
	failIfOnErr(m.T, data.failOnErr, err)
	if err != nil {
		iterFailLog(m.T, iteration, actor, "failed to create topic", "get params error", err)
		return false
	}

	spec := data.topicCreation
	if spec.TopicType == emissionstypes.TopicType_TOPIC_TYPE_UNSPECIFIED {
		spec = fuzzcommon.DefaultRegressionTopic()
	}
	createTopicRequest := &emissionstypes.CreateNewTopicRequest{
		MaxTopInferersToReward:    paramsResp.Params.MaxTopInferersToReward,
		Creator:                   actor.addr,
		Metadata:                  fmt.Sprintf("Created topic iteration %d", iteration),
		LossMethod:                spec.LossMethod,
		EpochLength:               data.epochLength,
		GroundTruthLag:            data.epochLength,
		PNorm:                     alloraMath.NewDecFromInt64(3),
		AlphaRegret:               alloraMath.MustNewDecFromString("0.1"),
		AllowNegative:             spec.AllowNegative,
		Epsilon:                   alloraMath.MustNewDecFromString("0.01"),
		WorkerSubmissionWindow:    10,
		MeritSortitionAlpha:       alloraMath.MustNewDecFromString("0.1"),
		ActiveInfererQuantile:     alloraMath.MustNewDecFromString("0.05"),
		ActiveForecasterQuantile:  alloraMath.MustNewDecFromString("0.05"),
		ActiveReputerQuantile:     alloraMath.MustNewDecFromString("0.05"),
		EnableWorkerWhitelist:     true,
		EnableReputerWhitelist:    true,
		EnableForecasterWhitelist: true,
		CNorm:                     alloraMath.MustNewDecFromString("0.75"),
		TopicType:                 spec.TopicType,
		OutputArity:               spec.OutputArity,
		RequireUnity:              spec.RequireUnity,
		UnityTolerance:            spec.UnityTolerance,
		MaxLabelsPerSubmission:    spec.MaxLabelsPerSubmission,
		LabelWhitelist:            spec.LabelWhitelist,
		LabelDefaultValue:         spec.LabelDefaultValue,
		LabelCaseSensitive:        spec.LabelCaseSensitive,
	}

	txResp, err := m.Client.BroadcastTx(ctx, actor.acc, createTopicRequest)
	failIfOnErr(m.T, data.failOnErr, err)
	if err != nil {
		iterFailLog(m.T, iteration, actor, "failed to create topic", "tx broadcast error", err)
		return false
	}

	_, err = m.Client.WaitForTx(ctx, txResp.TxHash)
	failIfOnErr(m.T, data.failOnErr, err)
	if err != nil {
		iterFailLog(m.T, iteration, actor, "failed to create topic", "tx wait error", err)
		return false
	}

	var createTopicResponse emissionstypes.CreateNewTopicResponse
	err = txResp.Decode(&createTopicResponse)
	failIfOnErr(m.T, data.failOnErr, err)
	if err != nil {
		iterFailLog(m.T, iteration, actor, "failed to create topic", "tx decode error", err)
		return false
	}

	data.counts.incrementCreateTopicCount()
	data.setTopicCreator(createTopicResponse.TopicId, actor)
	data.enableTopicWorkersWhitelist(createTopicResponse.TopicId)
	data.enableTopicReputersWhitelist(createTopicResponse.TopicId)
	data.enableTopicForecastersWhitelist(createTopicResponse.TopicId)
	iterSuccessLog(m.T, iteration, actor, "created topic", createTopicResponse.TopicId,
		"type", spec.TopicType.String(), "arity", spec.OutputArity.String(), "labels", spec.LabelWhitelist)
	return true
}

// use actor to fund topic, picked randomly
func fundTopic(
	m *testcommon.TestConfig,
	actor Actor,
	_ Actor,
	amount *cosmossdk_io_math.Int,
	topicId uint64,
	data *SimulationData,
	iteration int,
) (success bool) {
	iterLog(m.T, iteration, actor, "funding topic in amount", amount)
	fundTopicRequest := &emissionstypes.FundTopicRequest{
		Sender:  actor.addr,
		TopicId: topicId,
		Amount:  *amount,
	}

	ctx := context.Background()
	txResp, err := m.Client.BroadcastTx(ctx, actor.acc, fundTopicRequest)
	failIfOnErr(m.T, data.failOnErr, err)
	if err != nil {
		iterFailLog(m.T, iteration, actor, "failed to fund topic", topicId, "tx broadcast error", err)
		return false
	}

	_, err = m.Client.WaitForTx(ctx, txResp.TxHash)
	failIfOnErr(m.T, data.failOnErr, err)
	if err != nil {
		iterFailLog(m.T, iteration, actor, "failed to fund topic", topicId, "tx wait error", err)
		return false
	}

	data.counts.incrementFundTopicCount()
	iterSuccessLog(m.T, iteration, actor, " funded topic ", topicId)
	return true
}
