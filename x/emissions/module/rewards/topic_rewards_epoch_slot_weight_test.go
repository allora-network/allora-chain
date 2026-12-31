package rewards_test

import (
	cosmosMath "cosmossdk.io/math"

	alloraMath "github.com/allora-network/allora-chain/math"
	"github.com/allora-network/allora-chain/x/emissions/module/rewards"
	"github.com/allora-network/allora-chain/x/emissions/types"
)

// slotParams is the epoch-slot fixture: fee and stake both count in full, and one
// topic fills a block when maxActive is 1.
func (s *RewardsTestSuite) slotParams(maxActive uint64) {
	params := types.DefaultParams()
	params.BlocksPerMonth = 864000
	params.MaxActiveTopicsPerBlock = maxActive
	params.MaxPageLimit = uint64(100)
	params.MinEpochLength = 1
	params.MinTopicWeight = alloraMath.MustNewDecFromString("100")
	params.TopicRewardAlpha = alloraMath.MustNewDecFromString("0.5")
	params.TopicRewardStakeImportance = alloraMath.OneDec()
	params.TopicRewardFeeRevenueImportance = alloraMath.OneDec()
	s.Require().NoError(s.ParamsKeeper().SetParams(s.Ctx(), params))
}

// placeSlotTopic stores a topic and activates it onto the empty block at
// blockHeight + epochLength.
func (s *RewardsTestSuite) placeSlotTopic(id uint64, epoch, revenue, stake int64) types.Topic {
	topic := s.MockTopic()
	topic.Id = id
	topic.EpochLength = epoch
	topic.GroundTruthLag = epoch
	topic.WorkerSubmissionWindow = epoch
	s.Require().NoError(s.TopicKeeper().SetTopic(s.Ctx(), id, topic))
	_, err := s.TopicKeeper().AddTopicFeeRevenue(s.Ctx(), id, cosmosMath.NewInt(revenue))
	s.Require().NoError(err)
	s.Require().NoError(s.StakingKeeper().SetTopicStake(s.Ctx(), id, cosmosMath.NewInt(stake)))
	s.Require().NoError(s.TopicKeeper().ActivateTopic(
		s.Ctx(),
		id,
		types.TopicStatusChangeReason_TOPIC_STATUS_CHANGE_REASON_UNSPECIFIED,
		alloraMath.ZeroDec(),
		alloraMath.ZeroDec(),
	))
	return topic
}

