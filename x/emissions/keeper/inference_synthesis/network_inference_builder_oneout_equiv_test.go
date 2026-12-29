package inferencesynthesis_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"cosmossdk.io/log"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

	alloraMath "github.com/allora-network/allora-chain/math"
	emissionskeeper "github.com/allora-network/allora-chain/x/emissions/keeper"
	inferencesynthesis "github.com/allora-network/allora-chain/x/emissions/keeper/inference_synthesis"
	emissionstypes "github.com/allora-network/allora-chain/x/emissions/types"
)

// getOneOutInfererForecastImpliedInferencesReference is the pre-optimization
// implementation of GetOneOutInfererForecastImpliedInferences, retained here so the
// equivalence tests can assert the optimized production implementation returns
// identical output. It recomputes the full forecast-implied pipeline for every
// (forecaster, withheld inferer) pair; treat any change to it as a change to the
// equivalence claim itself.
func getOneOutInfererForecastImpliedInferencesReference(
	args inferencesynthesis.GetOneOutInfererForecastImpliedInferencesArgs,
) ([]*emissionstypes.OneOutInfererForecasterValue, error) {
	oneOutInfererForecastImpliedValues := make([]*emissionstypes.OneOutInfererForecasterValue, 0)

	// If NetworkCombinedLoss is nil, return empty slice immediately
	if args.NetworkCombinedLoss == nil {
		args.Logger.Debug("NetworkCombinedLoss is nil, returning empty one-out inferer forecast implied values", "topicId", args.TopicId)
		return oneOutInfererForecastImpliedValues, nil
	}

	// Only process if we have both inferers and forecasters
	if len(args.Inferers) <= 1 || len(args.Forecasters) == 0 {
		return oneOutInfererForecastImpliedValues, nil
	}

	if args.LabelRegistry == nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "GetOneOutInfererForecastImpliedInferences: LabelRegistry is nil")
	}

	// Organize by forecaster first, then by withheld inferer
	for _, forecaster := range args.Forecasters {
		// Get this forecaster's forecast and filter out the withheld inferer
		forecast, ok := args.ForecasterToForecast[forecaster]
		if !ok {
			continue
		}

		for _, withheldInferer := range args.Inferers {
			// Filter out the inferer we want to withhold
			filteredInferers := make([]string, 0, len(args.Inferers)-1)
			filteredInfererToInference := make(map[string]*emissionstypes.Inference, len(args.InfererToInference)-1)
			filteredInfererToRegret := make(map[string]*alloraMath.Dec, len(args.InfererToRegret)-1)

			for _, inferer := range args.Inferers {
				if inferer != withheldInferer {
					filteredInferers = append(filteredInferers, inferer)
					if inference, ok := args.InfererToInference[inferer]; ok {
						filteredInfererToInference[inferer] = inference
					}
					if regret, ok := args.InfererToRegret[inferer]; ok {
						filteredInfererToRegret[inferer] = regret
					}
				}
			}

			filteredForecastElements := make([]*emissionstypes.ForecastElement, 0)
			for _, element := range forecast.ForecastElements {
				if element.Inferer != withheldInferer {
					filteredForecastElements = append(filteredForecastElements, element)
				}
			}

			if len(filteredForecastElements) == 0 {
				continue
			}

			filteredForecast := &emissionstypes.Forecast{
				TopicId:          forecast.TopicId,
				BlockHeight:      forecast.BlockHeight,
				Forecaster:       forecaster,
				ForecastElements: filteredForecastElements,
				ExtraData:        forecast.ExtraData,
			}

			// Create filtered maps with just this forecaster
			filteredForecasters := []string{forecaster}
			filteredForecasterToForecast := map[string]*emissionstypes.Forecast{
				forecaster: filteredForecast,
			}
			filteredForecasterToRegret := map[string]*alloraMath.Dec{}
			if regret, ok := args.ForecasterToRegret[forecaster]; ok {
				filteredForecasterToRegret[forecaster] = regret
			}

			// Calculate forecast-implied inference with the filtered data
			forecastImpliedInferences, calcErr := inferencesynthesis.CalcForecastImpliedInferences(
				inferencesynthesis.CalcForecastImpliedInferencesArgs{
					Logger:                 args.Logger,
					TopicId:                args.TopicId,
					TopicArity:             args.TopicArity,
					AllInferersAreNew:      args.AllInferersAreNew,
					Inferers:               filteredInferers,
					InfererToInference:     filteredInfererToInference,
					InfererToRegret:        filteredInfererToRegret,
					Forecasters:            filteredForecasters,
					ForecasterToForecast:   filteredForecasterToForecast,
					ForecasterToRegret:     filteredForecasterToRegret,
					NetworkCombinedLoss:    args.NetworkCombinedLoss,
					EpsilonTopic:           args.EpsilonTopic,
					PNorm:                  args.PNorm,
					CNorm:                  args.CNorm,
					RegretScalePlusEpsilon: args.RegretScalePlusEpsilon,
					LabelRegistry:          args.LabelRegistry,
					NumLabels:              args.NumLabels,
					LabelDefaultValue:      args.LabelDefaultValue,
				},
			)
			if calcErr != nil {
				args.Logger.Warn("Error calculating forecast implied inference for:", "forecaster", forecaster, "withheldInferer", withheldInferer, "error", calcErr)
				continue
			}

			// Extract the implied inference for this forecaster
			forecastImpliedInference, ok := forecastImpliedInferences[forecaster]
			if !ok {
				continue
			}

			// Add to our results
			oneOutInfererValues, err := emissionstypes.ConvertInferenceValuesToLabeledValues(forecastImpliedInference.Values, args.LabelRegistry)
			if err != nil {
				return nil, errorsmod.Wrap(err, "failed to convert forecast implied inference values")
			}

			oneOutInfererForecastImpliedValues = append(
				oneOutInfererForecastImpliedValues,
				&emissionstypes.OneOutInfererForecasterValue{
					Forecaster:        forecaster,
					WithheldInferer:   withheldInferer,
					CombinedInference: oneOutInfererValues,
				},
			)
		}
	}

	return oneOutInfererForecastImpliedValues, nil
}

