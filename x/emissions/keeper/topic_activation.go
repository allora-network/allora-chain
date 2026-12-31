package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	alloraMath "github.com/allora-network/allora-chain/math"
	"github.com/allora-network/allora-chain/x/emissions/types"
)

// It is assumed the size of the outputted array has been bounded as it was constructed
// => can be safely handled in memory.
func (k *TopicKeeper) GetActiveTopicIdsAtBlock(ctx context.Context, block BlockHeight) (types.TopicIds, error) {
	idsOfActiveTopics, err := k.blockToActiveTopics.Get(ctx, block)
	if errors.Is(err, collections.ErrNotFound) {
		return types.TopicIds{TopicIds: nil}, nil
	} else if err != nil {
		return types.TopicIds{}, err
	}
	return idsOfActiveTopics, nil
}

// Boolean is true if the block is not found (true if no prior value), else false
func (k *TopicKeeper) GetLowestActiveTopicWeightAtBlock(
	ctx context.Context,
	block BlockHeight,
) (topicIdAndWeight types.TopicIdWeightPair, noPrior bool, err error) {
	topicIdAndWeight, err = k.blockToLowestActiveTopicWeight.Get(ctx, block)
	if errors.Is(err, collections.ErrNotFound) {
		return types.TopicIdWeightPair{
			TopicId: 0,
			Weight:  alloraMath.NewDecFromInt64(0),
		}, true, nil
	} else if err != nil {
		return types.TopicIdWeightPair{}, false, err
	}
	return topicIdAndWeight, false, nil
}

// Removes data for a block if it exists in the maps:
// - blockToActiveTopics
// - blockToLowestActiveTopicWeight
// No op if the block does not exist in the maps
func (k *TopicKeeper) PruneTopicActivationDataAtBlock(ctx context.Context, block BlockHeight) error {
	err := k.blockToActiveTopics.Remove(ctx, block)
	if err != nil {
		return errorsmod.Wrap(err, "failed to remove block to active topics")
	}

	err = k.blockToLowestActiveTopicWeight.Remove(ctx, block)
	if err != nil {
		return errorsmod.Wrap(err, "failed to remove block to lowest active topic weight")
	}

	return nil
}

func (k *TopicKeeper) ResetLowestActiveTopicWeightAtBlock(ctx context.Context, block BlockHeight) error {
	return k.resetLowestActiveTopicWeightAtBlock(ctx, block, 0, alloraMath.ZeroDec())
}

// resetLowestActiveTopicWeightAtBlock records the lowest slot weight at block.
// heldTopicId's heldWeight, when it is not zero, is the weight the admission
// just decided for that topic. Every other topic contributes weightHeldForSlot.
func (k *TopicKeeper) resetLowestActiveTopicWeightAtBlock(
	ctx context.Context,
	block BlockHeight,
	heldTopicId TopicId,
	heldWeight alloraMath.Dec,
) error {
	activeTopicIds, err := k.GetActiveTopicIdsAtBlock(ctx, block)
	if err != nil {
		return errorsmod.Wrap(err, "failed to get active topic ids at block")
	}

	if len(activeTopicIds.TopicIds) == 0 {
		return k.PruneTopicActivationDataAtBlock(ctx, block)
	}

	firstIter := true
	lowestWeight := alloraMath.NewDecFromInt64(0)
	idOfLowestWeightTopic := uint64(0)
	for _, topicId := range activeTopicIds.TopicIds {
		var weight alloraMath.Dec
		var skip bool
		if topicId == heldTopicId && !heldWeight.IsZero() {
			weight = heldWeight
		} else {
			weight, skip, err = k.weightHeldForSlot(ctx, topicId)
			if err != nil {
				return err
			}
			if skip {
				continue
			}
		}
		if weight.Lt(lowestWeight) || firstIter {
			lowestWeight = weight
			idOfLowestWeightTopic = topicId
			firstIter = false
		}
	}

	data := types.TopicIdWeightPair{Weight: lowestWeight, TopicId: idOfLowestWeightTopic}
	err = k.SetBlockToLowestActiveTopicWeight(ctx, block, data)
	if err != nil {
		return errorsmod.Wrap(err, "failed to set block to lowest active topic weight")
	}
	return nil
}

