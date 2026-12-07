package fuzzcommon

import (
	"fmt"
	"strings"

	alloraMath "github.com/allora-network/allora-chain/math"
	emissionstypes "github.com/allora-network/allora-chain/x/emissions/types"
)

// TripleBarrierLabels are the three outcomes of the triple-barrier method:
// which barrier a price path touches first.
//
//	upper: the profit-taking barrier
//	lower: the stop-loss barrier
//	vertical: the time barrier expires before either price barrier
func TripleBarrierLabels() []string {
	return []string{"upper", "lower", "vertical"}
}

// TopicCreation is the optional "topicCreation" object in test/fuzz/.config.json.
// An empty object keeps the historical regression topic: single arity, loss mse,
// no label whitelist.
type TopicCreation struct {
	TopicType              string   `json:"topicType"`
	OutputArity            string   `json:"outputArity"`
	RequireUnity           bool     `json:"requireUnity"`
	UnityTolerance         string   `json:"unityTolerance"`
	MaxLabelsPerSubmission uint64   `json:"maxLabelsPerSubmission"`
	LabelWhitelist         []string `json:"labelWhitelist"`
	LabelDefaultValue      string   `json:"labelDefaultValue"`
	LabelCaseSensitive     bool     `json:"labelCaseSensitive"`
	AllowNegative          bool     `json:"allowNegative"`
	LossMethod             string   `json:"lossMethod"`
}

// ResolvedTopicCreation is the topic shape createTopic sends.
type ResolvedTopicCreation struct {
	TopicType              emissionstypes.TopicType
	OutputArity            emissionstypes.TopicOutputArity
	RequireUnity           bool
	UnityTolerance         alloraMath.Dec
	MaxLabelsPerSubmission uint64
	LabelWhitelist         []string
	LabelDefaultValue      alloraMath.Dec
	LabelCaseSensitive     bool
	AllowNegative          bool
	LossMethod             string
}

// DefaultRegressionTopic is the topic shape the fuzzer used before topicCreation existed.
func DefaultRegressionTopic() ResolvedTopicCreation {
	return ResolvedTopicCreation{
		TopicType:              emissionstypes.TopicType_TOPIC_TYPE_REGRESSION,
		OutputArity:            emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_SINGLE,
		RequireUnity:           false,
		UnityTolerance:         alloraMath.Dec{},
		MaxLabelsPerSubmission: emissionstypes.DefaultMaxLabelsPerSubmission,
		LabelWhitelist:         nil,
		LabelDefaultValue:      alloraMath.ZeroDec(),
		LabelCaseSensitive:     true,
		AllowNegative:          true,
		LossMethod:             "mse",
	}
}

// Resolve turns the JSON object into a topic shape the chain will accept.
// A completely empty object resolves to DefaultRegressionTopic.
func (t TopicCreation) Resolve() (ResolvedTopicCreation, error) {
	if t.isZero() {
		return DefaultRegressionTopic(), nil
	}
	if strings.TrimSpace(t.TopicType) == "" {
		return ResolvedTopicCreation{}, fmt.Errorf("topicCreation.topicType is required when other topicCreation fields are set")
	}

	topicType, err := parseTopicType(t.TopicType)
	if err != nil {
		return ResolvedTopicCreation{}, err
	}
	outputArity, err := parseOutputArity(t.OutputArity, topicType)
	if err != nil {
		return ResolvedTopicCreation{}, err
	}

	whitelist := append([]string(nil), t.LabelWhitelist...)
	if outputArity == emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_SINGLE && len(whitelist) > 0 {
		if len(whitelist) != 1 || whitelist[0] != emissionstypes.SingleArityCanonicalLabel {
			return ResolvedTopicCreation{}, fmt.Errorf("single-arity labelWhitelist must be empty or [%q]", emissionstypes.SingleArityCanonicalLabel)
		}
	}

	maxLabels := t.MaxLabelsPerSubmission
	if maxLabels == 0 {
		if len(whitelist) > 0 {
			maxLabels = uint64(len(whitelist))
		} else {
			maxLabels = emissionstypes.DefaultMaxLabelsPerSubmission
		}
	}

	labelDefault := alloraMath.ZeroDec()
	if strings.TrimSpace(t.LabelDefaultValue) != "" {
		labelDefault, err = alloraMath.NewDecFromString(t.LabelDefaultValue)
		if err != nil {
			return ResolvedTopicCreation{}, fmt.Errorf("topicCreation.labelDefaultValue: %w", err)
		}
	}

	unityTolerance := alloraMath.Dec{}
	if t.RequireUnity {
		tolerance := t.UnityTolerance
		if strings.TrimSpace(tolerance) == "" {
			tolerance = "0.01"
		}
		unityTolerance, err = alloraMath.NewDecFromString(tolerance)
		if err != nil {
			return ResolvedTopicCreation{}, fmt.Errorf("topicCreation.unityTolerance: %w", err)
		}
	}

	lossMethod := t.LossMethod
	if strings.TrimSpace(lossMethod) == "" {
		lossMethod = "mse"
	}

	resolved := ResolvedTopicCreation{
		TopicType:              topicType,
		OutputArity:            outputArity,
		RequireUnity:           t.RequireUnity,
		UnityTolerance:         unityTolerance,
		MaxLabelsPerSubmission: maxLabels,
		LabelWhitelist:         whitelist,
		LabelDefaultValue:      labelDefault,
		LabelCaseSensitive:     t.LabelCaseSensitive,
		AllowNegative:          t.AllowNegative,
		LossMethod:             lossMethod,
	}
	if err := emissionstypes.ValidateClassificationConsistency(
		resolved.TopicType,
		resolved.OutputArity,
		resolved.RequireUnity,
		resolved.UnityTolerance,
		resolved.LabelDefaultValue,
	); err != nil {
		return ResolvedTopicCreation{}, fmt.Errorf("topicCreation: %w", err)
	}
	return resolved, nil
}

