package fuzzcommon

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	alloraMath "github.com/allora-network/allora-chain/math"
	emissionstypes "github.com/allora-network/allora-chain/x/emissions/types"
)

func TestTopicCreationResolveEmptyIsRegression(t *testing.T) {
	got, err := (TopicCreation{}).Resolve()
	require.NoError(t, err)
	want := DefaultRegressionTopic()
	require.Equal(t, want.TopicType, got.TopicType)
	require.Equal(t, want.OutputArity, got.OutputArity)
	require.False(t, got.RequireUnity)
	require.True(t, got.AllowNegative)
	require.True(t, got.LabelCaseSensitive)
	require.Equal(t, "mse", got.LossMethod)
	require.Empty(t, got.LabelWhitelist)
	require.Equal(t, emissionstypes.DefaultMaxLabelsPerSubmission, got.MaxLabelsPerSubmission)
}

func TestTopicCreationResolveTripleBarrier(t *testing.T) {
	got, err := (TopicCreation{
		TopicType:              "classification",
		OutputArity:            "multi",
		RequireUnity:           true,
		UnityTolerance:         "0.01",
		MaxLabelsPerSubmission: 3,
		LabelWhitelist:         TripleBarrierLabels(),
		LabelDefaultValue:      "0",
		LabelCaseSensitive:     true,
		AllowNegative:          false,
		LossMethod:             "mse",
	}).Resolve()
	require.NoError(t, err)
	require.Equal(t, emissionstypes.TopicType_TOPIC_TYPE_CLASSIFICATION, got.TopicType)
	require.Equal(t, emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_MULTI, got.OutputArity)
	require.True(t, got.RequireUnity)
	require.False(t, got.AllowNegative)
	require.Equal(t, TripleBarrierLabels(), got.LabelWhitelist)
	require.Equal(t, uint64(3), got.MaxLabelsPerSubmission)
	require.True(t, got.LabelDefaultValue.IsZero())
	tolerance, err := alloraMath.NewDecFromString("0.01")
	require.NoError(t, err)
	require.True(t, got.UnityTolerance.Equal(tolerance))
}

func TestTopicCreationResolveRejectsSingleArityForeignWhitelist(t *testing.T) {
	_, err := (TopicCreation{
		TopicType:      "classification",
		OutputArity:    "single",
		LabelWhitelist: TripleBarrierLabels(),
	}).Resolve()
	require.Error(t, err)
}

func TestUnitySharesSumToOne(t *testing.T) {
	shares, err := UnityShares(len(TripleBarrierLabels()))
	require.NoError(t, err)
	require.Len(t, shares, 3)
	sum := alloraMath.ZeroDec()
	for _, share := range shares {
		sum, err = sum.Add(share)
		require.NoError(t, err)
	}
	require.True(t, sum.Equal(alloraMath.OneDec()), "shares sum to %s", sum.String())
}

func TestTripleBarrierExampleConfigResolves(t *testing.T) {
	raw, err := os.ReadFile("../.config.triple-barrier.json.example")
	require.NoError(t, err)
	var cfg FuzzConfigJson
	require.NoError(t, json.Unmarshal(raw, &cfg))
	got, err := cfg.TopicCreation.Resolve()
	require.NoError(t, err)
	require.Equal(t, emissionstypes.TopicType_TOPIC_TYPE_CLASSIFICATION, got.TopicType)
	require.Equal(t, emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_MULTI, got.OutputArity)
	require.Equal(t, TripleBarrierLabels(), got.LabelWhitelist)
	weightSum, ok := IterateAndCheckSum(cfg.TransitionWeights)
	require.True(t, ok, "transition weights sum to %d", weightSum)
}