// weightHeldForSlot is the weight a topic defends its slot with. A fresh read is
// that weight, so fee revenue added since the epoch is included. Once fee revenue
// has dripped to zero the fresh read is zero, and the weight stored by the epoch
// pass or a stake change is the defense. skip is set when the fresh read fails
// and the topic has nothing stored.
func (k *TopicKeeper) weightHeldForSlot(ctx context.Context, topicId TopicId) (alloraMath.Dec, bool, error) {
	previous, noPrior, err := k.GetPreviousTopicWeight(ctx, topicId)
	if err != nil {
		return alloraMath.Dec{}, false, errorsmod.Wrap(err, "failed to get previous topic weight")
	}
	live, err := k.GetTopicWeightFromTopicId(ctx, topicId)
	if err != nil {
		if noPrior {
			return alloraMath.Dec{}, true, nil
		}
		return previous, false, nil
	}
	if live.IsZero() && !noPrior {
		return previous, false, nil
	}
	return live, false, nil
}

// inactivateTopicWithoutMinWeightReset sets a topic to inactive if the topic exists and is
// active, else does nothing. It returns the topic's status event as an emitter; the emitter
// is a no-op when there was nothing to inactivate. The caller must invoke the emitter only
// after every write of the inactivation has succeeded. The event carries the weight, minimum
// and threshold the caller made the decision on.
func (k *TopicKeeper) inactivateTopicWithoutMinWeightReset(
	ctx context.Context,
	topicId TopicId,
	reason types.TopicStatusChangeReason,
	weight alloraMath.Dec,
	minWeight alloraMath.Dec,
	thresholdWeight alloraMath.Dec,
) (func(), error) {
	topicExists, err := k.topics.Has(ctx, topicId)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to check if topic exists")
	}
	if !topicExists {
		return nil, types.ErrTopicDoesNotExist
	}

	// Check if this topic is activated or not
	block, topicIsActive, err := k.GetNextPossibleChurningBlockByTopicId(ctx, topicId)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to get next possible churning block by topic id")
	}
	if !topicIsActive {
		return func() {}, nil
	}

	topicIdsActiveAtBlock, err := k.GetActiveTopicIdsAtBlock(ctx, block)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to get active topic ids at block")
	}
	topicFound := false
	// Remove the topic from the active topics at the block
	// If the topic is not found in the active topics at the block, no op
	for i, id := range topicIdsActiveAtBlock.TopicIds {
		if id == topicId {
			newActiveTopicIds := append(
				topicIdsActiveAtBlock.TopicIds[:i],
				topicIdsActiveAtBlock.TopicIds[i+1:]...,
			)
			err = k.SetBlockToActiveTopics(ctx, block, types.TopicIds{TopicIds: newActiveTopicIds})
			if err != nil {
				return nil, errorsmod.Wrap(err, "failed to set block to active topics")
			}
			topicFound = true
			break
		}
	}

	if !topicFound {
		return nil, errorsmod.Wrap(types.ErrNotFound, "active topic expected to be found in block's active topics list")
	}

	err = k.topicToNextPossibleChurningBlock.Remove(ctx, topicId)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to remove topic to next possible churning block")
	}

	// Set inactive for this topic
	err = k.activeTopics.Remove(ctx, topicId)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to remove active topics")
	}

	err = k.RemoveTopicFromPreviousTopicWeights(ctx, topicId)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to remove topic from previous topic weights")
	}

	return func() {
		types.EmitNewTopicStatusChangedEvent(ctx, topicId, false, reason, weight, minWeight, thresholdWeight)
	}, nil
}

