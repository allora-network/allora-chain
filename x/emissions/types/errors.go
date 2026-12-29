package types

import "cosmossdk.io/errors"

var (
	// ERROR 1 IS RESERVED BY COSMOS-SDK PACKAGE
	// also we don't use ErrTopicReputerStakeDoesNotExist
	// ErrTopicReputerStakeDoesNotExist     = errors.Register(ModuleName, 1, "topic reputer stake does not exist")
	ErrIntegerUnderflowTopicReputerStake = errors.Register(ModuleName, 2, "integer underflow for topic reputer stake")
	ErrIntegerUnderflowTopicStake        = errors.Register(ModuleName, 3, "integer underflow for topic stake")
	ErrIntegerUnderflowTotalStake        = errors.Register(ModuleName, 4, "integer underflow for total stake")
	ErrIterationLengthDoesNotMatch       = errors.Register(ModuleName, 5, "iteration length does not match")
	ErrInvalidTopicId                    = errors.Register(ModuleName, 6, "invalid topic ID")
	ErrReputerAlreadyRegisteredInTopic   = errors.Register(ModuleName, 7, "reputer already registered in topic")
	ErrAddressAlreadyRegisteredInATopic  = errors.Register(ModuleName, 8, "address already registered in a topic")
	ErrAddressIsNotRegisteredInAnyTopic  = errors.Register(ModuleName, 9, "address is not registered in any topic")
	ErrAddressIsNotRegisteredInThisTopic = errors.Register(ModuleName, 10, "address is not registered in this topic")
	ErrInsufficientStake                 = errors.Register(ModuleName, 11, "insufficient stake")
	// ErrLibP2PKeyRequired                        = errors.Register(ModuleName, 12, "libp2p key required")
	ErrAddressNotRegistered                     = errors.Register(ModuleName, 13, "address not registered")
	ErrInsufficientStakeToRemove                = errors.Register(ModuleName, 14, "insufficient stake to remove")
	ErrBlockHeightNegative                      = errors.Register(ModuleName, 15, "block height negative")
	ErrBlockHeightLessThanPrevious              = errors.Register(ModuleName, 16, "block height less than previous")
	ErrConfirmRemoveStakeNoRemovalStarted       = errors.Register(ModuleName, 17, "confirm remove stake no removal started")
	ErrConfirmRemoveStakeTooEarly               = errors.Register(ModuleName, 18, "confirm remove stake too early")
	ErrConfirmRemoveStakeTooLate                = errors.Register(ModuleName, 19, "confirm remove stake too late")
	ErrTopicIdListValueDecodeInvalidLength      = errors.Register(ModuleName, 20, "topic ID list value decode invalid length")
	ErrTopicIdListValueDecodeJsonInvalidLength  = errors.Register(ModuleName, 21, "topic ID list value decode JSON invalid length")
	ErrTopicIdListValueDecodeJsonInvalidFormat  = errors.Register(ModuleName, 22, "topic ID list value decode JSON invalid format")
	ErrTopicDoesNotExist                        = errors.Register(ModuleName, 23, "topic does not exist")
	ErrOwnerCannotBeEmpty                       = errors.Register(ModuleName, 24, "owner cannot be empty")
	ErrInsufficientStakeAfterRemoval            = errors.Register(ModuleName, 25, "insufficient stake after removal")
	ErrFundAmountTooLow                         = errors.Register(ModuleName, 26, "topic fund amount too low")
	ErrIntegerUnderflowUnmetDemand              = errors.Register(ModuleName, 27, "integer underflow for unmet demand")
	ErrNotWhitelistAdmin                        = errors.Register(ModuleName, 28, "not whitelist admin")
	ErrNotInReputerWhitelist                    = errors.Register(ModuleName, 30, "not in reputer whitelist")
	ErrTopicNotEnoughDemand                     = errors.Register(ModuleName, 31, "topic not enough demand")
	ErrIntegerUnderflowStakeFromDelegator       = errors.Register(ModuleName, 32, "integer underflow for stake from delegator")
	ErrIntegerUnderflowDelegateStakePlacement   = errors.Register(ModuleName, 33, "integer underflow for delegate stake placement")
	ErrIntegerUnderflowDelegateStakeUponReputer = errors.Register(ModuleName, 34, "integer underflow for delegate stake upon reputer")
	ErrAdjustedStakeInvalidSliceLength          = errors.Register(ModuleName, 35, "adjusted stake: invalid slice length")
	ErrFractionDivideByZero                     = errors.Register(ModuleName, 36, "fraction: divide by zero")
	ErrNumberRatioDivideByZero                  = errors.Register(ModuleName, 37, "number ratio: divide by zero")
	ErrNumberRatioInvalidSliceLength            = errors.Register(ModuleName, 38, "number ratio: invalid slice length")
	ErrInvalidSliceLength                       = errors.Register(ModuleName, 39, "invalid slice length")
	ErrTopicCadenceBelowMinimum                 = errors.Register(ModuleName, 40, "topic cadence must be at least 60 seconds (1 minute)")
	ErrPhiCannotBeZero                          = errors.Register(ModuleName, 41, "phi: cannot be zero")
	ErrSumWeightsLessThanEta                    = errors.Register(ModuleName, 42, "sum weights less than eta")
	ErrSliceLengthMismatch                      = errors.Register(ModuleName, 43, "slice length mismatch")
	// ErrNonceAlreadyFulfilled                    = errors.Register(ModuleName, 44, "nonce already fulfilled")
	ErrNonceStillUnfulfilled                     = errors.Register(ModuleName, 45, "nonce still unfulfilled")
	ErrTopicCreatorNotEnoughDenom                = errors.Register(ModuleName, 46, "topic creator does not have enough denom")
	ErrSignatureVerificationFailed               = errors.Register(ModuleName, 47, "signature verification was failed")
	ErrTopicRegistrantNotEnoughDenom             = errors.Register(ModuleName, 48, "topic registrant does not have enough denom")
	ErrInsufficientDelegateStakeToRemove         = errors.Register(ModuleName, 49, "insufficient delegate stake to remove")
	ErrTopicMempoolAtCapacity                    = errors.Register(ModuleName, 50, "topic mempool at capacity")
	ErrReceivedZeroAmount                        = errors.Register(ModuleName, 51, "received zero amount")
	ErrInvalidValue                              = errors.Register(ModuleName, 52, "invalid value")
	ErrQueryTooLarge                             = errors.Register(ModuleName, 53, "query is too large")
	ErrFailedToSerializePayload                  = errors.Register(ModuleName, 54, "failed to serialize payload")
	ErrNoValidBundles                            = errors.Register(ModuleName, 55, "no valid bundles found")
	ErrInvalidReward                             = errors.Register(ModuleName, 56, "invalid reward")
	ErrCantSelfDelegate                          = errors.Register(ModuleName, 57, "cant self delegate")
	ErrValidationVersionEmpty                    = errors.Register(ModuleName, 58, "version cannot be empty")
	ErrValidationVersionTooLong                  = errors.Register(ModuleName, 59, "version length cannot exceed 32 characters")
	ErrValidationMustBeBetweenZeroAndOne         = errors.Register(ModuleName, 61, "value must be between 0 and 1")
	ErrValidationMustBeGreaterthanZero           = errors.Register(ModuleName, 62, "value must be greater than 0")
	ErrEmptyArray                                = errors.Register(ModuleName, 63, "empty array")
	ErrStakeRemovalNotFound                      = errors.Register(ModuleName, 64, "No stake removal found")
	ErrInvariantFailure                          = errors.Register(ModuleName, 65, "invariant failure")
	ErrIntegerUnderflowReputerStakeAuthority     = errors.Register(ModuleName, 66, "integer underflow for reputer stake authority")
	ErrWorkerNonceWindowNotAvailable             = errors.Register(ModuleName, 67, "worker nonce window not available")
	ErrReputerNonceWindowNotAvailable            = errors.Register(ModuleName, 68, "reputer nonce window not available")
	ErrNoValidInferences                         = errors.Register(ModuleName, 69, "no valid inferences found")
	ErrNoValidReputations                        = errors.Register(ModuleName, 70, "no valid reputations found")
	ErrInvalidWorkerData                         = errors.Register(ModuleName, 71, "worker data validation is failed")
	ErrInvalidReputerData                        = errors.Register(ModuleName, 72, "reputer data validation is failed")
	ErrDataSenderNotEnoughDenom                  = errors.Register(ModuleName, 73, "data sender does not have enough denom")
	ErrGroundTruthLagTooBig                      = errors.Register(ModuleName, 74, "ground truth lag too big for epoch length")
	ErrUnfulfilledNonceNotFound                  = errors.Register(ModuleName, 75, "unfulfilled nonce not found")
	ErrNotFound                                  = errors.Register(ModuleName, 76, "not found")
	ErrNoValidForecastElements                   = errors.Register(ModuleName, 77, "no valid forecast elements found")
	ErrCantUpdateEmaMoreThanOncePerWindow        = errors.Register(ModuleName, 78, "cannot update EMA more than once per window")
	ErrNoInferencesToInsert                      = errors.Register(ModuleName, 79, "no inferences to insert")
	ErrNoQualifiedInferers                       = errors.Register(ModuleName, 80, "no qualified inferers found for this topic")
	ErrNotPermittedToUpdateTopicWhitelist        = errors.Register(ModuleName, 81, "not permitted to update topic whitelist")
	ErrNotPermittedToCreateTopic                 = errors.Register(ModuleName, 82, "not permitted to create topic")
	ErrNotPermittedToSubmitWorkerPayload         = errors.Register(ModuleName, 83, "not permitted to submit worker payload")
	ErrNotPermittedToSubmitReputerPayload        = errors.Register(ModuleName, 84, "not permitted to submit reputer payload")
	ErrNotPermittedToUpdateParams                = errors.Register(ModuleName, 85, "not permitted to update params")
	ErrNotPermittedToUpdateGlobalWhitelist       = errors.Register(ModuleName, 86, "not permitted to update global whitelist")
	ErrNotPermittedToUpdateTopicCreatorWhitelist = errors.Register(ModuleName, 87, "not permitted to update topic creator whitelist")
	ErrNotPermittedToUpdateTopicWorkerWhitelist  = errors.Register(ModuleName, 88, "not permitted to update topic worker whitelist")
	ErrNotPermittedToUpdateTopicReputerWhitelist = errors.Register(ModuleName, 89, "not permitted to update topic reputer whitelist")
	ErrNotPermittedToAddStake                    = errors.Register(ModuleName, 90, "not permitted to add stake")
	ErrNotPermittedToUpdateWhitelistAdmins       = errors.Register(ModuleName, 91, "not permitted to update whitelist admins")
	ErrMaxWhitelistInputArrayLengthExceeded      = errors.Register(ModuleName, 92, "max whitelist input array length exceeded")
	ErrTopicAlreadyActive                        = errors.Register(ModuleName, 93, "topic already active")
	ErrTopicCannotBeActivated                    = errors.Register(ModuleName, 94, "topic cannot be activated")
	ErrInvalidLabelName                          = errors.Register(ModuleName, 95, "invalid label name")
	// ErrLabelNotInWhitelist is raised when a worker submits a label that is
	// not in the topic's label_whitelist (post-canonicalization). Returned as
	// part of InputInference.ValidateWithLimits.
	ErrLabelNotInWhitelist = errors.Register(ModuleName, 96, "label is not in the topic's label whitelist")
	// ErrTooManyLabelsPerSubmission is raised when a worker submits more
	// labels than the configured per-topic cap.
	ErrTooManyLabelsPerSubmission = errors.Register(ModuleName, 97, "too many labels in one submission (exceeds per-topic cap)")
	// ErrEpochLabelRegistryEmpty is raised at CloseWorkerNonce when the
	// active set produced zero surviving labels for a MULTI-output topic.
	// This normally indicates no qualifying inferers and is accompanied by
	// the usual empty-active-set handling upstream.
	ErrEpochLabelRegistryEmpty = errors.Register(ModuleName, 98, "epoch label registry is empty: no active inferers contributed labels")
	// ErrInvalidTopicUpdate is raised when UpdateTopic is called with a change
	// to an immutable field (e.g. case_sensitive). The msgserver builds the
	// updatedTopic from the existing topic, so this error surfaces only if a
	// caller bypasses that by constructing an updatedTopic directly.
	ErrInvalidTopicUpdate = errors.Register(ModuleName, 99, "invalid topic update")
	// ErrEpochLabelRegistrySaturated is raised when registering a new label
	// would exceed Params.MaxEpochLabelRegistrySize for a (topic, nonce)
	// registry. Existing labels remain idempotent at the cap.
	ErrEpochLabelRegistrySaturated = errors.Register(ModuleName, 100, "epoch label registry is saturated")
	// ErrTopicMaxTopInferersToRewardTooBig is raised when a topic is created or
	// updated with a per-topic max_top_inferers_to_reward greater than the
	// global Params.MaxTopInferersToReward, which is the ceiling for the
	// per-topic value.
	ErrTopicMaxTopInferersToRewardTooBig = errors.Register(ModuleName, 101, "topic max_top_inferers_to_reward exceeds the global maximum")
	// ErrTopicMaxTopInferersToRewardTooSmall is raised when a topic is created or
	// updated with a non-zero max_top_inferers_to_reward below the global
	// Params.MinTopInferersToReward.
	ErrTopicMaxTopInferersToRewardTooSmall = errors.Register(ModuleName, 102, "topic max_top_inferers_to_reward is below the global minimum")
	// ErrDuplicateActorInValueBundle is raised when a value bundle names the
	// same worker or forecaster more than once in a slice keyed by that actor.
	ErrDuplicateActorInValueBundle                  = errors.Register(ModuleName, 103, "duplicate actor in value bundle")
	ErrNotPermittedToSubmitForecasterPayload        = errors.Register(ModuleName, 104, "not permitted to submit forecaster payload")
	ErrNotPermittedToUpdateTopicForecasterWhitelist = errors.Register(ModuleName, 105, "not permitted to update topic forecaster whitelist")
	// ErrBlockedOwnerAddress is raised when a node registers or transfers ownership
	// to an address that the bank module blocks from receiving funds.
	ErrBlockedOwnerAddress = errors.Register(ModuleName, 106, "owner address is blocked from receiving funds")
)