// requireEqualOneOutForecasterValues asserts the two outputs are identical: same
// length, same (forecaster, withheld inferer) ordering, and per label both
// Dec-equal and byte-identical decimal strings. Consensus hashes serialized state,
// and two decimals can compare Equal yet render with different exponents when the
// arithmetic path differed, so equality alone is not the real invariant.
func requireEqualOneOutForecasterValues(
	t *testing.T,
	expected, actual []*emissionstypes.OneOutInfererForecasterValue,
) {
	t.Helper()
	require.Equal(t, len(expected), len(actual), "output length mismatch")
	for i := range expected {
		require.Equal(t, expected[i].Forecaster, actual[i].Forecaster,
			"forecaster mismatch at output index %d", i)
		require.Equal(t, expected[i].WithheldInferer, actual[i].WithheldInferer,
			"withheld inferer mismatch at output index %d", i)
		expectedValues := expected[i].GetCombinedInference()
		actualValues := actual[i].GetCombinedInference()
		require.Equal(t, len(expectedValues), len(actualValues),
			"combined inference length mismatch at output index %d", i)
		for j := range expectedValues {
			require.Equal(t, expectedValues[j].LabelId, actualValues[j].LabelId,
				"label id mismatch at output index %d label %d", i, j)
			require.Equal(t, expectedValues[j].LabelName, actualValues[j].LabelName,
				"label name mismatch at output index %d label %d", i, j)
			require.True(t, expectedValues[j].Value.Equal(actualValues[j].Value),
				"value mismatch at output index %d label %d: expected %s, got %s",
				i, j, expectedValues[j].Value.String(), actualValues[j].Value.String())
			require.Equal(t, expectedValues[j].Value.String(), actualValues[j].Value.String(),
				"serialized value mismatch at output index %d label %d", i, j)
		}
	}
}

// oneOutArgsSpec describes a fully keeper-independent input set for
// GetOneOutInfererForecastImpliedInferences. Cases start from defaultOneOutArgsSpec
// and override only the fields they exercise.
type oneOutArgsSpec struct {
	inferers               []string
	infererValues          map[string][]string // inferer -> label values; missing key = no inference
	infererRegrets         map[string]string   // nil = no regrets at all
	allInferersAreNew      bool
	forecasters            []string
	forecasts              map[string][][2]string // forecaster -> (inferer, forecasted loss) elements
	forecasterRegrets      map[string]string
	networkCombinedLoss    *alloraMath.Dec
	regretScalePlusEpsilon *alloraMath.Dec // nil = zero (MAD-derived scale)
	pNorm                  *alloraMath.Dec // nil = 2
	cNorm                  *alloraMath.Dec // nil = 0.75
	nilLabelRegistry       bool
	numLabels              int
}

// emptyOneOutArgsSpec returns a spec with every input absent and a single label.
// Tests that construct every input themselves, such as the randomized equivalence
// test, start from it so they inherit no fixture values.
func emptyOneOutArgsSpec() oneOutArgsSpec {
	return oneOutArgsSpec{
		inferers:               nil,
		infererValues:          nil,
		infererRegrets:         nil,
		allInferersAreNew:      false,
		forecasters:            nil,
		forecasts:              nil,
		forecasterRegrets:      nil,
		networkCombinedLoss:    nil,
		regretScalePlusEpsilon: nil,
		pNorm:                  nil,
		cNorm:                  nil,
		nilLabelRegistry:       false,
		numLabels:              1,
	}
}

// defaultOneOutArgsSpec returns a freshly allocated single-label sparse baseline:
// four inferers with inferences and regrets, and two forecasters each forecasting
// two of them, so every forecaster has at least two non-participating inferers.
// Table cases override only the fields their scenario changes.
func defaultOneOutArgsSpec() oneOutArgsSpec {
	inferers := []string{"inferer0", "inferer1", "inferer2", "inferer3"}
	forecasters := []string{"forecaster0", "forecaster1"}

	spec := emptyOneOutArgsSpec()
	spec.inferers = inferers
	spec.infererValues = uniformInfererValues(inferers, 1, 100)
	spec.infererRegrets = uniformInfererRegrets(inferers, "0.1")
	spec.forecasters = forecasters
	spec.forecasts = spreadForecast(forecasters, inferers, 2)
	spec.forecasterRegrets = map[string]string{}
	spec.networkCombinedLoss = decPtr("100")
	return spec
}