// inactivateTopicWithPastSchedule removes the activity of a topic whose churning block has
// already passed. InactivateTopic cannot do it: a past schedule is not considered active, so
// it does nothing and the topic would keep its schedule, listing, set membership and weight.
func (k *TopicKeeper) inactivateTopicWithPastSchedule(
	ctx context.Context,
	topicId TopicId,
	churningBlock BlockHeight,
	reason types.TopicStatusChangeReason,
	weight alloraMath.Dec,
	minWeight alloraMath.Dec,
	thresholdWeight alloraMath.Dec,
) error {
	if err := k.removeTopicFromBlock(ctx, topicId, churningBlock); err != nil {
		return errorsmod.Wrap(err, "failed to remove topic from its churning block")
	}
	if err := k.RemoveTopicSchedule(ctx, topicId); err != nil {
		return errorsmod.Wrap(err, "failed to remove topic schedule")
	}
	if err := k.RemoveTopicFromActiveSet(ctx, topicId); err != nil {
		return errorsmod.Wrap(err, "failed to remove topic from active set")
	}
	if err := k.RemoveTopicFromPreviousTopicWeights(ctx, topicId); err != nil {
		return errorsmod.Wrap(err, "failed to remove topic from previous topic weights")
	}
	types.EmitNewTopicStatusChangedEvent(ctx, topicId, false, reason, weight, minWeight, thresholdWeight)
	return nil
}

func (k *TopicKeeper) RemoveTopicFromPreviousTopicWeights(ctx context.Context, topicId TopicId) error {
	// Remove previous weight from total sum of previous topic weights, but keep on list

	previousTopicWeight, noPrior, err := k.GetPreviousTopicWeight(ctx, topicId)
	if err != nil {
		return errorsmod.Wrap(err, "failed to get previous topic weight")
	}
	if noPrior {
		return nil
	}

	totalSumPreviousTopicWeights, err := k.GetTotalSumPreviousTopicWeights(ctx)
	if err != nil {
		return errorsmod.Wrap(err, "failed to get total sum of previous topic weights")
	}

	totalSumPreviousTopicWeights, err = totalSumPreviousTopicWeights.Sub(previousTopicWeight)
	if err != nil {
		return errorsmod.Wrap(err, "failed to subtract previous topic weight from total sum of previous topic weights")
	}
	err = k.SetTotalSumPreviousTopicWeights(ctx, totalSumPreviousTopicWeights)
	if err != nil {
		return errorsmod.Wrap(err, "failed to set total sum of previous topic weights")
	}

	return nil
}

// topicRefusedError reports that a topic lost the comparison for a slot in a full block,
// carrying the two weights that comparison used.
type topicRefusedError struct {
	comparedWeight alloraMath.Dec
	lowestWeight   alloraMath.Dec
}

func (e *topicRefusedError) Error() string {
	return types.ErrTopicCannotBeActivated.Error()
}

func (e *topicRefusedError) Unwrap() error {
	return types.ErrTopicCannotBeActivated
}