// A topic whose fee revenue drips to zero keeps a full block when the weight the
// epoch pass stored beats the occupant. A fresh read of that topic is zero, which
// would have lost the slot, and the block keeps the epoch weight as its defense.
func (s *RewardsTestSuite) TestDripOfLastRevenueUnitKeepsTheHeavierTopicOnAFullBlock() {
	s.slotParams(1)

	// The occupant holds block 20 at weight 10_000 (stake 100, revenue 100).
	s.WithBlockHeight(0)
	occupant := s.placeSlotTopic(2, 20, 100, 100)
	stored, noPrior, err := s.TopicKeeper().GetLowestActiveTopicWeightAtBlock(s.Ctx(), 20)
	s.Require().NoError(err)
	s.Require().False(noPrior)
	s.Require().Equal(occupant.Id, stored.TopicId)
	occupantWeight := stored.Weight

	// The challenger's epoch ends at 12 and its next block is the occupied one.
	// Stake 1e6 and revenue 1 give an epoch weight of 1e6; the drip truncates the
	// last unit, so a fresh read is zero.
	s.WithBlockHeight(4)
	challenger := s.placeSlotTopic(3, 8, 1, 1_000_000)

	block := int64(12)
	s.WithBlockHeight(block)
	weights, _, _, err := rewards.GetAndUpdateActiveTopicWeights(s.Ctx(), *s.EmissionsKeeper(), block)
	s.Require().NoError(err)

	epochWeight, rewarded := weights[challenger.Id]
	s.Require().True(rewarded, "the epoch weight beats the occupant, so the topic is paid")
	s.Require().True(epochWeight.Gt(occupantWeight), "epoch %s must beat occupant %s", epochWeight.String(), occupantWeight.String())
	_, occupantRewarded := weights[occupant.Id]
	s.Require().False(occupantRewarded)

	reread, err := s.TopicKeeper().GetTopicWeightFromTopicId(s.Ctx(), challenger.Id)
	s.Require().NoError(err)
	s.Require().True(reread.IsZero(), "dripped revenue leaves a fresh read at zero, got %s", reread.String())
	s.Require().True(reread.Lt(occupantWeight), "the fresh read would have lost the slot")

	scheduled, err := s.TopicKeeper().IsTopicScheduled(s.Ctx(), challenger.Id)
	s.Require().NoError(err)
	s.Require().True(scheduled)
	occupantScheduled, err := s.TopicKeeper().IsTopicScheduled(s.Ctx(), occupant.Id)
	s.Require().NoError(err)
	s.Require().False(occupantScheduled, "the lighter occupant is evicted")

	lowest, noPrior, err := s.TopicKeeper().GetLowestActiveTopicWeightAtBlock(s.Ctx(), block+challenger.EpochLength)
	s.Require().NoError(err)
	s.Require().False(noPrior)
	s.Require().Equal(challenger.Id, lowest.TopicId)
	s.Require().True(epochWeight.Equal(lowest.Weight), "the block defends with the epoch weight %s, got %s", epochWeight.String(), lowest.Weight.String())

	s.Require().NoError(rewards.UpdateNoncesOfActiveTopics(s.Ctx(), *s.EmissionsKeeper(), block, weights))
	nonces, err := s.NonceKeeper().GetUnfulfilledWorkerNonces(s.Ctx(), challenger.Id)
	s.Require().NoError(err)
	s.Require().Len(nonces.Nonces, 1)
	s.Require().Equal(block, nonces.Nonces[0].BlockHeight)
	occupantNonces, err := s.NonceKeeper().GetUnfulfilledWorkerNonces(s.Ctx(), occupant.Id)
	s.Require().NoError(err)
	s.Require().Empty(occupantNonces.Nonces)
}

// An open block keeps the topic and stores the epoch weight. The fresh read is
// zero, and a later reset of the block's lowest weight still stores the epoch weight.
func (s *RewardsTestSuite) TestOpenBlockStoresEpochWeightAfterRevenueDripsToZero() {
	s.slotParams(1)

	s.WithBlockHeight(0)
	topic := s.placeSlotTopic(2, 8, 1, 1_000_000)

	block := int64(8)
	s.WithBlockHeight(block)
	weights, _, _, err := rewards.GetAndUpdateActiveTopicWeights(s.Ctx(), *s.EmissionsKeeper(), block)
	s.Require().NoError(err)

	epochWeight, rewarded := weights[topic.Id]
	s.Require().True(rewarded)
	reread, err := s.TopicKeeper().GetTopicWeightFromTopicId(s.Ctx(), topic.Id)
	s.Require().NoError(err)
	s.Require().True(reread.IsZero(), "dripped revenue leaves a fresh read at zero, got %s", reread.String())
	s.Require().True(epochWeight.Gt(reread))

	nextBlock := block + topic.EpochLength
	lowest, noPrior, err := s.TopicKeeper().GetLowestActiveTopicWeightAtBlock(s.Ctx(), nextBlock)
	s.Require().NoError(err)
	s.Require().False(noPrior)
	s.Require().Equal(topic.Id, lowest.TopicId)
	s.Require().True(epochWeight.Equal(lowest.Weight), "stored defense %s, epoch weight %s", lowest.Weight.String(), epochWeight.String())

	s.Require().NoError(s.TopicKeeper().ResetLowestActiveTopicWeightAtBlock(s.Ctx(), nextBlock))
	lowest, noPrior, err = s.TopicKeeper().GetLowestActiveTopicWeightAtBlock(s.Ctx(), nextBlock)
	s.Require().NoError(err)
	s.Require().False(noPrior)
	s.Require().True(epochWeight.Equal(lowest.Weight), "a later reset must keep the epoch weight, got %s", lowest.Weight.String())
}