func buildOneOutArgsFromSpec(spec oneOutArgsSpec) inferencesynthesis.GetOneOutInfererForecastImpliedInferencesArgs {
	infererToInference := make(map[string]*emissionstypes.Inference, len(spec.infererValues))
	for inferer, values := range spec.infererValues {
		decValues := make([]alloraMath.Dec, len(values))
		for i, v := range values {
			decValues[i] = alloraMath.MustNewDecFromString(v)
		}
		infererToInference[inferer] = &emissionstypes.Inference{
			TopicId:     1,
			BlockHeight: 100,
			Inferer:     inferer,
			ExtraData:   nil,
			Proof:       "",
			Values:      decValues,
		}
	}

	infererToRegret := make(map[string]*alloraMath.Dec, len(spec.infererRegrets))
	for inferer, regret := range spec.infererRegrets {
		r := alloraMath.MustNewDecFromString(regret)
		infererToRegret[inferer] = &r
	}

	forecasterToForecast := make(map[string]*emissionstypes.Forecast, len(spec.forecasts))
	for forecaster, elements := range spec.forecasts {
		forecastElements := make([]*emissionstypes.ForecastElement, 0, len(elements))
		for _, element := range elements {
			forecastElements = append(forecastElements, &emissionstypes.ForecastElement{
				Inferer: element[0],
				Value:   alloraMath.MustNewDecFromString(element[1]),
			})
		}
		forecasterToForecast[forecaster] = &emissionstypes.Forecast{
			TopicId:          1,
			BlockHeight:      100,
			Forecaster:       forecaster,
			ForecastElements: forecastElements,
			ExtraData:        nil,
		}
	}

	forecasterToRegret := make(map[string]*alloraMath.Dec, len(spec.forecasterRegrets))
	for forecaster, regret := range spec.forecasterRegrets {
		r := alloraMath.MustNewDecFromString(regret)
		forecasterToRegret[forecaster] = &r
	}

	arity := emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_SINGLE
	if spec.numLabels > 1 {
		arity = emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_MULTI
	}

	var labelRegistry *emissionstypes.EpochLabelRegistry
	if !spec.nilLabelRegistry {
		labels := make([]*emissionstypes.TopicLabel, spec.numLabels)
		for l := 0; l < spec.numLabels; l++ {
			//nolint:gosec // label ids are tiny sequential indexes, far below the uint32 range
			labels[l] = &emissionstypes.TopicLabel{Id: uint32(l + 1), Name: fmt.Sprintf("label%d", l)}
		}
		labelRegistry = &emissionstypes.EpochLabelRegistry{TopicId: 1, EpochId: 1, Labels: labels}
	}

	regretScalePlusEpsilon := alloraMath.ZeroDec()
	if spec.regretScalePlusEpsilon != nil {
		regretScalePlusEpsilon = *spec.regretScalePlusEpsilon
	}
	pNorm := alloraMath.MustNewDecFromString("2")
	if spec.pNorm != nil {
		pNorm = *spec.pNorm
	}
	cNorm := alloraMath.MustNewDecFromString("0.75")
	if spec.cNorm != nil {
		cNorm = *spec.cNorm
	}

	return inferencesynthesis.GetOneOutInfererForecastImpliedInferencesArgs{
		// Ctx and K are never read by the function under test.
		Ctx:                    sdk.Context{},
		K:                      emissionskeeper.Keeper{},
		Logger:                 log.NewNopLogger(),
		TopicId:                1,
		TopicArity:             arity,
		Inferers:               spec.inferers,
		InfererToInference:     infererToInference,
		InfererToRegret:        infererToRegret,
		AllInferersAreNew:      spec.allInferersAreNew,
		Forecasters:            spec.forecasters,
		ForecasterToForecast:   forecasterToForecast,
		ForecasterToRegret:     forecasterToRegret,
		NetworkCombinedLoss:    spec.networkCombinedLoss,
		EpsilonTopic:           alloraMath.MustNewDecFromString("0.0001"),
		PNorm:                  pNorm,
		CNorm:                  cNorm,
		RegretScalePlusEpsilon: regretScalePlusEpsilon,
		LabelRegistry:          labelRegistry,
		NumLabels:              spec.numLabels,
		LabelDefaultValue:      alloraMath.ZeroDec(),
	}
}

// uniformInfererValues gives every inferer numLabels values around the given base.
func uniformInfererValues(inferers []string, numLabels, base int) map[string][]string {
	out := make(map[string][]string, len(inferers))
	for i, inferer := range inferers {
		values := make([]string, numLabels)
		for l := 0; l < numLabels; l++ {
			values[l] = fmt.Sprintf("%d", base+10*i+l)
		}
		out[inferer] = values
	}
	return out
}

func uniformInfererRegrets(inferers []string, regret string) map[string]string {
	out := make(map[string]string, len(inferers))
	for _, inferer := range inferers {
		out[inferer] = regret
	}
	return out
}

// spreadForecast assigns each forecaster the first forecastSize inferers, offset by
// the forecaster index so forecasters do not all cover the same subset.
func spreadForecast(forecasters, inferers []string, forecastSize int) map[string][][2]string {
	out := make(map[string][][2]string, len(forecasters))
	for f, forecaster := range forecasters {
		elements := make([][2]string, 0, forecastSize)
		for i := 0; i < forecastSize; i++ {
			inferer := inferers[(f+i)%len(inferers)]
			elements = append(elements, [2]string{inferer, fmt.Sprintf("%d", 10+i)})
		}
		out[forecaster] = elements
	}
	return out
}

// constantLossForecast mirrors spreadForecast but gives every element the same
// forecasted loss, so the derived inferer regrets (NetworkCombinedLoss - loss)
// can be driven to an exact value when the loss equals NetworkCombinedLoss.
func constantLossForecast(forecasters, inferers []string, forecastSize int, loss string) map[string][][2]string {
	out := make(map[string][][2]string, len(forecasters))
	for f, forecaster := range forecasters {
		elements := make([][2]string, 0, forecastSize)
		for i := 0; i < forecastSize; i++ {
			inferer := inferers[(f+i)%len(inferers)]
			elements = append(elements, [2]string{inferer, loss})
		}
		out[forecaster] = elements
	}
	return out
}