// Adds the topic to the block, evicting the block's lowest-weight topic when the block is
// full. The activation event carries the caller's weight and minimum into a free slot, and
// the caller's weight and the block's lowest weight when the topic took a full block's slot.
// A refusal returns a topicRefusedError. The returned emitter publishes the eviction event,
// if any, before the activation event; the caller must invoke it only after every write of
// the activation has succeeded.
func (k *TopicKeeper) addTopicToActiveSetRespectingLimitsWithoutMinWeightReset(
	ctx context.Context,
	topicId TopicId,
	block BlockHeight,
	reason types.TopicStatusChangeReason,
	weight alloraMath.Dec,
	minWeight alloraMath.Dec,
) (func(), error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	params, err := k.paramsKeeper.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	topicIdsActiveAtBlock, err := k.GetActiveTopicIdsAtBlock(ctx, block)
	if err != nil {
		return nil, err
	}
	existingActiveTopics := topicIdsActiveAtBlock.TopicIds
	eventWeight, eventThreshold := weight, minWeight

	// If the topic is already active at the block, no op
	for _, id := range existingActiveTopics {
		if id == topicId {
			return nil, types.ErrTopicAlreadyActive
		}
	}

	var emitEvictionEvent func()
	// If the number of active topics at the block is at the limit, remove the topic with the lowest weight
	if uint64(len(existingActiveTopics)) >= params.MaxActiveTopicsPerBlock {
		// Remove the topic with the lowest weight
		lowestWeight, _, err := k.GetLowestActiveTopicWeightAtBlock(ctx, block)
		if err != nil {
			return nil, err
		}

		// The caller already decided this weight. The epoch pass stores it and then
		// drips fee revenue, so a fresh read would move it again and can be zero.
		weightAtLimit := weight

		if weightAtLimit.Lt(lowestWeight.Weight) {
			sdkCtx.Logger().Warn("Topic cannot be activated due to less than lowest weight at block", "topicId", topicId, "block", block)
			return nil, &topicRefusedError{comparedWeight: weightAtLimit, lowestWeight: lowestWeight.Weight}
		}
		// A tie admits the challenger, so the reason says whether it was heavier.
		evictionReason := types.TopicStatusChangeReason_TOPIC_STATUS_CHANGE_REASON_EVICTED_BY_HIGHER_WEIGHT
		if weightAtLimit.Equal(lowestWeight.Weight) {
			evictionReason = types.TopicStatusChangeReason_TOPIC_STATUS_CHANGE_REASON_EVICTED_BY_EQUAL_WEIGHT
		}
		emitEvictionEvent, err = k.inactivateTopicWithoutMinWeightReset(ctx, lowestWeight.TopicId, evictionReason, lowestWeight.Weight, params.MinTopicWeight, weightAtLimit)
		if err != nil {
			return nil, err
		}
		eventWeight, eventThreshold = weightAtLimit, lowestWeight.Weight

		// Remove the lowest weight topic from the active topics at the block
		for i, id := range existingActiveTopics {
			if id == lowestWeight.TopicId {
				existingActiveTopics = append(existingActiveTopics[:i], existingActiveTopics[i+1:]...)
				break
			}
		}
	}

	existingActiveTopics = append(existingActiveTopics, topicId)
	// Add newly active topic to the active topics at the block
	newActiveTopicIds := types.TopicIds{TopicIds: existingActiveTopics}
	err = k.SetBlockToActiveTopics(ctx, block, newActiveTopicIds)
	if err != nil {
		return nil, err
	}

	return func() {
		if emitEvictionEvent != nil {
			emitEvictionEvent()
		}
		types.EmitNewTopicStatusChangedEvent(ctx, topicId, true, reason, eventWeight, minWeight, eventThreshold)
	}, nil
}