// A second moving-average step can sit above an occupant that the epoch weight
// is still below. The slot goes to the epoch weight, so the topic is refused.
func (s *RewardsTestSuite) TestFullBlockUsesEpochWeightWhenASecondStepWouldTakeIt() {
	s.slotParams(1)

	const (
		challengerEpoch = int64(20000)
		occupantEpoch   = int64(40000)
	)
	s.WithBlockHeight(0)
	// The challenger lands on block 20000; the occupant holds the challenger's next block.
	challenger := s.placeSlotTopic(2, challengerEpoch, 1_000_000, 1_000_000)
	occupant := s.placeSlotTopic(3, occupantEpoch, 100, 100)
	s.Require().NoError(s.TopicKeeper().SetPreviousTopicWeight(s.Ctx(), challenger.Id, alloraMath.NewDecFromInt64(1000)))

	params, err := s.ParamsKeeper().GetParams(s.Ctx())
	s.Require().NoError(err)
	epochWeight, _, _, err := s.TopicKeeper().GetCurrentTopicWeight(
		s.Ctx(),
		challenger.Id,
		challenger.EpochLength,
		params.TopicRewardAlpha,
		params.TopicRewardStakeImportance,
		params.TopicRewardFeeRevenueImportance,
		params.BlocksPerMonth,
	)
	s.Require().NoError(err)
	blocksPerWeek, err := alloraMath.CalculateBlocksPerWeek(params.BlocksPerMonth)
	s.Require().NoError(err)
	cacheCtx, _ := s.Ctx().CacheContext()
	// The epoch pass stores its weight before the drip, and the fresh read then
	// takes one more step from that stored weight.
	s.Require().NoError(s.TopicKeeper().SetPreviousTopicWeight(cacheCtx, challenger.Id, epochWeight))
	s.Require().NoError(s.TopicKeeper().DripTopicFeeRevenue(cacheCtx, challenger, blocksPerWeek, s.Ctx().BlockHeight()))
	secondStep, err := s.TopicKeeper().GetTopicWeightFromTopicId(cacheCtx, challenger.Id)
	s.Require().NoError(err)
	s.Require().True(secondStep.Gt(epochWeight), "second step %s must clear the epoch weight %s for this fixture", secondStep.String(), epochWeight.String())
	span, err := epochWeight.Add(secondStep)
	s.Require().NoError(err)
	midpoint, err := span.Quo(alloraMath.NewDecFromInt64(2))
	s.Require().NoError(err)
	s.Require().True(epochWeight.Lt(midpoint) && midpoint.Lt(secondStep))

	s.Require().NoError(s.TopicKeeper().SetBlockToLowestActiveTopicWeight(s.Ctx(), occupantEpoch, types.TopicIdWeightPair{
		TopicId: occupant.Id,
		Weight:  midpoint,
	}))

	block := challengerEpoch
	s.WithBlockHeight(block)
	weights, _, _, err := rewards.GetAndUpdateActiveTopicWeights(s.Ctx(), *s.EmissionsKeeper(), block)
	s.Require().NoError(err)

	_, rewarded := weights[challenger.Id]
	s.Require().False(rewarded, "the epoch weight is below the occupant, so the topic is not paid")
	scheduled, err := s.TopicKeeper().IsTopicScheduled(s.Ctx(), challenger.Id)
	s.Require().NoError(err)
	s.Require().False(scheduled)
	occupantScheduled, err := s.TopicKeeper().IsTopicScheduled(s.Ctx(), occupant.Id)
	s.Require().NoError(err)
	s.Require().True(occupantScheduled, "the occupant keeps the block")

	reread, err := s.TopicKeeper().GetTopicWeightFromTopicId(s.Ctx(), challenger.Id)
	s.Require().NoError(err)
	s.Require().True(reread.Gt(midpoint), "a fresh read %s would have taken the slot from %s", reread.String(), midpoint.String())

	s.Require().NoError(rewards.UpdateNoncesOfActiveTopics(s.Ctx(), *s.EmissionsKeeper(), block, weights))
	nonces, err := s.NonceKeeper().GetUnfulfilledWorkerNonces(s.Ctx(), challenger.Id)
	s.Require().NoError(err)
	s.Require().Empty(nonces.Nonces)
}