// oneOutPairWarningMsg is the warning both implementations log when the
// forecast-implied pipeline fails for a (forecaster, withheld inferer) pair.
const oneOutPairWarningMsg = "Error calculating forecast implied inference for:"

// oneOutPairWarning is one captured per-pair failure warning.
type oneOutPairWarning struct {
	msg             string
	forecaster      string
	withheldInferer string
	errText         string
}

// pairWarningCapturingLogger records every per-pair failure warning, in order, so
// tests can assert the optimized implementation warns for exactly the same pairs,
// in the same order and with the same error, as the reference implementation.
type pairWarningCapturingLogger struct {
	log.Logger
	warnings *[]oneOutPairWarning
}

func (l pairWarningCapturingLogger) Warn(msg string, keyVals ...interface{}) {
	if msg == oneOutPairWarningMsg {
		var forecaster, withheldInferer, errText string
		for i := 0; i+1 < len(keyVals); i += 2 {
			switch keyVals[i] {
			case "forecaster":
				forecaster = fmt.Sprint(keyVals[i+1])
			case "withheldInferer":
				withheldInferer = fmt.Sprint(keyVals[i+1])
			case "error":
				errText = fmt.Sprint(keyVals[i+1])
			}
		}
		*l.warnings = append(*l.warnings, oneOutPairWarning{
			msg:             msg,
			forecaster:      forecaster,
			withheldInferer: withheldInferer,
			errText:         errText,
		})
	}
	l.Logger.Warn(msg, keyVals...)
}

// requireExtremeRegretZeroWeights asserts the fixture's intended condition for
// every forecaster: the derived inferer regrets (NetworkCombinedLoss minus the
// forecasted loss) include both positive and negative values, the regret-informed
// weights over the full inferer set give some forecasted inferer zero weight and
// some nonzero weight, and at least two listed inferers are absent from the
// forecast so the full-set base value is reused for more than one withheld inferer.
// It then checks that every reused base entry equals the reference output.
func requireExtremeRegretZeroWeights(
	t *testing.T,
	args inferencesynthesis.GetOneOutInfererForecastImpliedInferencesArgs,
	expected, actual []*emissionstypes.OneOutInfererForecasterValue,
) {
	t.Helper()
	for _, forecaster := range args.Forecasters {
		forecast := args.ForecasterToForecast[forecaster]
		require.NotNil(t, forecast, "forecaster %s has no forecast", forecaster)

		forecasted := make(map[string]struct{}, len(forecast.ForecastElements))
		derivedRegrets := make(map[string]*alloraMath.Dec, len(forecast.ForecastElements))
		hasPositive, hasNegative := false, false
		for _, element := range forecast.ForecastElements {
			forecasted[element.Inferer] = struct{}{}
			regret, err := (*args.NetworkCombinedLoss).Sub(element.Value)
			require.NoError(t, err)
			hasPositive = hasPositive || regret.Gt(alloraMath.ZeroDec())
			hasNegative = hasNegative || regret.Lt(alloraMath.ZeroDec())
			derivedRegrets[element.Inferer] = &regret
		}
		require.True(t, hasPositive, "forecaster %s: no positive derived regret", forecaster)
		require.True(t, hasNegative, "forecaster %s: no negative derived regret", forecaster)

		weights, err := inferencesynthesis.CalcWeightsGivenWorkers(inferencesynthesis.CalcWeightsGivenWorkersArgs{
			Logger:                 log.NewNopLogger(),
			Inferers:               args.Inferers,
			Forecasters:            []string{forecaster},
			InfererToRegret:        derivedRegrets,
			ForecasterToRegret:     map[string]*alloraMath.Dec{},
			EpsilonTopic:           args.EpsilonTopic,
			PNorm:                  args.PNorm,
			CNorm:                  args.CNorm,
			RegretScalePlusEpsilon: args.RegretScalePlusEpsilon,
		})
		require.NoError(t, err)
		hasZero, hasNonzero := false, false
		for inferer := range forecasted {
			weight, ok := weights.Inferers[inferer]
			require.True(t, ok, "forecaster %s: no weight for %s", forecaster, inferer)
			if weight.IsZero() {
				hasZero = true
			} else {
				hasNonzero = true
			}
		}
		require.True(t, hasZero, "forecaster %s: no forecasted inferer has zero weight", forecaster)
		require.True(t, hasNonzero, "forecaster %s: every forecasted inferer has zero weight", forecaster)

		nonParticipants := make([]string, 0, len(args.Inferers))
		for _, inferer := range args.Inferers {
			if _, ok := forecasted[inferer]; !ok {
				nonParticipants = append(nonParticipants, inferer)
			}
		}
		require.GreaterOrEqual(t, len(nonParticipants), 2,
			"forecaster %s: base value must be reused for at least two withheld inferers", forecaster)

		for _, withheld := range nonParticipants {
			var expectedEntry, actualEntry *emissionstypes.OneOutInfererForecasterValue
			for i := range expected {
				if expected[i].Forecaster == forecaster && expected[i].WithheldInferer == withheld {
					expectedEntry = expected[i]
				}
			}
			for i := range actual {
				if actual[i].Forecaster == forecaster && actual[i].WithheldInferer == withheld {
					actualEntry = actual[i]
				}
			}
			require.NotNil(t, expectedEntry, "forecaster %s withheld %s: no reference entry", forecaster, withheld)
			require.NotNil(t, actualEntry, "forecaster %s withheld %s: no optimized entry", forecaster, withheld)
			requireEqualOneOutForecasterValues(t,
				[]*emissionstypes.OneOutInfererForecasterValue{expectedEntry},
				[]*emissionstypes.OneOutInfererForecasterValue{actualEntry})
		}
	}
}