// Set a topic to active if the topic exists, else does nothing.
// Schedules its next epoch end, contributes the stored weight to the total sum only if the
// topic had no schedule, and aligns the active-topic set and churning-block buckets with it.
// The caller's weight and minimum go on an activation into a free slot; a comparison for a
// full block's slot reports the weights that comparison used.
func (k *TopicKeeper) ActivateTopic(
	ctx context.Context,
	topicId TopicId,
	reason types.TopicStatusChangeReason,
	weight alloraMath.Dec,
	minWeight alloraMath.Dec,
) error {
	topicExists, err := k.topics.Has(ctx, topicId)
	if err != nil {
		return errorsmod.Wrap(err, "failed to check if topic exists")
	}
	if !topicExists {
		return nil
	}

	// Check topic activation with next possible churning block
	_, topicIsActive, err := k.GetNextPossibleChurningBlockByTopicId(ctx, topicId)
	if err != nil {
		return errorsmod.Wrap(err, "failed to get next possible churning block by topic id")
	}
	if topicIsActive {
		return nil
	}

	topic, err := k.GetTopic(ctx, topicId)
	if err != nil {
		return errorsmod.Wrap(err, "failed to get topic")
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	currentBlock := sdkCtx.BlockHeight()
	epochEndBlock := currentBlock + topic.EpochLength

	// A topic that already has a schedule has its weight counted in the total; only a topic
	// that gets scheduled here contributes its stored weight. Read before scheduling it.
	wasScheduled, err := k.IsTopicScheduled(ctx, topicId)
	if err != nil {
		return errorsmod.Wrap(err, "failed to check whether the topic is scheduled")
	}
	var previousChurningBlock BlockHeight
	if wasScheduled {
		previousChurningBlock, err = k.GetTopicSchedule(ctx, topicId)
		if err != nil {
			return errorsmod.Wrap(err, "failed to get previous churning block")
		}
	}

	emitStatusEvents, err := k.activateTopicAndResetLowestWeightAtBlock(ctx, topicId, epochEndBlock, reason, weight, minWeight)
	var refused *topicRefusedError
	if errors.As(err, &refused) {
		sdkCtx.Logger().Info("Topic did not make the cut for its next epoch", "topicId", topicId, "epochEndBlock", epochEndBlock, "error", err)
		// A topic left over from a block the chain already passed cannot be rescheduled;
		// drop its stale schedule, listing, set membership and weight instead of leaving
		// the ghost behind.
		if wasScheduled {
			err = k.inactivateTopicWithPastSchedule(ctx, topicId, previousChurningBlock, types.TopicStatusChangeReason_TOPIC_STATUS_CHANGE_REASON_REACTIVATION_FAILED, refused.comparedWeight, minWeight, refused.lowestWeight)
			if err != nil {
				return errorsmod.Wrap(err, "failed to inactivate topic with a past schedule")
			}
		}
		return nil
	}
	if errorsmod.IsOf(err, types.ErrTopicAlreadyActive) {
		sdkCtx.Logger().Info("Failed to add topic at next epoch", "topicId", topicId, "epochEndBlock", epochEndBlock, "error", err)
		// Already listed at the next block; a stale schedule only has to move forward and
		// its old listing has to be dropped.
		if wasScheduled {
			err = k.SetTopicToNextPossibleChurningBlock(ctx, topicId, epochEndBlock)
			if err != nil {
				return errorsmod.Wrap(err, "failed to set topic to next possible churning block")
			}
			err = k.ResetLowestActiveTopicWeightAtBlock(ctx, epochEndBlock)
			if err != nil {
				return errorsmod.Wrap(err, "failed to reset lowest active topic weight at block")
			}
			err = k.SetActiveTopics(ctx, topicId)
			if err != nil {
				return errorsmod.Wrap(err, "failed to set active topics")
			}
			err = k.removeTopicFromBlock(ctx, topicId, previousChurningBlock)
			if err != nil {
				return errorsmod.Wrap(err, "failed to remove topic from its previous churning block")
			}
		}
		return nil
	}
	if err != nil {
		return errorsmod.Wrap(err, "failed to activate topic and reset lowest weight at block")
	}

	// Set active for this topic
	err = k.SetActiveTopics(ctx, topicId)
	if err != nil {
		return errorsmod.Wrap(err, "failed to set active topics")
	}

	// Scheduling the topic replaced its previous churning block. A topic left over from a
	// block the chain already passed is still listed at that block, so drop the stale
	// listing; otherwise it stays listed at two blocks and the activity invariant breaks.
	if wasScheduled {
		err = k.removeTopicFromBlock(ctx, topicId, previousChurningBlock)
		if err != nil {
			return errorsmod.Wrap(err, "failed to remove topic from its previous churning block")
		}
	}

	sdkCtx.Logger().Info("Topic activated at block", "topicId", topicId, "block", currentBlock)
	// This topic was activated, so we need to add its previous weight if any to the total sum of previous topic weights
	topicWeight, noPrior, err := k.GetPreviousTopicWeight(ctx, topicId)
	if err != nil {
		return errorsmod.Wrap(err, "failed to get topic weight from topic id")
	}
	if !wasScheduled && !noPrior && !topicWeight.IsZero() {
		totalSumPreviousTopicWeights, err := k.GetTotalSumPreviousTopicWeights(ctx)
		if err != nil {
			return errorsmod.Wrap(err, "failed to get total sum of previous topic weights")
		}
		totalSumPreviousTopicWeights, err = totalSumPreviousTopicWeights.Add(topicWeight)
		if err != nil {
			return errorsmod.Wrap(err, "failed to add weight to total sum of previous topic weights")
		}
		err = k.SetTotalSumPreviousTopicWeights(ctx, totalSumPreviousTopicWeights)
		if err != nil {
			return errorsmod.Wrap(err, "failed to set total sum of previous topic weights")
		}
	}

	// Every write of the activation has succeeded; it is safe to publish its events now.
	emitStatusEvents()

	k.emitOpenReputerSubmissionWindowEvents(ctx, topic)
	return nil
}

func (k *TopicKeeper) emitOpenReputerSubmissionWindowEvents(ctx context.Context, topic types.Topic) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	nonces, err := k.nonceKeeper.GetUnfulfilledReputerNonces(ctx, topic.Id)
	if err != nil {
		sdkCtx.Logger().Warn("Failed to get unfulfilled reputer nonces after topic activation", "topicId", topic.Id, "error", err)
		return
	}

	block := sdkCtx.BlockHeight()
	for _, nonce := range nonces.Nonces {
		windowStart, windowEnd, err := ReputerSubmissionWindowBounds(topic, *nonce)
		if err != nil {
			sdkCtx.Logger().Warn("Failed to compute reputer submission window after topic activation", "topicId", topic.Id, "error", err)
			continue
		}
		// Inclusive of windowEnd to match admission: submissions are accepted
		// in the last window block too. The first post-activation churn block
		// is at or past windowEnd, so the grid path cannot re-emit.
		if block >= windowStart && block <= windowEnd {
			types.EmitNewReputerSubmissionWindowOpenedEvent(ctx, topic.Id, nonce.ReputerNonce.BlockHeight, windowEnd)
		}
	}
}

