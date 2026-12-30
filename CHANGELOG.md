<!--
Guiding Principles:

Changelogs are for humans, not machines.
There should be an entry for every single version.
The same types of changes should be grouped.
Versions and sections should be linkable.
The latest version comes first.
The release date of each version is displayed.
Mention whether you follow Semantic Versioning (we do at and after v1.0.0).

Usage:

Change log entries are to be added to the Unreleased section
under the appropriate stanza (see below).
Each entry should ideally include the Github issue or PR reference.

The issue numbers will later be link-ified during the
release process so you do not have to worry about including
a link manually, but you can if you wish.

Types of changes (Stanzas):

* __Added__ for new features.
* __Changed__ for changes in existing functionality that did not aim to resolve bugs.
* __Deprecated__ for soon-to-be removed features.
* __Removed__ for now removed features.
* __Fixed__ for any bug fixes that did not threaten user funds or chain continuity.
* __Security__ for any bug fixes that did threaten user funds or chain continuity.

Breaking changes affecting client, API, and state should be mentioned in the release notes.

Ref: https://keepachangelog.com/en/1.0.0/
Ref: https://github.com/osmosis-labs/osmosis/blob/main/CHANGELOG.md
-->

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html) for all versions `v1.0.0` and beyond (still considered experimental prior to v1.0.0).

## vX.Y.Z - TEMPLATE

### Added

### Changed

### Deprecated

### Removed

### Fixed

### Security

### API Breaking Changes

#### Removed

#### Added 

#### Changed

# [Unreleased]

### Added

### Changed

### Deprecated

### Removed

### Fixed

### Security

### API Breaking Changes

#### Removed

#### Added 

#### Changed

# [Released]

# v0.19.0

### Added

### Changed

### Deprecated

### Removed

### Fixed

### Security