// oneOutOverflowMagnitude is 10^50001 written as an exact integer (exponent 0).
// Any product of two such values needs an exponent above the decimal exponent
// limit (10^5), so it overflows, while their difference is an exact zero.
var oneOutOverflowMagnitude = "1" + strings.Repeat("0", 50001)

// requireSingleNonParticipantEntry asserts the overflow fixture's intended
// condition: the full-set weight computation fails, yet the reference emits
// exactly one entry, for the withheld non-participant inferer1, and the
// optimized implementation emits the same entry.
func requireSingleNonParticipantEntry(
	t *testing.T,
	args inferencesynthesis.GetOneOutInfererForecastImpliedInferencesArgs,
	expected, actual []*emissionstypes.OneOutInfererForecasterValue,
) {
	t.Helper()
	derivedRegret, err := (*args.NetworkCombinedLoss).Sub(args.ForecasterToForecast["forecaster0"].ForecastElements[0].Value)
	require.NoError(t, err)
	_, err = inferencesynthesis.CalcWeightsGivenWorkers(inferencesynthesis.CalcWeightsGivenWorkersArgs{
		Logger:                 log.NewNopLogger(),
		Inferers:               args.Inferers,
		Forecasters:            []string{"forecaster0"},
		InfererToRegret:        map[string]*alloraMath.Dec{"inferer0": &derivedRegret},
		ForecasterToRegret:     map[string]*alloraMath.Dec{},
		EpsilonTopic:           args.EpsilonTopic,
		PNorm:                  args.PNorm,
		CNorm:                  args.CNorm,
		RegretScalePlusEpsilon: args.RegretScalePlusEpsilon,
	})
	require.Error(t, err, "full-set weights must fail for the fixture to exercise the fallback")
	require.Len(t, expected, 1, "reference must emit one entry")
	require.Equal(t, "inferer1", expected[0].WithheldInferer)
	requireEqualOneOutForecasterValues(t, expected, actual)
}