// Inactivate the topic. The deactivation event is published only after every write of the
// inactivation has succeeded, and carries the weight, minimum and threshold the caller made
// the decision on.
func (k *TopicKeeper) InactivateTopic(
	ctx context.Context,
	topicId TopicId,
	reason types.TopicStatusChangeReason,
	weight alloraMath.Dec,
	minWeight alloraMath.Dec,
	thresholdWeight alloraMath.Dec,
) error {
	block, wasActive, err := k.GetNextPossibleChurningBlockByTopicId(ctx, topicId)
	if err != nil {
		return errorsmod.Wrap(err, "failed to get topic churning block")
	}
	emitStatusEvent, err := k.inactivateTopicWithoutMinWeightReset(ctx, topicId, reason, weight, minWeight, thresholdWeight)
	if err != nil {
		return errorsmod.Wrap(err, "failed to inactivate topic without min weight reset")
	}
	if wasActive {
		if err := k.ResetLowestActiveTopicWeightAtBlock(ctx, block); err != nil {
			return errorsmod.Wrap(err, "failed to reset lowest active topic weight at block")
		}
	}
	// Every write of the inactivation has succeeded; it is safe to publish its event now.
	emitStatusEvent()
	return nil
}

// If the topic weight is not less than lowest weight keep it as activated.
// The caller's weight and minimum go on a reactivation into a free slot; a comparison for a
// full block's slot reports the weights that comparison used.
func (k *TopicKeeper) AttemptTopicReactivation(ctx context.Context, topicId TopicId, weight alloraMath.Dec, minWeight alloraMath.Dec) error {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	topic, err := k.GetTopic(ctx, topicId)
	if err != nil {
		return errorsmod.Wrap(err, "failed to get topic")
	}
	currentBlock := sdk.UnwrapSDKContext(ctx).BlockHeight()
	epochEndBlock := currentBlock + topic.EpochLength

	// Schedule the next epoch before leaving the current block: a topic that does not make
	// the cut is inactivated while it is still listed at its churning block, which is where
	// inactivation expects to find it. Leaving it in the active set with no schedule would
	// keep its weight in the total and let a later activation count that weight again.
	emitStatusEvents, err := k.activateTopicAndResetLowestWeightAtBlock(ctx, topicId, epochEndBlock, types.TopicStatusChangeReason_TOPIC_STATUS_CHANGE_REASON_REACTIVATED, weight, minWeight)
	var refused *topicRefusedError
	if errors.As(err, &refused) {
		sdkCtx.Logger().Info("Topic did not make the cut for its next epoch, inactivating", "topicId", topicId, "epochEndBlock", epochEndBlock)
		err = k.InactivateTopic(ctx, topicId, types.TopicStatusChangeReason_TOPIC_STATUS_CHANGE_REASON_REACTIVATION_FAILED, refused.comparedWeight, minWeight, refused.lowestWeight)
		if err != nil {
			return errorsmod.Wrap(err, "failed to inactivate topic that could not be rescheduled")
		}
		return nil
	} else if errorsmod.IsOf(err, types.ErrTopicAlreadyActive) {
		// Already listed at the next block; only the churning block has to move forward.
		err = k.SetTopicToNextPossibleChurningBlock(ctx, topicId, epochEndBlock)
		if err != nil {
			return errorsmod.Wrap(err, "failed to set topic to next possible churning block")
		}
	} else if err != nil {
		return errorsmod.Wrap(err, "failed to activate topic and reset lowest weight at block")
	}

	err = k.removeTopicFromBlock(ctx, topicId, currentBlock)
	if err != nil {
		sdkCtx.Logger().Warn("Failed to remove current active topic", "topicId", topicId, "block", currentBlock, "error", err)
		return errorsmod.Wrap(err, "failed to remove current active topic from block")
	}

	// Every write of the reactivation has succeeded; it is safe to publish its events now.
	// The already-listed path activated nothing, so it has no emitter.
	if emitStatusEvents != nil {
		emitStatusEvents()
	}

	sdkCtx.Logger().Debug("Topic reactivated at next epoch", "topicId", topicId, "epochEndBlock", epochEndBlock)
	return nil
}