func (t TopicCreation) isZero() bool {
	return strings.TrimSpace(t.TopicType) == "" &&
		strings.TrimSpace(t.OutputArity) == "" &&
		!t.RequireUnity &&
		strings.TrimSpace(t.UnityTolerance) == "" &&
		t.MaxLabelsPerSubmission == 0 &&
		len(t.LabelWhitelist) == 0 &&
		strings.TrimSpace(t.LabelDefaultValue) == "" &&
		!t.LabelCaseSensitive &&
		!t.AllowNegative &&
		strings.TrimSpace(t.LossMethod) == ""
}

func parseTopicType(s string) (emissionstypes.TopicType, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "regression":
		return emissionstypes.TopicType_TOPIC_TYPE_REGRESSION, nil
	case "classification":
		return emissionstypes.TopicType_TOPIC_TYPE_CLASSIFICATION, nil
	default:
		return emissionstypes.TopicType_TOPIC_TYPE_UNSPECIFIED, fmt.Errorf("topicCreation.topicType %q must be regression or classification", s)
	}
}

func parseOutputArity(s string, topicType emissionstypes.TopicType) (emissionstypes.TopicOutputArity, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		if topicType == emissionstypes.TopicType_TOPIC_TYPE_CLASSIFICATION {
			return emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_MULTI, nil
		}
		return emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_SINGLE, nil
	case "single":
		return emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_SINGLE, nil
	case "multi":
		return emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_MULTI, nil
	default:
		return emissionstypes.TopicOutputArity_TOPIC_OUTPUT_ARITY_UNSPECIFIED, fmt.Errorf("topicCreation.outputArity %q must be single or multi", s)
	}
}

// LabelsForMultiTopic returns the labels a multi-arity worker payload should carry.
// An empty topic whitelist is unrestricted, so the payload uses the triple-barrier
// labels. The result is capped by the topic's per-submission label limit.
func LabelsForMultiTopic(topic emissionstypes.Topic) []string {
	labels := append([]string(nil), topic.LabelWhitelist...)
	if len(labels) == 0 {
		labels = TripleBarrierLabels()
	}
	capN := topic.MaxLabelsPerSubmission
	if capN == 0 {
		capN = uint64(len(labels))
	}
	if uint64(len(labels)) > capN {
		labels = labels[:capN]
	}
	return labels
}

// UnityShares splits 1 across n labels. The last share absorbs any rounding
// remainder so the values sum to exactly 1.
func UnityShares(n int) ([]alloraMath.Dec, error) {
	if n < 1 {
		return nil, fmt.Errorf("unity shares require at least one label")
	}
	one := alloraMath.OneDec()
	if n == 1 {
		return []alloraMath.Dec{one}, nil
	}
	share, err := one.Quo(alloraMath.NewDecFromInt64(int64(n)))
	if err != nil {
		return nil, err
	}
	out := make([]alloraMath.Dec, n)
	acc := alloraMath.ZeroDec()
	for i := 0; i < n-1; i++ {
		out[i] = share
		acc, err = acc.Add(share)
		if err != nil {
			return nil, err
		}
	}
	last, err := one.Sub(acc)
	if err != nil {
		return nil, err
	}
	out[n-1] = last
	return out, nil
}