// When the epoch weight does take the slot, the block stores that weight. The
// fresh read is one step further on and is not the defense.
func (s *RewardsTestSuite) TestFullBlockStoresEpochWeightWhenASecondStepIsHigher() {
	s.slotParams(1)

	const (
		challengerEpoch = int64(20000)
		occupantEpoch   = int64(40000)
	)
	s.WithBlockHeight(0)
	challenger := s.placeSlotTopic(2, challengerEpoch, 1_000_000, 1_000_000)
	occupant := s.placeSlotTopic(3, occupantEpoch, 100, 100)
	s.Require().NoError(s.TopicKeeper().SetPreviousTopicWeight(s.Ctx(), challenger.Id, alloraMath.NewDecFromInt64(1000)))

	params, err := s.ParamsKeeper().GetParams(s.Ctx())
	s.Require().NoError(err)
	epochWeight, _, _, err := s.TopicKeeper().GetCurrentTopicWeight(
		s.Ctx(),
		challenger.Id,
		challenger.EpochLength,
		params.TopicRewardAlpha,
		params.TopicRewardStakeImportance,
		params.TopicRewardFeeRevenueImportance,
		params.BlocksPerMonth,
	)
	s.Require().NoError(err)
	blocksPerWeek, err := alloraMath.CalculateBlocksPerWeek(params.BlocksPerMonth)
	s.Require().NoError(err)
	cacheCtx, _ := s.Ctx().CacheContext()
	s.Require().NoError(s.TopicKeeper().SetPreviousTopicWeight(cacheCtx, challenger.Id, epochWeight))
	s.Require().NoError(s.TopicKeeper().DripTopicFeeRevenue(cacheCtx, challenger, blocksPerWeek, s.Ctx().BlockHeight()))
	secondStep, err := s.TopicKeeper().GetTopicWeightFromTopicId(cacheCtx, challenger.Id)
	s.Require().NoError(err)
	s.Require().True(secondStep.Gt(epochWeight))

	// The occupant sits under the epoch weight, so the challenger takes the slot.
	s.Require().NoError(s.TopicKeeper().SetBlockToLowestActiveTopicWeight(s.Ctx(), occupantEpoch, types.TopicIdWeightPair{
		TopicId: occupant.Id,
		Weight:  alloraMath.NewDecFromInt64(1000),
	}))

	block := challengerEpoch
	s.WithBlockHeight(block)
	weights, _, _, err := rewards.GetAndUpdateActiveTopicWeights(s.Ctx(), *s.EmissionsKeeper(), block)
	s.Require().NoError(err)
	paid, rewarded := weights[challenger.Id]
	s.Require().True(rewarded)
	s.Require().True(epochWeight.Equal(*paid))

	reread, err := s.TopicKeeper().GetTopicWeightFromTopicId(s.Ctx(), challenger.Id)
	s.Require().NoError(err)
	s.Require().True(reread.Gt(epochWeight), "fresh read %s is above the epoch weight %s", reread.String(), epochWeight.String())

	lowest, noPrior, err := s.TopicKeeper().GetLowestActiveTopicWeightAtBlock(s.Ctx(), occupantEpoch)
	s.Require().NoError(err)
	s.Require().False(noPrior)
	s.Require().Equal(challenger.Id, lowest.TopicId)
	s.Require().True(epochWeight.Equal(lowest.Weight), "defense %s must be the epoch weight, not the fresh read %s", lowest.Weight.String(), reread.String())
}