// removeTopicFromBlock drops the topic from the list of topics whose epoch ends at block.
// The topic's churning block is left untouched: callers have already moved it forward.
func (k *TopicKeeper) removeTopicFromBlock(ctx context.Context, topicId TopicId, block BlockHeight) error {
	activeTopicIds, err := k.GetActiveTopicIdsAtBlock(ctx, block)
	if err != nil {
		return errorsmod.Wrap(err, "failed to get active topic ids at block")
	}
	existingActiveTopics := activeTopicIds.TopicIds
	// Remove the lowest weight topic from the active topics at the block
	for i, id := range existingActiveTopics {
		if id == topicId {
			existingActiveTopics = append(existingActiveTopics[:i], existingActiveTopics[i+1:]...)
			break
		}
	}
	newActiveTopicIds := types.TopicIds{TopicIds: existingActiveTopics}
	err = k.SetBlockToActiveTopics(ctx, block, newActiveTopicIds)
	if err != nil {
		return errorsmod.Wrap(err, "failed to set block to active topics")
	}
	if err := k.ResetLowestActiveTopicWeightAtBlock(ctx, block); err != nil {
		return errorsmod.Wrap(err, "failed to reset lowest active topic weight at block")
	}
	return nil
}

// activateTopicAndResetLowestWeightAtBlock schedules the topic's next epoch end and resets the
// block's lowest weight. The returned emitter is never nil when the error is nil; the caller
// must invoke it only after every write of the activation has succeeded.
func (k *TopicKeeper) activateTopicAndResetLowestWeightAtBlock(
	ctx context.Context,
	topicId TopicId,
	epochEndBlock BlockHeight,
	reason types.TopicStatusChangeReason,
	weight alloraMath.Dec,
	minWeight alloraMath.Dec,
) (func(), error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	// Add to next epoch end block if greater than lowest weight
	emitStatusEvents, err := k.addTopicToActiveSetRespectingLimitsWithoutMinWeightReset(ctx, topicId, epochEndBlock, reason, weight, minWeight)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to add topic to active set respecting limits without min weight reset")
	}

	err = k.SetTopicToNextPossibleChurningBlock(ctx, topicId, epochEndBlock)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to set topic to next possible churning block")
	}

	// Reset lowest weight. The caller's weight is the one this admission decided on.
	err = k.resetLowestActiveTopicWeightAtBlock(ctx, epochEndBlock, topicId, weight)
	if err != nil {
		sdkCtx.Logger().Warn("Failed to reset lowest weight at next epoch", "topicId", topicId, "epochEndBlock", epochEndBlock, "error", err)
		return nil, errorsmod.Wrap(err, "failed to reset lowest weight at block")
	}

	return emitStatusEvents, nil
}