func TestGetOneOutInfererForecastImpliedInferencesEquivalence(t *testing.T) {
	inferers4 := []string{"inferer0", "inferer1", "inferer2", "inferer3"}
	inferers6 := []string{"inferer0", "inferer1", "inferer2", "inferer3", "inferer4", "inferer5"}
	forecasters2 := []string{"forecaster0", "forecaster1"}
	forecasters3 := []string{"forecaster0", "forecaster1", "forecaster2"}

	cases := []struct {
		name   string
		mutate func(s *oneOutArgsSpec)
		// wantPairWarnings is the number of per-pair failure warnings each
		// implementation must log; both must also log them identically.
		wantPairWarnings int
		// check, when set, runs extra scenario-specific assertions.
		check func(
			t *testing.T,
			args inferencesynthesis.GetOneOutInfererForecastImpliedInferencesArgs,
			expected, actual []*emissionstypes.OneOutInfererForecasterValue,
		)
	}{
		{
			name: "single label sparse forecasts",
			mutate: func(s *oneOutArgsSpec) {
				s.forecasterRegrets = map[string]string{"forecaster0": "0.2", "forecaster1": "0.3"}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "multi label sparse forecasts",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = inferers6
				s.infererValues = uniformInfererValues(inferers6, 3, 200)
				s.infererRegrets = uniformInfererRegrets(inferers6, "0.5")
				s.forecasters = forecasters3
				s.forecasts = spreadForecast(forecasters3, inferers6, 2)
				s.forecasterRegrets = map[string]string{"forecaster0": "0.2"}
				s.networkCombinedLoss = decPtr("500")
				s.numLabels = 3
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "dense forecasts cover every inferer",
			mutate: func(s *oneOutArgsSpec) {
				s.forecasts = spreadForecast(forecasters2, inferers4, len(inferers4))
				s.forecasterRegrets = map[string]string{"forecaster0": "0.2"}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "forecaster forecasting a single inferer",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = inferers4[:3]
				s.infererValues = uniformInfererValues(inferers4[:3], 1, 100)
				s.infererRegrets = uniformInfererRegrets(inferers4[:3], "0.1")
				s.forecasters = forecasters2[:1]
				s.forecasts = spreadForecast(forecasters2[:1], inferers4[:3], 1)
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "forecaster with empty forecast elements",
			mutate: func(s *oneOutArgsSpec) {
				s.forecasts = map[string][][2]string{
					"forecaster0": {},
					"forecaster1": {{"inferer0", "10"}, {"inferer1", "20"}},
				}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "forecaster without a forecast entry",
			mutate: func(s *oneOutArgsSpec) {
				s.forecasts = map[string][][2]string{
					"forecaster1": {{"inferer0", "10"}},
				}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "forecaster forecasting only inferers without inferences",
			mutate: func(s *oneOutArgsSpec) {
				s.forecasters = forecasters2[:1]
				s.forecasts = map[string][][2]string{
					"forecaster0": {{"ghost0", "10"}, {"ghost1", "20"}},
				}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "missing inferer regrets",
			mutate: func(s *oneOutArgsSpec) {
				s.infererRegrets = map[string]string{"inferer0": "0.1"}
				s.forecasts = spreadForecast(forecasters2, inferers4, 3)
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "no inferer regrets at all",
			mutate: func(s *oneOutArgsSpec) {
				s.infererRegrets = nil
				s.forecasts = spreadForecast(forecasters2, inferers4, 3)
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "zero input regrets with nonzero derived regrets",
			mutate: func(s *oneOutArgsSpec) {
				s.infererRegrets = uniformInfererRegrets(inferers4, "0")
				s.forecasterRegrets = map[string]string{"forecaster0": "0", "forecaster1": "0"}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "zero derived regrets from network-loss forecast elements",
			mutate: func(s *oneOutArgsSpec) {
				s.infererRegrets = uniformInfererRegrets(inferers4, "0")
				s.forecasts = constantLossForecast(forecasters2, inferers4, 2, "100")
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "pinned regret scale",
			mutate: func(s *oneOutArgsSpec) {
				s.regretScalePlusEpsilon = decPtr("0.5")
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "all inferers are new uses the median path",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = inferers6
				s.infererValues = uniformInfererValues(inferers6, 1, 100)
				s.infererRegrets = nil
				s.allInferersAreNew = true
				s.forecasters = forecasters3
				s.forecasts = spreadForecast(forecasters3, inferers6, 3)
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "all inferers are new multi label",
			mutate: func(s *oneOutArgsSpec) {
				s.infererValues = uniformInfererValues(inferers4, 2, 100)
				s.infererRegrets = nil
				s.allInferersAreNew = true
				s.forecasts = spreadForecast(forecasters2, inferers4, 3)
				s.numLabels = 2
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "single inferer early return",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = inferers4[:1]
				s.infererValues = uniformInfererValues(inferers4[:1], 1, 100)
				s.infererRegrets = uniformInfererRegrets(inferers4[:1], "0.1")
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "zero forecasters",
			mutate: func(s *oneOutArgsSpec) {
				s.forecasters = []string{}
				s.forecasts = map[string][][2]string{}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "nil network combined loss",
			mutate: func(s *oneOutArgsSpec) {
				s.networkCombinedLoss = nil
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "duplicate forecast elements for one inferer",
			mutate: func(s *oneOutArgsSpec) {
				s.forecasters = forecasters2[:1]
				s.forecasts = map[string][][2]string{
					"forecaster0": {{"inferer0", "10"}, {"inferer0", "15"}, {"inferer2", "20"}},
				}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			// The unlisted inferer has an inference and is forecast alongside one
			// listed inferer, leaving two listed non-participants per forecaster.
			// Both implementations drop inferences of unlisted inferers, so a
			// cached base value that consumed the stranger's inference would differ.
			name: "inference registered for an unlisted inferer",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = inferers4[:3]
				values := uniformInfererValues(inferers4[:3], 1, 100)
				values["stranger"] = []string{"999"}
				s.infererValues = values
				s.infererRegrets = uniformInfererRegrets(inferers4[:3], "0.1")
				s.forecasts = map[string][][2]string{
					"forecaster0": {{"inferer0", "10"}, {"stranger", "20"}},
					"forecaster1": {{"stranger", "15"}, {"inferer1", "25"}},
				}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			// Same inputs on the median path, which takes the median over every
			// forecasted inferer with an inference rather than weighting only listed
			// inferers, so a consumed unlisted inference changes the output directly.
			name: "inference registered for an unlisted inferer on the median path",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = inferers4[:3]
				values := uniformInfererValues(inferers4[:3], 1, 100)
				values["stranger"] = []string{"999"}
				s.infererValues = values
				s.infererRegrets = nil
				s.allInferersAreNew = true
				s.forecasts = map[string][][2]string{
					"forecaster0": {{"inferer0", "10"}, {"stranger", "20"}},
					"forecaster1": {{"stranger", "15"}, {"inferer1", "25"}},
				}
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "inference missing for a listed inferer",
			mutate: func(s *oneOutArgsSpec) {
				values := uniformInfererValues(inferers4, 1, 100)
				delete(values, "inferer1")
				s.infererValues = values
				s.forecasts = spreadForecast(forecasters2, inferers4, 3)
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			// Forecasted losses far below and far above the network loss yield
			// derived regrets of both signs spread over many orders of magnitude,
			// driving the most-regretted inferers to zero weight. Each forecaster
			// leaves at least three inferers out of its forecast, so the full-set
			// base value is reused repeatedly under this dispersion.
			name: "extreme regret spread with zero weights",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = inferers6
				s.infererValues = uniformInfererValues(inferers6, 1, 100)
				s.infererRegrets = uniformInfererRegrets(inferers6, "0.1")
				s.forecasters = forecasters2
				s.forecasts = map[string][][2]string{
					"forecaster0": {{"inferer0", "0.000001"}, {"inferer1", "100000000"}, {"inferer2", "99.5"}},
					"forecaster1": {{"inferer3", "1000000000"}, {"inferer4", "0.5"}, {"inferer5", "0.000001"}},
				}
				s.networkCombinedLoss = decPtr("100")
			},
			wantPairWarnings: 0,
			check:            requireExtremeRegretZeroWeights,
		},
		{
			name: "zero labels makes every pair warn and skip",
			mutate: func(s *oneOutArgsSpec) {
				s.numLabels = 0
			},
			wantPairWarnings: len(forecasters2) * len(inferers4),
			check:            nil,
		},
		{
			name: "duplicate inferer entries in the inferer list",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = []string{"inferer0", "inferer1", "inferer1", "inferer2"}
				s.infererValues = uniformInfererValues(inferers4[:3], 1, 100)
				s.infererRegrets = uniformInfererRegrets(inferers4[:3], "0.1")
				s.forecasters = forecasters2[:1]
				s.forecasts = spreadForecast(forecasters2[:1], inferers4[:3], 2)
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			name: "nil label registry",
			mutate: func(s *oneOutArgsSpec) {
				s.nilLabelRegistry = true
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			// Both forecasted losses exceed the network loss, so every derived
			// regret is strongly negative, and exactly one listed inferer is
			// absent from the forecast: the full-set base value is computed for
			// a single withheld inferer only.
			name: "single non-participant with strongly negative derived regrets",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = inferers4[:3]
				s.infererValues = uniformInfererValues(inferers4[:3], 1, 100)
				s.infererRegrets = uniformInfererRegrets(inferers4[:3], "0.1")
				s.forecasters = forecasters2[:1]
				s.forecasts = map[string][][2]string{
					"forecaster0": {{"inferer0", "112"}, {"inferer1", "112"}},
				}
				s.forecasterRegrets = map[string]string{}
				s.networkCombinedLoss = decPtr("100")
			},
			wantPairWarnings: 0,
			check:            nil,
		},
		{
			// The full-set base value evaluates one weight that the direct
			// per-pair computation never does: the zero-regret weight of the
			// withheld non-participant itself. Here that weight overflows
			// (p_norm * (0 - c_norm) exceeds the decimal exponent range) while
			// the lone participant's weight, with normalized regret equal to
			// c_norm, is exactly 1. The reference emits a value for the withheld
			// non-participant, so the optimized path must fall back to the
			// direct computation instead of warning and skipping the pair.
			name: "single non-participant whose zero-regret weight overflows",
			mutate: func(s *oneOutArgsSpec) {
				s.inferers = inferers4[:2]
				s.infererValues = uniformInfererValues(inferers4[:2], 1, 100)
				s.infererRegrets = uniformInfererRegrets(inferers4[:2], "0.1")
				s.forecasters = forecasters2[:1]
				s.forecasts = map[string][][2]string{
					"forecaster0": {{"inferer0", "0"}},
				}
				s.forecasterRegrets = map[string]string{}
				s.networkCombinedLoss = decPtr(oneOutOverflowMagnitude)
				s.regretScalePlusEpsilon = decPtr("1")
				s.pNorm = decPtr(oneOutOverflowMagnitude)
				s.cNorm = decPtr(oneOutOverflowMagnitude)
			},
			wantPairWarnings: 0,
			check:            requireSingleNonParticipantEntry,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := defaultOneOutArgsSpec()
			tc.mutate(&spec)
			args := buildOneOutArgsFromSpec(spec)

			var expectedWarnings []oneOutPairWarning
			args.Logger = pairWarningCapturingLogger{Logger: log.NewNopLogger(), warnings: &expectedWarnings}
			expected, expectedErr := getOneOutInfererForecastImpliedInferencesReference(args)

			var actualWarnings []oneOutPairWarning
			args.Logger = pairWarningCapturingLogger{Logger: log.NewNopLogger(), warnings: &actualWarnings}
			actual, actualErr := inferencesynthesis.GetOneOutInfererForecastImpliedInferences(args)

			require.Len(t, expectedWarnings, tc.wantPairWarnings, "reference pair warning count")
			require.Equal(t, expectedWarnings, actualWarnings,
				"pair warnings differ in count, order, message, forecaster, withheld inferer, or error")

			require.Equal(t, expectedErr == nil, actualErr == nil,
				"error presence mismatch: reference=%v optimized=%v", expectedErr, actualErr)
			if expectedErr != nil {
				require.Equal(t, expectedErr.Error(), actualErr.Error(), "error message mismatch")
				require.Nil(t, expected)
				require.Nil(t, actual)
				return
			}
			requireEqualOneOutForecasterValues(t, expected, actual)
			if tc.check != nil {
				tc.check(t, args, expected, actual)
			}
		})
	}
}

func TestGetOneOutInfererForecastImpliedInferencesEquivalenceRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20260913)) //nolint:gosec // deterministic test fixtures, not crypto

	for trial := 0; trial < 50; trial++ {
		numLabels := 1 + rng.Intn(4)
		numInferers := 2 + rng.Intn(9)
		numForecasters := 1 + rng.Intn(4)

		inferers := make([]string, numInferers)
		for i := range inferers {
			inferers[i] = fmt.Sprintf("inferer%02d", i)
		}
		forecasters := make([]string, numForecasters)
		for f := range forecasters {
			forecasters[f] = fmt.Sprintf("forecaster%02d", f)
		}

		spec := emptyOneOutArgsSpec()
		spec.numLabels = numLabels

		spec.infererValues = make(map[string][]string, numInferers)
		for i, inferer := range inferers {
			if rng.Intn(10) == 0 {
				// Some listed inferers have no inference.
				continue
			}
			values := make([]string, numLabels)
			for l := 0; l < numLabels; l++ {
				values[l] = fmt.Sprintf("%d.%06d", 1+rng.Intn(1000)+100*i, rng.Intn(1000000))
			}
			spec.infererValues[inferer] = values
		}

		if rng.Intn(4) != 0 {
			spec.infererRegrets = make(map[string]string, numInferers)
			for _, inferer := range inferers {
				switch rng.Intn(5) {
				case 0:
					spec.infererRegrets[inferer] = "0"
				case 1:
					// Missing regret entry.
				default:
					spec.infererRegrets[inferer] = fmt.Sprintf("%d.%06d", rng.Intn(5), rng.Intn(1000000))
				}
			}
		}

		// Forecasted losses span zero to twice the network loss, so derived
		// regrets (network loss minus forecasted loss) take both signs.
		networkLossMicros := int64(100+rng.Intn(900))*1000000 + int64(rng.Intn(1000000))
		spec.networkCombinedLoss = decPtr(formatMicros(networkLossMicros))

		spec.forecasts = make(map[string][][2]string, numForecasters)
		for _, forecaster := range forecasters {
			forecastSize := rng.Intn(numInferers + 1)
			if rng.Intn(6) == 0 {
				forecastSize = numInferers // dense case: every inferer participates
			}
			perm := rng.Perm(numInferers)
			elements := make([][2]string, 0, forecastSize)
			for i := 0; i < forecastSize; i++ {
				elements = append(elements, [2]string{
					inferers[perm[i]],
					formatMicros(rng.Int63n(2*networkLossMicros + 1)),
				})
			}
			spec.forecasts[forecaster] = elements
		}
		if rng.Intn(6) == 0 {
			// A forecaster without any forecast entry.
			delete(spec.forecasts, forecasters[0])
		}

		spec.forecasterRegrets = make(map[string]string, numForecasters)
		for _, forecaster := range forecasters {
			if rng.Intn(2) == 0 {
				spec.forecasterRegrets[forecaster] = fmt.Sprintf("%d.%06d", rng.Intn(3), rng.Intn(1000000))
			}
		}

		spec.inferers = inferers
		spec.forecasters = forecasters
		spec.allInferersAreNew = rng.Intn(4) == 0
		if rng.Intn(3) == 0 {
			spec.regretScalePlusEpsilon = decPtr(fmt.Sprintf("0.%06d", 1+rng.Intn(999999)))
		}

		args := buildOneOutArgsFromSpec(spec)

		var expectedWarnings []oneOutPairWarning
		args.Logger = pairWarningCapturingLogger{Logger: log.NewNopLogger(), warnings: &expectedWarnings}
		expected, expectedErr := getOneOutInfererForecastImpliedInferencesReference(args)

		var actualWarnings []oneOutPairWarning
		args.Logger = pairWarningCapturingLogger{Logger: log.NewNopLogger(), warnings: &actualWarnings}
		actual, actualErr := inferencesynthesis.GetOneOutInfererForecastImpliedInferences(args)

		require.Equal(t, expectedWarnings, actualWarnings,
			"trial %d: pair warnings differ in count, order, message, forecaster, withheld inferer, or error", trial)
		require.Equal(t, expectedErr == nil, actualErr == nil,
			"trial %d: error presence mismatch: reference=%v optimized=%v", trial, expectedErr, actualErr)
		if expectedErr != nil {
			require.Equal(t, expectedErr.Error(), actualErr.Error(), "trial %d: error message mismatch", trial)
			continue
		}
		requireEqualOneOutForecasterValues(t, expected, actual)
	}
}

// formatMicros renders a non-negative amount of millionths as a decimal string
// with exactly six fractional digits.
func formatMicros(micros int64) string {
	return fmt.Sprintf("%d.%06d", micros/1000000, micros%1000000)
}

// calcInvocationCountingLogger counts how many times CalcForecastImpliedInferences is
// entered, which it detects via the debug log line that function emits on entry.
type calcInvocationCountingLogger struct {
	log.Logger
	count *int
}

func (l calcInvocationCountingLogger) Debug(msg string, keyVals ...interface{}) {
	if msg == "Calculating forecast-implied inferences" {
		(*l.count)++
	}
	l.Logger.Debug(msg, keyVals...)
}

// TestGetOneOutInfererForecastImpliedInferencesInvocationCount pins down how many
// times each implementation enters CalcForecastImpliedInferences: the reference
// implementation enters it once per (forecaster, withheld inferer) pair, while the
// optimized implementation enters it once per forecast participant plus at most one
// base computation per forecaster.
func TestGetOneOutInfererForecastImpliedInferencesInvocationCount(t *testing.T) {
	run := func(t *testing.T, args inferencesynthesis.GetOneOutInfererForecastImpliedInferencesArgs) (int, int) {
		t.Helper()
		referenceCount := 0
		args.Logger = calcInvocationCountingLogger{Logger: log.NewNopLogger(), count: &referenceCount}
		expected, err := getOneOutInfererForecastImpliedInferencesReference(args)
		require.NoError(t, err)

		optimizedCount := 0
		args.Logger = calcInvocationCountingLogger{Logger: log.NewNopLogger(), count: &optimizedCount}
		actual, err := inferencesynthesis.GetOneOutInfererForecastImpliedInferences(args)
		require.NoError(t, err)

		requireEqualOneOutForecasterValues(t, expected, actual)
		return referenceCount, optimizedCount
	}

	t.Run("dense: every inferer participates so the base is never computed", func(t *testing.T) {
		args := buildOneOutForecastImpliedArgs(2, 4, 1, 4, 7)
		referenceCount, optimizedCount := run(t, args)
		require.Equal(t, 2*4, referenceCount)
		require.Equal(t, 2*4, optimizedCount)
	})

	t.Run("sparse: one base plus one recompute per forecast participant", func(t *testing.T) {
		args := buildOneOutForecastImpliedArgs(2, 8, 1, 2, 7)
		referenceCount, optimizedCount := run(t, args)
		require.Equal(t, 2*8, referenceCount)
		require.Equal(t, 2*(2+1), optimizedCount)
	})

	t.Run("forecast over inferers without inferences emits no entries", func(t *testing.T) {
		args := buildOneOutForecastImpliedArgs(1, 4, 1, 2, 7)
		// Remove the inferences of the inferers this forecaster forecasted: the
		// withheld inferers still participate (their forecast elements are filtered
		// out per pair) but no forecast element has a matching inference, so the
		// pipeline produces no entry for any pair.
		for _, forecast := range args.ForecasterToForecast {
			for _, element := range forecast.ForecastElements {
				delete(args.InfererToInference, element.Inferer)
			}
		}
		referenceCount, optimizedCount := run(t, args)
		require.Equal(t, 1*4, referenceCount)
		require.Equal(t, 1*(2+1), optimizedCount)
	})
}