* [#1061](https://github.com/allora-network/allora-chain/pull/1061)  Bump `github.com/cometbft/cometbft` from `v0.38.26` to `v0.38.27` to fix [GHSA-xhmq-g59g-c4cv](https://github.com/cometbft/cometbft/security/advisories/GHSA-xhmq-g59g-c4cv) (weighted median equality bug in BFT time allowing a sub-1/3 validator to halt the chain).
* [#1061](https://github.com/allora-network/allora-chain/pull/1061) Backport Cosmos SDK [GHSA-m5cv-cwvp-25hg](https://github.com/cosmos/cosmos-sdk/security/advisories/GHSA-m5cv-cwvp-25hg) (`timeout_height` TOCTOU in `CheckTx`/`ReCheckTx` ante handling): reject transactions during `CheckTx` and `ReCheckTx` whose non-zero `timeout_height` equals the last committed block height, preventing expired transactions from filling subsequent blocks without paying fees.
* [#1061](https://github.com/allora-network/allora-chain/pull/1061) Reject bank-blocked addresses as node `Owner` in `Register` and `TransferActorOwnership` (`ErrBlockedOwnerAddress`), and keep monthly reputer and topic reward counters on the planned amounts in `EmitRewards` even when a payout fails. State-machine breaking: changes transaction validation and `MonthlyReputerRewards` state updates on payout failures; no store migration required.

### API Breaking Changes

#### Removed

#### Added

#### Changed

# v0.18.0

### Added

* [#1036](https://github.com/allora-network/allora-chain/pull/1036) `scripts/check_proposer_priorities.sh` compares the proposer priorities that RPC endpoints report at one height and lists the validators that differ, to find nodes whose priorities diverged after state sync.
* [#1011](https://github.com/allora-network/allora-chain/pull/1011) `admission_outcome` (`PAYLOAD_ADMISSION_OUTCOME_*`) on the three insert-payload events; new `EventInferenceEvictedFromActiveSet`, `EventForecastEvictedFromActiveSet`, `EventReputerLossEvictedFromActiveSet` and `EventReputerSubmissionRetired` events.
* [#968](https://github.com/allora-network/allora-chain/pull/968) Per-topic `max_top_inferers_to_reward`, required within the global range, with migration v16
* [#969](https://github.com/allora-network/allora-chain/pull/969) New global `min_top_inferers_to_reward` as the floor for the per-topic inferer cap (default `5`)
* [#1005](https://github.com/allora-network/allora-chain/pull/1005) `nonce`, the epoch nonce, on every `emissions.v10` event that carries the epoch under `block_height` or `nonce_block_height` (listed under Deprecated), and on the `Get{Worker,Reputer}SubmissionWindowStatus` responses
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `nonce`, the epoch nonce the reward distribution belongs to, on `EventDelegateRewardShareUpdated` and `EventDelegateRewardDistributed`
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `EventTopicWeightUpdatedAfterStakeChange`, with the same payload as `EventTopicWeightUpdated`, emitted when a stake change recomputes the topic weight; `EventTopicWeightUpdated` now only comes from the epoch path
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `topic_stake`, the topic's total stake after the change, on `EventAddStake` and `EventRemoveStake`
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `reason` (why the status changed), `weight` (the topic's weight in the decision) and `min_weight` (the global `MinTopicWeight` param in force) on `EventTopicStatusChanged`
* [#1015](https://github.com/allora-network/allora-chain/pull/1015) `threshold_weight` on `EventTopicStatusChanged`, the weight the decision was measured against: `MinTopicWeight`, the block's lowest weight, the challenger's weight on an eviction, or zero when no comparison happened; when a full block's slot was at stake `weight` is the value that comparison used
* [#1015](https://github.com/allora-network/allora-chain/pull/1015) `REACTIVATION_ERROR` on `TopicStatusChangeReason`, for a topic inactivated because its reactivation attempt returned an error; `REACTIVATION_FAILED` now only means the topic lost the comparison for a full block's slot
* [#1030](https://github.com/allora-network/allora-chain/pull/1030) `EVICTED_BY_EQUAL_WEIGHT` on `TopicStatusChangeReason`, for a topic evicted from a full active set by a challenger with the same weight; `EVICTED_BY_HIGHER_WEIGHT` now only means the challenger's weight was strictly higher
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `EventRewardPayoutFailed`, emitted per actor when paying a topic participant's reward fails, carrying `topic_id`, the reward `nonce`, `address`, `actor_type`, `amount` and the failure `reason`
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `WORKER_INFO_LOOKUP`, `ACCOUNT_SEND` and `NEGATIVE_REWARD` on `RewardPayoutFailureReason`; `EventRewardPayoutFailed` is now emitted for every payout failure where the actor is not paid
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `EventTopicRewardForfeited`, emitted when a topic's reward goes back to the ecosystem account, carrying `topic_id`, the just-ended `epoch`, the `reason` (`NO_REWARD_NONCE`, `NONCE_READ_FAILED` or `DISTRIBUTION_FAILED`) and `amount`, the integer coins moved to the ecosystem account (zero when the reward was under one unit and nothing moved); `reward_nonce`, the nonce whose settlement failed, is set only for `DISTRIBUTION_FAILED`. `NO_REWARD_NONCE` is normal operation, not a failure
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `EventNonceExpired`, emitted per unfulfilled nonce that leaves state without being fulfilled, carrying `topic_id`, the expired `nonce`, `actor_type` and the `reason` (`EVICTED_BY_CAP` when a new nonce pushes the list past the unfulfilled-request cap, `PRUNED_BY_AGE` when it ages past the retention threshold, `CLOSE_FAILED` when settlement of the nonce fails and the nonce is cleared in the close path)
* [#1007](https://github.com/allora-network/allora-chain/pull/1007) `labels` on `EventEpochLabelRegistryFrozen`: the frozen registry's label names in compact-id order (`labels[i]` has id `i+1`)
* [#1026](https://github.com/allora-network/allora-chain/pull/1026) `discarded_addresses` on `EventActiveForecastersSet`: the epoch's active forecasters whose forecasts the worker nonce close discarded
* [#1025](https://github.com/allora-network/allora-chain/pull/1025) Split the worker whitelist into sibling inferer (existing worker lists) and forecaster whitelists: global/topic lists, enable/disable msgs, queries, events, `create-topic` flag `enable_forecaster_whitelist`, and param `global_forecaster_whitelist_enabled` (default `true` for newly generated genesis).
* [#1047](https://github.com/allora-network/allora-chain/pull/1047) `new_revenue` and `source` (`TopicFundSource`) on `EventFundTopic`. Registration and data-sending fees emit it, as topic creation and `FundTopic` already did. Events from before this upgrade have neither attribute. `ParseTypedEvent` leaves `new_revenue` nil, so callers use `IsNil` and treat it as unknown, and `source` decodes as `TOPIC_FUND_SOURCE_UNSPECIFIED`. A zero total emitted after this upgrade is a present, non-nil zero.

### Changed

* Enable IAVL async pruning by bumping `cosmossdk.io/store` to v1.1.2. Version deletes move off the ABCI Commit path onto a background goroutine. `allorad prune` reloads the stores in synchronous mode so the command still waits for those deletes to finish. `cosmossdk.io/log` and `cosmossdk.io/math` stay on the versions already used by the chain.
* The module, CI, release builds, and chain images pin Go 1.26.11. The language line remains 1.26.0 and the toolchain floor is 1.26.11.
* [#1046](https://github.com/allora-network/allora-chain/pull/1046) The module, CI, release builds, and chain images pin Go 1.26.10. The language line is 1.26.0 and the toolchain floor is 1.26.10. `golangci-lint` moves to v2.15.0, which can load that toolchain.
* [#1045](https://github.com/allora-network/allora-chain/pull/1045) Investors, preseed, and team stay fully locked for 18 emissions months. Month 18 unlocks half of each bucket, then one thirty-sixth of the bucket unlocks each month, and the buckets are fully unlocked at month 36.
* [#968](https://github.com/allora-network/allora-chain/pull/968) The global `max_top_inferers_to_reward` now rejects zero and serves as the live ceiling for the per-topic cap; score-history retention still uses the global value.
* [#1004](https://github.com/allora-network/allora-chain/pull/1004) `EmitNewActorScoresSetEvent` no longer takes a height: `EventScoresSet` always carried the epoch nonce from the scores, and two callers passed the current block height, which was ignored.
* [#1026](https://github.com/allora-network/allora-chain/pull/1026) `addresses` on `EventActiveForecastersSet` lists only the forecasters whose forecasts were stored for the epoch; it used to list every active forecaster, including those whose forecasts the close discarded.
* [#1011](https://github.com/allora-network/allora-chain/pull/1011) Additive API change: `types.EmitNewInsert{Inferer,Forecaster,Reputer}PayloadEvent` and their `New*EventBase` constructors take a `PayloadAdmissionOutcome`; `AppendForecast` and `AppendReputerLoss` return it.
* [#1025](https://github.com/allora-network/allora-chain/pull/1025) `InsertWorkerPayload` now gates inferences via the worker (inferer) whitelist and forecasts via the forecaster whitelist; a bundle that carries both is rejected unless the actor holds both permissions. `enable_forecaster_whitelist` is an independent opt-in on `CreateNewTopic` (default `false`, like `enable_worker_whitelist`/`enable_reputer_whitelist`), so new topics created without the flag have ungated forecasts even when `enable_worker_whitelist` is set. The `create-topic` CLI gains a new required positional arg for the flag.
* [#1047](https://github.com/allora-network/allora-chain/pull/1047) `Register`, `InsertWorkerPayload` and `InsertReputerPayload` emit the action, then `EventFundTopic`, then any funding-caused `EventTopicStatusChanged`. A zero `FundTopic` still emits `EventFundTopic` for the unchanged total. A zero registration, data-sending, or create-topic fee does not emit one and does not write a revenue entry.

### Deprecated

* [#1025](https://github.com/allora-network/allora-chain/pull/1025) The `CanSubmitWorkerPayload` query and keeper check are deprecated in favor of `CanSubmitInferencePayload`, which runs the same topic-worker → global-worker → global-actor chain. The `can-submit-worker-payload` command and RPC remain functional.
* [#1005](https://github.com/allora-network/allora-chain/pull/1005) Epoch-nonce fields superseded by `nonce`, still emitted with the same value: `block_height` on `EventScoresSet`, `EventRewardsSettled`, `EventListeningCoefficientsSet`, `Event{Inferer,Forecaster,NaiveInferer}NetworkRegretSet`, `EventTopicInitialRegretSet`, `EventTopicInitialEmaScoreSet`, `EventRegretStdNormSet` and `Event{Inferer,Forecaster}WeightsSet`, where the name collides with the inclusion height other events report; `nonce_block_height` on `EventForecastTaskScoreSet`, `EventActive{Reputers,Inferers,Forecasters}Set`, `EventNetworkInference{Inferer,Forecaster}{Weights,RegretsUsed}Set`, `Event{Worker,Reputer}SubmissionWindow{Opened,Closed}` and `EventEpochLabelRegistryFrozen`; `current_nonce_block_height` on the `Get{Worker,Reputer}SubmissionWindowStatus` responses
* [#1005](https://github.com/allora-network/allora-chain/pull/1005) `block_height` on `EventWorkerLastCommitSet`, `EventReputerLastCommitSet`, `EventEcosystemTokenMintSet` and `EventRewardCurrentBlockEmission`, which only repeats the height of the block the event is emitted in; still emitted
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `block_height` on `EventPreviousPercentageRewardToStakedReputersSet`, which only repeats the height of the block the event is emitted in; still emitted

### Removed

* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `DeleteUnfulfilledWorkerNonces` and `DeleteUnfulfilledReputerNonces`, which no production path called.

### Fixed

* [#1008](https://github.com/allora-network/allora-chain/pull/1008) Fix `Simulate` under-reporting gas by ~31% on the feemarket fee path (fee handling no-ops in simulation), which caused out-of-gas on standard txs; compensation is simulate-only, deliver gas unchanged.
* [#1000](https://github.com/allora-network/allora-chain/pull/1000) Fix bug on accumulated topic weight sum which could drift when unstaking from an inactive topic.
* [#1002](https://github.com/allora-network/allora-chain/pull/1002) Fix epoch-end topic reactivation bookkeeping: a refused reschedule now fully inactivates the topic instead of leaving it in the active set without a schedule, so its weight is not double-counted on a later activation. Migration fixes potential misalignment.
* [#993](https://github.com/allora-network/allora-chain/pull/993) Open the reputer submission window at the end of the reveal epoch, and retire only the closing nonce's reputer submissions when closing it, fixing a permanent loss of network losses and rewards on fractional-lag topics.
* [#1003](https://github.com/allora-network/allora-chain/pull/1003) Topic creation now emits its events in order — create, whitelist gates, fee — with the creation fee reported as `EventFundTopic` (creator as funder). Gate enable/disable emits once per state transition, and zero-fee payments skip no-op bank writes but still attempt activation.
* [#1012](https://github.com/allora-network/allora-chain/pull/1012) When the worker nonce closes, drop a forecast left with fewer than two inferers in the active set. A new forecast that names the same inferer twice is rejected. A forecast already stored is still accepted.
* [#1011](https://github.com/allora-network/allora-chain/pull/1011) Restore `EventInsertInfererPayload` for not-admitted submissions and `EventInsertForecasterPayload` for fully-filtered forecasts (regression from #942 in v0.17.0).
* [#1051](https://github.com/allora-network/allora-chain/pull/1051) `EventTopicFeeRevenueDripped` reports `drip_amount` as `old_revenue - new_revenue`, the revenue the drip actually removed. It was truncated from the fractional drip separately, so on a fractional drip it was one unit below the difference between the event's own `old_revenue` and `new_revenue`; when the drip exceeded the whole revenue and the new revenue was clamped to zero, it reported the whole computed drip instead of the revenue removed.

### Security

* [#1035](https://github.com/allora-network/allora-chain/pull/1035) `FindTopNByScoreDesc` orders equal scores by `sha256(seed || address)` under a stable sort. It drew random numbers inside the sort comparator, so the winner of a tie depended on the order in which Go's sort algorithm compares elements, which can differ between Go releases and split validators built with different Go versions. State-machine breaking: a tie can resolve to a different inferer.
* [#980](https://github.com/allora-network/allora-chain/pull/980) Patch a fast-node cache/commit race in `iavl` that caused `AppHash` divergence: the ecosystem treasury account is deleted every block at zero balance, and a concurrent balance query during commit could read its value one block stale, minting the wrong amount and forking the node. Points `iavl` at `github.com/allora-network/iavl` (`v1.2.6` + backport of [cosmos/iavl#1142](https://github.com/cosmos/iavl/pull/1142)). Not consensus-breaking; no migration required.
* [#1013](https://github.com/allora-network/allora-chain/pull/1013) Reject duplicate actor entries in reputer value bundles at submission, and keep the first one-out-inferer row per forecaster at nonce close and before reputer scoring, so the order of the values extracted for scoring no longer depends on the sort implementation.

### API Breaking Changes

#### Removed

#### Added

* [#1015](https://github.com/allora-network/allora-chain/pull/1015) `types.EmitNewTopicRewardForfeitedEvent` and its `types.NewTopicRewardForfeitedEventBase` constructor, whose `amount` is a `cosmos.Int`.

#### Changed

* [#1004](https://github.com/allora-network/allora-chain/pull/1004) `types.EmitNewActorScoresSetEvent` drops its unused `blockHeight` parameter; callers passing a height no longer compile.
* [#1051](https://github.com/allora-network/allora-chain/pull/1051) `types.EmitNewTopicFeeRevenueDrippedEvent` and `types.NewTopicFeeRevenueDrippedEventBase` drop their `dripAmount` parameter, which is now derived from `oldRevenue - newRevenue`; callers passing it no longer compile.
* [#1015](https://github.com/allora-network/allora-chain/pull/1015) `types.EmitNewTopicStatusChangedEvent` and `types.NewTopicStatusChangedEventBase` take `reason`, `weight`, `minWeight` and `thresholdWeight`.
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `types.EmitNewAddStakeEvent`, `types.EmitNewRemoveStakeEvent`, `types.NewAddStakeEventBase` and `types.NewRemoveStakeEventBase` take `topicStake`.
* [#1009](https://github.com/allora-network/allora-chain/pull/1009) `types.EmitNewDelegateRewardShareUpdatedEvent`, `types.EmitNewDelegateRewardDistributedEvent`, `types.NewDelegateRewardShareUpdatedEventBase` and `types.NewDelegateRewardDistributedEventBase` take `nonce`.
* [#1007](https://github.com/allora-network/allora-chain/pull/1007) `types.EmitNewEpochLabelRegistryFrozenEvent` and `types.NewEpochLabelRegistryFrozenEventBase` take `labels` in place of `registrySize`, which is derived from `labels`.
* [#1026](https://github.com/allora-network/allora-chain/pull/1026) `types.EmitNewActiveForecastersSetEvent` and `types.NewActiveForecastersSetEventBase` take `discardedAddresses`.
* [#1015](https://github.com/allora-network/allora-chain/pull/1015) `TopicKeeper.InactivateTopic` takes `reason`, `weight`, `minWeight` and `thresholdWeight`; `TopicKeeper.ActivateTopic` takes `reason`, `weight` and `minWeight`; `TopicKeeper.AttemptTopicReactivation` takes `weight` and `minWeight`.
* [#1015](https://github.com/allora-network/allora-chain/pull/1015) `BankingKeeper.MoveCoinsFromAlloraRewardsToEcosystem` returns the `cosmos.Int` amount it moved along with its error.
* [#1047](https://github.com/allora-network/allora-chain/pull/1047) `types.EmitNewFundTopicEvent` and `types.NewFundTopicEventBase` take `newRevenue` and `source`. `TopicKeeper.AddTopicFeeRevenue` returns the stored total.

# v0.17.0

### Added

### Changed

* [#945](https://github.com/allora-network/allora-chain/pull/945) Fix parameter advertising in autocli
* [#946](https://github.com/allora-network/allora-chain/pull/946) Fix dry-run and auto-gas issues. Add keyring simulation
* [#949](https://github.com/allora-network/allora-chain/pull/949) Increase p_norm available range

### Deprecated

* [#957](https://github.com/allora-network/allora-chain/pull/957) Deprecated `types.NewInputReputerValueBundleFromInput`; use `types.NewReputerValueBundleFromInput`.

### Removed

### Fixed

* [#964](https://github.com/allora-network/allora-chain/pull/964) Clamp `Dec` magnitudes in emissions events to keep event payloads compact.

### Security

### API Breaking Changes

#### Removed

* [#957](https://github.com/allora-network/allora-chain/pull/957) Removed `types.NewInferenceFromInput`, `types.NewInferenceForecastBundleFromInput`, and `types.NewWorkerDataBundleFromInput`. Clients build the `Input*` types directly and sign the `InputInferenceForecastBundle`.
* [#947](https://github.com/allora-network/allora-chain/pull/947), [#956](https://github.com/allora-network/allora-chain/pull/956) Removed the v10 event messages `emissions.v10.EventNetworkInferences` and `emissions.v10.EventOutlierResistantNetworkInferences`. Both are superseded by `emissions.v10.EventNetworkInferenceBundle` with an `outlier-resistant` flag (see API Breaking Changes → Changed).

#### Added

#### Changed

* [#947](https://github.com/allora-network/allora-chain/pull/947) Renamed the v10 worker latest-inference query: gRPC `GetWorkerLatestInferenceByTopicId` → `GetWorkerLatestInputInferenceByTopicId`, REST `/emissions/v10/topics/{topic_id}/workers/{worker_address}/latest_inference` → `.../latest_input_inference`. Returns an `InputInference` instead of a dense `Inference`; gRPC/REST/CLI clients must update.
* [#957](https://github.com/allora-network/allora-chain/pull/957) Renamed and retyped keeper methods for network inferences: `InsertNetworkInferences` → `InsertNetworkInferenceBundle`, `InsertOutlierResistantNetworkInferences` → `InsertOutlierResistantNetworkInferenceBundle`, and `GetNetworkInferences` / `GetOutlierResistantNetworkInferences` now take/return `types.NetworkInferenceBundle` instead of `types.ValueBundle`. `GetOutlierResistantNetworkInferences` also now takes a `types.Topic` (previously `topicId`) and errors on multi-label topics.
* [#947](https://github.com/allora-network/allora-chain/pull/947) Extended v10 `CreateNewTopic` and `UpdateTopic` with label registry fields (`max_labels_per_submission`, `label_whitelist`, `label_default_value`), and updated the corresponding AutoCLI `create-topic`/`update-topic` positional arguments.
* [#942](https://github.com/allora-network/allora-chain/pull/942) gRPC/REST query `GetLatestNetworkInferencesOutlierResistant` now returns `InvalidArgument` for multi-label (`TOPIC_OUTPUT_ARITY_MULTI`) topics and `NotFound` for unknown topics, matching `GetNetworkInferencesAtBlockOutlierResistant`. Previously it returned `OK` with an empty bundle (nonce 0) in both cases.
* [#947](https://github.com/allora-network/allora-chain/pull/947) Consolidated the network-inference event stream. The chain now emits a single `emissions.v10.EventNetworkInferenceBundle` for both regular and outlier-resistant network inferences, distinguished by the `outlier_resistant` bool field, replacing the separate v9 events `emissions.v9.EventNetworkInferences` and `emissions.v9.EventOutlierResistantNetworkInferences`. Indexers/subscribers must subscribe to `emissions.v10.EventNetworkInferenceBundle` and branch on `outlier_resistant`; after the upgrade the v9 event types are no longer emitted.

# v0.16.0

### Added

### Changed

* [#910](https://github.com/allora-network/allora-chain/pull/910) Regret norm to use MAD + adjust quantiles
* [#919](https://github.com/allora-network/allora-chain/pull/919) Keeper refactor + upgrade testing improvements

### Deprecated

### Removed

### Fixed

### Security

### API Breaking Changes

#### Removed

#### Added 

#### Changed


# v0.15.1

### Added

### Changed

### Deprecated

### Removed

### Fixed

* [#842](https://github.com/allora-network/allora-chain/pull/842) Cover against all listening coefficients being zero

### Security

* [#903](https://github.com/allora-network/allora-chain/pull/903) Fix CometBFT [GHSA-c32p-wcqj-j677](https://github.com/cometbft/cometbft/security/advisories/GHSA-c32p-wcqj-j677) vulnerability

### API Breaking Changes

#### Removed

#### Added

#### Changed


# v0.15.0

### Added

* [#851](https://github.com/allora-network/allora-chain/pull/851) Enforce recommended settings
* [#835](https://github.com/allora-network/allora-chain/pull/835): Introduce the `x/scheduler` module to manage tasks scheduling
* [#831](https://github.com/allora-network/allora-chain/pull/831) Allow topic creators to update topic configs
* [#893](https://github.com/allora-network/allora-chain/pull/893) Make `c_norm` editable per topic and add migration v13
* [#896](https://github.com/allora-network/allora-chain/pull/896) New queries on open submission windows
* [#892](https://github.com/allora-network/allora-chain/pull/892) Ability for an actor to transfer ownership

### Changed

* [#893](https://github.com/allora-network/allora-chain/pull/893) Move `c_norm` from being *used* as a global param to being a per-topic `Topic` field (keep deprecated `Params.c_norm` for client backwards compatibility)

### Deprecated

### Removed

### Fixed

* [#871](https://github.com/allora-network/allora-chain/pull/871) Remove recover from Begin/EndBlockers, align mint/emissions
* [#876](https://github.com/allora-network/allora-chain/pull/876) Fix jagged OOIF matrix for events containing value bundle
* [#894](https://github.com/allora-network/allora-chain/pull/894) Fix potential active topic set issue

### Security

* [#877](https://github.com/allora-network/allora-chain/pull/877) Upgrade Comet v0.38.19

### API Breaking Changes

#### Removed

#### Added 

#### Changed


# v0.14.1

### Added

### Changed

### Deprecated

### Removed

### Fixed

### Security

* [#903](https://github.com/allora-network/allora-chain/pull/903) Fix CometBFT [GHSA-c32p-wcqj-j677](https://github.com/cometbft/cometbft/security/advisories/GHSA-c32p-wcqj-j677) vulnerability

### API Breaking Changes

#### Removed

#### Added

#### Changed


# v0.14.0

### Added

* [#887](https://github.com/allora-network/allora-chain/pull/887) Mint foundation coins

### Changed

### Deprecated

### Removed

### Fixed

### Security

### API Breaking Changes

#### Removed

#### Added

#### Changed


# v0.13.0

### Added

### Changed

### Deprecated

### Removed

### Fixed

* [#883](https://github.com/allora-network/allora-chain/pull/883) Tokenomics adjustments, Upgrade Comet v0.38.19, Cleaner BeginBlocker/EndBlocker 

### Security

### API Breaking Changes

#### Removed

#### Added 

#### Changed


# v0.12.4

### Added

### Changed

### Deprecated

### Removed

### Fixed

* [#859](https://github.com/allora-network/allora-chain/pull/859) Fix OR-NIs event emission + use optimized bundle event
* [#863](https://github.com/allora-network/allora-chain/pull/863) Add missing stake related events

### Security

### API Breaking Changes

#### Removed

#### Added 

#### Changed

# v0.12.3

### Added

### Changed

### Deprecated

### Removed

### Fixed

* [#857](https://github.com/allora-network/allora-chain/pull/857) Apply an upper boundary to open reputer submission window event

### Security

### API Breaking Changes

#### Removed

#### Added 

#### Changed

# v0.12.2

### Added

* [#823](https://github.com/allora-network/allora-chain/pull/823) Pruning metric and event
* [#834](https://github.com/allora-network/allora-chain/pull/834) Add outlier resistant network inferences event
* [#854](https://github.com/allora-network/allora-chain/pull/854) Add EmissionInfo event
* [#850](https://github.com/allora-network/allora-chain/pull/850) Add missing events
* [#855](https://github.com/allora-network/allora-chain/pull/855) Add new actor window queries

### Changed

### Deprecated

### Removed

### Fixed

[#846](https://github.com/allora-network/allora-chain/pull/846) Use v5 in mint module autocli txs

### Security

* [#849](https://github.com/allora-network/allora-chain/pull/849) Fix [GHSA-p22h-3m2v-cmgh](https://github.com/cosmos/cosmos-sdk/security/advisories/GHSA-p22h-3m2v-cmgh) `x/distribution` issue

### API Breaking Changes

#### Removed

#### Added 

#### Changed


# v0.12.1

### Added

### Changed

### Deprecated

### Removed

### Fixed

* [#821](https://github.com/allora-network/allora-chain/pull/821) Disable CGO in goreleaser to produce static binaries

### Security

### API Breaking Changes

#### Removed

#### Added

#### Changed

# [Released]

# v0.12.0

### Added
* [#781](https://github.com/allora-network/allora-chain/pull/781) Enable pebbledb
* [#818](https://github.com/allora-network/allora-chain/pull/818) Emit new `EventNetworkInferences` event when closing worker nonce
* [#819](https://github.com/allora-network/allora-chain/pull/819) Mint module metrics + refactor on metric names

### Changed
* [#815](https://github.com/allora-network/allora-chain/pull/815) Refund ecosystem account when invalid topic to reward 
* [#777](https://github.com/allora-network/allora-chain/pull/777) Allow forecasts with unregistered inferers to proceed
* [#773](https://github.com/allora-network/allora-chain/pull/773) Update the topic's state and weight on RemoveStakes()

### Deprecated

### Removed

### Fixed
* [#799](https://github.com/allora-network/allora-chain/pull/799) Correct Monthly PreviousPercentageRewardToStakedReputers Calculation
* [#770](https://github.com/allora-network/allora-chain/pull/770) Allow delegate stake management after reputer unregister
* [#796](https://github.com/allora-network/allora-chain/pull/796) Make all math calculations deterministic

### Security

### API Breaking Changes

#### Removed

#### Added 

#### Changed

# v0.11.0

### Added

* [807](https://github.com/allora-network/allora-chain/pull/807) Add `v0.11.0` upgrade handler

### Changed

* [809](https://github.com/allora-network/allora-chain/pull/808) Update goreleaser.yml to new Ubuntu image

### Deprecated

### Removed

### Fixed

* [#803](https://github.com/allora-network/allora-chain/pull/803) Add reset/cleanup functions to defer in CloseReputerNonce
* [#804](https://github.com/allora-network/allora-chain/pull/804) Additional validations + use inferenceBlockheight in NetworkInferences
* [#805](https://github.com/allora-network/allora-chain/pull/805) An invalid bundle gets ignored on networkLoss calc

### Security

### API Breaking Changes

#### Removed

#### Added

#### Changed

# v0.10.0

### Added

* [#753](https://github.com/allora-network/allora-chain/pull/753) Add GRPC support to the testing localnet
* [#775](https://github.com/allora-network/allora-chain/pull/775) Pipe a "y" to key add command in l1_node.sh script
* [#783](https://github.com/allora-network/allora-chain/pull/783) Add API Breaking Changes section to CHANGELOG.md
* [#787](https://github.com/allora-network/allora-chain/pull/785) Bounded Dec: Utility functions to cap value to bounds
* [#797](https://github.com/allora-network/allora-chain/pull/797) Improve unit test logs

### Changed

* [#762](https://github.com/allora-network/allora-chain/pull/762) Worker node owner should get compensated, not sender of inferences
* [#766](https://github.com/allora-network/allora-chain/pull/766) Fix sort by weight instead of topic id. Remove excess sort logic
* [#776](https://github.com/allora-network/allora-chain/pull/776) Target weight: rm div by topic epochLength
* [#764](https://github.com/allora-network/allora-chain/pull/764) TopicRewardAlpha using weekly cadence
* [#769](https://github.com/allora-network/allora-chain/pull/769) Stored NetworkInferences instead of query-time. Removal of `GetLatestAvailableNetworkInferences`
* [#794](https://github.com/allora-network/allora-chain/pull/794) Optimize topic weights fetch and update flow
* [#737](https://github.com/allora-network/allora-chain/pull/737) Do not run NCalcEMA if already at same value

### Deprecated

### Removed
* [#793](https://github.com/allora-network/allora-chain/pull/793) Remove stress tests

### Fixed

* [#765](https://github.com/allora-network/allora-chain/pull/765) Fix rounding precision issues in mint module
* [#757](https://github.com/allora-network/allora-chain/pull/757) Incoming value limiting
* [#761](https://github.com/allora-network/allora-chain/pull/761) Fix close worker nonce boundaries
* [#760](https://github.com/allora-network/allora-chain/pull/760) Fix topic low-weight inactive topic weight vulnerability
* [#771](https://github.com/allora-network/allora-chain/pull/771) Fix reputer/worker window boundaries
* [#782](https://github.com/allora-network/allora-chain/pull/782) More efficient logging, added check-log-sprintf linter
* [#784](https://github.com/allora-network/allora-chain/pull/784) Optimize: do not recalc outlier-resistant network inferences if no outliers
* [#789](https://github.com/allora-network/allora-chain/pull/789) Fix natural logarithm undeterministic calculation

### Security

* [#756](https://github.com/allora-network/allora-chain/pull/756) Prevent ecosystem rewards after its supply hit
* [#758](https://github.com/allora-network/allora-chain/pull/758): Ensure pending stake removals are processed
* [#767](https://github.com/allora-network/allora-chain/pull/767) Fix [ISA-2025-001](https://github.com/cosmos/ibc-go/security/advisories/GHSA-4wf3-5qj9-368v)

### API Breaking Changes

#### Removed

* [#769](https://github.com/allora-network/allora-chain/pull/769): `x/emissions` gRPC query `GetLatestAvailableNetworkInferences()`, use `GetLatestNetworkInferences()` instead
* [#769](https://github.com/allora-network/allora-chain/pull/769): `x/emissions` gRPC query `GetLatestAvailableNetworkInferencesOutlierResistant()` , use `GetLatestNetworkInferencesOutlierResistant()` instead

#### Added

#### Changed

# v0.9.0

### Added

### Changed

* [#747](https://github.com/allora-network/allora-chain/pull/747) New stdnorm calc + weights onchain

### Deprecated

### Removed

### Fixed

* [#748](https://github.com/allora-network/allora-chain/pull/748) Add nonce to rewards events

### Security

# v0.8.3

### Added

### Changed

### Deprecated

### Removed

### Fixed

* [#749](https://github.com/allora-network/allora-chain/pull/749) Prevent conversion failure wither cosmos legacy dec

### Security

# v0.8.2

### Added

* [#732](https://github.com/allora-network/allora-chain/pull/732) Update fuzzer with new whitelists tx

### Changed

### Deprecated

### Removed

### Fixed

### Security

* [#738](https://github.com/allora-network/allora-chain/pull/738) Sealing the sdk config
* [#744](https://github.com/allora-network/allora-chain/pull/744) Patch - Update CometBFT v0.38.17

## v0.8.1

### Added

### Changed

* [728](https://github.com/allora-network/allora-chain/pull/728) Remove unneccessary directories in go releaser CI build flow
* Update goreleaser.yml and disk cleanup [890617c](https://github.com/allora-network/allora-chain/commit/890617c28658371b8360b7474370c301d345d2f7) [cb2c1c5](https://github.com/allora-network/allora-chain/commit/cb2c1c528ade3b932e171b9b51ac4836835938eb)

### Deprecated

### Removed

### Fixed

### Security

## v0.8.0

### Added

* [#694](https://github.com/allora-network/allora-chain/pull/694) Make fuzzer whitelist aware
* [#708](https://github.com/allora-network/allora-chain/pull/708) Add Emission Enabled bolean flag to Mint Module
* [#703](https://github.com/allora-network/allora-chain/pull/703) Add outlier detection to inferences
* [#714](https://github.com/allora-network/allora-chain/pull/714) Add initialization of actors' EMA scores
* [#716](https://github.com/allora-network/allora-chain/pull/716) Add global workers, reputers, admins + bulk operations
* [#712](https://github.com/allora-network/allora-chain/pull/712) Apply sortition penalties based on liveness
* [#720](https://github.com/allora-network/allora-chain/pull/720) Add initial ema score generation queries and events
* [#732](https://github.com/allora-network/allora-chain/pull/732) Add whitelists transitions to fuzzer

### Changed

### Deprecated

### Removed

### Fixed

* [#702](https://github.com/allora-network/allora-chain/pull/702) Adjust score normalization to consider more scores samples
* [#699](https://github.com/allora-network/allora-chain/pull/699) Make install script manage new release assets naming
* [#704](https://github.com/allora-network/allora-chain/pull/704) Correct Discrepancies with Whitepaper modified reward fractions vs plain EMA
* [#700](https://github.com/allora-network/allora-chain/pull/700) Allow clients to unmarshall old transactions
* [#711](https://github.com/allora-network/allora-chain/pull/711) Set research-approved default module param values
* [#713](https://github.com/allora-network/allora-chain/pull/713) Proto generation keeps codec.go files

### Security

## v0.7.0

### Added

* [#634](https://github.com/allora-network/allora-chain/pull/634) Add events for listening coefficients and the computationally cheapest regrets
* [#678](https://github.com/allora-network/allora-chain/pull/678) Add optimistic execution + update CometBFT to v0.38.15
* [#663](https://github.com/allora-network/allora-chain/pull/663) Add whitelists for admins, topic creators, workers, and reputers. Create x/emissions v6 migration and chain upgrade v0.7.0
* [#654](https://github.com/allora-network/allora-chain/pull/654) Reorganize Linter Folder, add linter to check fuzzer state transition probabilities add to 100 percent. (Integrated as part of #653)
* [#685](https://github.com/allora-network/allora-chain/pull/685) Add burner permission to gov module
* [#627](https://github.com/allora-network/allora-chain/pull/627) Add fee market and fee grant module
* [#689](https://github.com/allora-network/allora-chain/pull/689) Add the `CircuitBreakerDecorator` to the `AnteHandler`
* [#697](https://github.com/allora-network/allora-chain/pull/697) Add upgrade guide to contributing.md
* [#694](https://github.com/allora-network/allora-chain/pull/694) Make fuzzer whitelist aware

### Changed

* [#670](https://github.com/allora-network/allora-chain/pull/670) Adjust topic initial regret initialization 
* [#652](https://github.com/allora-network/allora-chain/pull/652) Reduce code duplication, set local_testnet_upgrade_l1.sh using environment variables with local_testnet_l1.sh instead
* [#650](https://github.com/allora-network/allora-chain/pull/650) Make fuzzer setup run through every state transition once before fuzzing starts
* [#651](https://github.com/allora-network/allora-chain/pull/651) Refactor: Fuzzer rename invariants test to fuzz test
* [#653](https://github.com/allora-network/allora-chain/pull/653) Fuzzer Bugfixes, Allow User to Set Fuzzer Transition Probability Distribution
* [#686](https://github.com/allora-network/allora-chain/pull/686) CLI query commands alignment
* [#691](https://github.com/allora-network/allora-chain/pull/691/files) Fix number of inferers considered in the reward cycle
* [#693](https://github.com/allora-network/allora-chain/pull/693) Migration test updates

### Deprecated

### Removed

* [#680](https://github.com/allora-network/allora-chain/pull/680) Remove custom ProposalHandler

### Fixed

* [#683](https://github.com/allora-network/allora-chain/pull/683) Added new strategy for reputer listening coefficients
* [#668](https://github.com/allora-network/allora-chain/pull/668) Add stake nil amount validation + added tests + fixed other tests
* [#687](https://github.com/allora-network/allora-chain/pull/687) Fix reputer nonce submission boundaries
* [#690](https://github.com/allora-network/allora-chain/pull/690) Make investor token unlock amounts strictly monotonically increasing
* [#695](https://github.com/allora-network/allora-chain/pull/695) Mint module GenesisState, proto, and v3 no-op migration (follow-on PR to 690)
* [#698](https://github.com/allora-network/allora-chain/pull/698) Added docs to CONTRIBUTING.md; Fix `x/mint` version for query autocli; Fix `x/emissions` v6 migration such that `x/gov` actually gets burner permissions; Add props to whitelist-related return protos to ensure 

### Security

* [#682](https://github.com/allora-network/allora-chain/pull/682) Ensure IBC `MsgTransfer` funds are received

## v0.6.0

### Added

* [#624](https://github.com/allora-network/allora-chain/pull/624) Add `nurse` internal healthcheck service based on `pprof`.  See `health/README.md`.
* [#642](https://github.com/allora-network/allora-chain/pull/642) Add release signing keys
* [#648](https://github.com/allora-network/allora-chain/pull/648) Update emissions v5 migration to reset way more maps => complete cleanup of poisonously negative values

### Changed

* [#538](https://github.com/allora-network/allora-chain/pull/538) Refactor Inference Synthesis to use Functions instead of "Builder Pattern"
* [#625](https://github.com/allora-network/allora-chain/pull/625) Determine what percentage of rewards to pay to each topic based on time-based accumulation rather than instantaneously.
* [#684](https://github.com/allora-network/allora-chain/pull/684) Avoid duplication of ABCI methods ordering. 

### Fixed

* [#615](https://github.com/allora-network/allora-chain/pull/615) Improvement to merit-based sortition to enable more cycling through the crowd
* [#615](https://github.com/allora-network/allora-chain/pull/615) Fixed runaway regret calculation where large influx of workers would cause the regret to grow negatively without bound
* [#635](https://github.com/allora-network/allora-chain/pull/635) Fixed occasional nil pointer dereference bug when calling `GetNetworkInferences`. Also, actually filled in loss block height return value.

### Added

* [612](https://github.com/allora-network/allora-chain/pull/612) Load testnet state into local fork via in-place-testnet command 
* [688](https://github.com/allora-network/allora-chain/pull/688) Add the `evidence` module.

### Security

* [#603](https://github.com/allora-network/allora-chain/pull/603) Validate all Values for Correctness Prior to Storing them in the Keeper
* [#620](https://github.com/allora-network/allora-chain/pull/620) Add a static analyzer to detect non-deferred `.Close()` calls, improve migration error handling
* [#622](https://github.com/allora-network/allora-chain/pull/622) Add telemetry metrics on queries/txs

## v0.5.0

### Summary

1. Implement a fix for incomplete migration of topic fields from the v0.4.0 upgrade. 
2. Add additional RPC endpoint to allow for recalculating 
   the inflation rate / target emission rate more often than once per month.
3. Update to use rewardable topics as active topics instead of using them separately.
4. Other miscellaneous minor fixes

### Added

* [#584](https://github.com/allora-network/allora-chain/pull/584) Allow admins to force target emission recalculation on params update and via dedicated mint RPC endpoint
* [#592](https://github.com/allora-network/allora-chain/pull/592) Update to use rewardable topics as active topics and rename `PickChurnableActiveTopics` to `UpdateNoncesOfActiveTopics`
* [#602](https://github.com/allora-network/allora-chain/pull/602) Refactor: Fix query server proto v4 (refactors [#592](https://github.com/allora-network/allora-chain/pull/592))
* [#607](https://github.com/allora-network/allora-chain/pull/607) Add events for building research monitoring suite

### Fixed

* [#582](https://github.com/allora-network/allora-chain/pull/582) Additional topic fields validation
* [#587](https://github.com/allora-network/allora-chain/pull/587) Update Migration Tests to include NaN Initial Regrets Test
* [#590](https://github.com/allora-network/allora-chain/pull/590) Clear NaN in maps by deleting all map values during migration
* [#595](https://github.com/allora-network/allora-chain/pull/592) Emit inference and forecast score events in case of 1 actor
* [#596](https://github.com/allora-network/allora-chain/pull/596) EMA protection against NaN values
* [#598](https://github.com/allora-network/allora-chain/pull/598) Math Operations on NaNs Should Return Errors
* [#604](https://github.com/allora-network/allora-chain/pull/604) Migration: clean additional stores. Ensure record pruning on reward failure. Autocli fix of multi-reputer-stake function.

### Security

* [#588](https://github.com/allora-network/allora-chain/pull/588)  Add String Max Length Module Parameter, Enforce Max String Length on Creation of New Topics
* [#610](https://github.com/allora-network/allora-chain/pull/610) Ensure that BlockHeight of scores is consistently set to be a topic epoch nonce. Also simplify the condition for idempotent payload submission.

## v0.4.0

### Summary

Implements fixes for our [June 2024](https://github.com/sherlock-audit/2024-06-allora-judging) Sherlock.xyz audit, including important fixes for determining which topics are considered active.

### Added

* [#542](https://github.com/allora-network/allora-chain/pull/542) Add scalable management of active topics with associated queries such as `GetActiveTopicsAtBlock` and `GetNextChurningBlockByTopicId`
* [#556](https://github.com/allora-network/allora-chain/pull/556) Scores now take an exponential moving average of the score rather than using the instantaneous score value from this epoch.

### Removed

* [#542](https://github.com/allora-network/allora-chain/pull/542) As part of active topic management, we removed `GetActiveTopics` and other (especially paginated) remnants of an unpartitioned store of active topics.

### Fixed

* [#544](https://github.com/allora-network/allora-chain/pull/544) Added check against zero-rewards after conversion to cosmosInt
* [#547](https://github.com/allora-network/allora-chain/pull/547) Improve error handling on InsertPayload, fixed/added tests err handling
* [#550](https://github.com/allora-network/allora-chain/pull/550) Fix reputer window upper limit
* [#555](https://github.com/allora-network/allora-chain/pull/555) Refactor: Rename TestSuite names
* [#567](https://github.com/allora-network/allora-chain/pull/567) Fix worker nonce window closing as soon as it opens

### Security

* See our recent [June 2024](https://github.com/sherlock-audit/2024-06-allora-judging) security audit for a full description of bugs found during that audit.
* [#554](https://github.com/allora-network/allora-chain/pull/554) Check Signature on Worker or Reputer Payload Matches Inferer/Forecaster/Reputer inside Bundle


## v0.3.0

Refactors to adapt to single transaction insertions from workers and reputers.

### Added

* Changelog added (this), improved [contribution guidelines](./CONTRIBUTING.md), and simplified [PR template](./.github/pull_request_template.md)
* [#443](https://github.com/allora-network/allora-chain/pull/443) Create mechanism to import and export state with `initGenesis` and `exportGenesis`
* [#461](https://github.com/allora-network/allora-chain/pull/461) Create index of topics by block height at which their open worker nonce closes
* [#432](https://github.com/allora-network/allora-chain/pull/432) State sync enabled for faster validator syncing
* [#478](https://github.com/allora-network/allora-chain/pull/478) Create and apply abstraction for augmenting topic fee revenue that is sure to check for topic activation criteria for both funding events, fee payments, and stake additions
* [#482](https://github.com/allora-network/allora-chain/pull/482) Creation of an official Upgrade Flow


### Removed

* [#458](https://github.com/allora-network/allora-chain/pull/458) Removal of Blockless and batch processing; Introduction of online, individual payload processing. This resolves many security, performance, and scalability issues.
* A number of PRs were merged prior to v0.3.0 that improved upon our usage of Blockless, however that has been removed in favor of its removal in #458. Hence, we are not listing those PRs here.
* [#462](https://github.com/allora-network/allora-chain/pull/462) Add individual payload processing
* [#470](https://github.com/allora-network/allora-chain/pull/470) Skim of top performers per topic as they submit payloads ("online skimming")
* [#464](https://github.com/allora-network/allora-chain/pull/464) Remove libp2p peer ids from chain
* [#459](https://github.com/allora-network/allora-chain/pull/459) Revamp nonce management

### Fixed

* [#486](https://github.com/allora-network/allora-chain/pull/486) Correctly set initial emission per unit staked token
* [#460](https://github.com/allora-network/allora-chain/pull/460) Apply a number of bugfixes and high-precision unit tests that ensure our implementation matches our simulation of Allora and therefore the original intentions of the whitepaper and Foundation.
* [#487](https://github.com/allora-network/allora-chain/pull/487) Patch to have the single `allorad` home folder in Docker
* [#437](https://github.com/allora-network/allora-chain/pull/437) Fix issue for excessive effective revenue dripping
* [#441](https://github.com/allora-network/allora-chain/pull/441) Prevent DoS from attempting to withdraw negative stake amounts
* [#472](https://github.com/allora-network/allora-chain/pull/472) Prevent topics to be created with a ground truth lag too big so that the reputation nonce could be dropped when the ground truth is revealed
* [#484](https://github.com/allora-network/allora-chain/pull/484) Fix issue with permissions within Docker container
* [#477](https://github.com/allora-network/allora-chain/pull/477) Fix issue arising from no forecasts being sent in worker payload
* [#436](https://github.com/allora-network/allora-chain/pull/436/files) Fix bug related to excessive usage of topic ground truth lag and misleading error message
* Additional bugfixes and improvements

### Security

* [#454](https://github.com/allora-network/allora-chain/pull/454) Bump CometBFT version
* [#465](https://github.com/allora-network/allora-chain/pull/465) Catch and avert error leading to inappropriate transfer of funds
* [#440](https://github.com/allora-network/allora-chain/pull/440) Remove parallelization to avert nonuniform executions between hardwares

## v0.2.14

* Added many new queries
   * [#430](https://github.com/allora-network/allora-chain/pull/430)
   * [#399](https://github.com/allora-network/allora-chain/pull/399)
   * [#353](https://github.com/allora-network/allora-chain/pull/353)
* Added confidence interval to network inference query
   * [#402](https://github.com/allora-network/allora-chain/pull/402)
* New actors are incorporated more smoothly instead of ignored then included in their next round
   * [#420](https://github.com/allora-network/allora-chain/pull/420)
* Created fuzzer so anyone can help find vulnerabilities (tell them how they can submit)
   * [#407](https://github.com/allora-network/allora-chain/pull/407)
* Parallelized tests for faster CI
   * [#394](https://github.com/allora-network/allora-chain/pull/394)
* Formally adopted gitflow with improved contributor experience
* Simplified nonce semantics
   * [#416](https://github.com/allora-network/allora-chain/pull/416)
* More reliable fetching of previous data
   * [#412](https://github.com/allora-network/allora-chain/pull/412)
   * [#409](https://github.com/allora-network/allora-chain/pull/409)
* Added validations for safer data ingress
   * [#398](https://github.com/allora-network/allora-chain/pull/398)
* Update forecast utility function
    * [#382](https://github.com/allora-network/allora-chain/pull/382)
* Automatically expire stake removals instead of requiring a 2nd tx
   * [#362](https://github.com/allora-network/allora-chain/pull/362)
* Added min bound on epoch length to prevent topics from hogging too many resources
   * [#376](https://github.com/allora-network/allora-chain/pull/376)
* Add restore from snapshot
   * [#352](https://github.com/allora-network/allora-chain/pull/352)
* Version updates to all docker files and deployment scripts
* Removed duplicate computations for increased efficiency
   * [#367](https://github.com/allora-network/allora-chain/pull/367)
* Bugixes, improved error handling, way more coverage, and simplifications including:
   * [#327](https://github.com/allora-network/allora-chain/pull/327)
   * [#318](https://github.com/allora-network/allora-chain/pull/318)
   * [#401](https://github.com/allora-network/allora-chain/pull/401)
    * [#272](https://github.com/allora-network/allora-chain/pull/272)
* More efficient state pruning
   * [#319](https://github.com/allora-network/allora-chain/pull/319)
* Way more validator logging
   * [#305](https://github.com/allora-network/allora-chain/pull/305)
* Removed print statements so more efficient logging
    * [#298](https://github.com/allora-network/allora-chain/pull/298)
* Tuned default global parameters
* Self-delegation disallowed (security patch)
   * [#269](https://github.com/allora-network/allora-chain/pull/269)
* Added stress tests
* Improved [README](./README.md)
* Move expensive logarithm and exponentiation operations to offchain nodes when possible
   * [#258](https://github.com/allora-network/allora-chain/pull/258)


## v0.1.0

*Versions below `v0.2.14` were associated with our "Alpha Testnet" and "Edgenet" deployments, before formal versioning was adopted.*
