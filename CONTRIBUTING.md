# Contribution Guidelines

*Borrowed from Osmosis's [contribution guidelines](https://github.com/osmosis-labs/osmosis/blob/main/CONTRIBUTING.md)*

Any contribution that you make to this repository will
be under the Apache 2 License, as dictated by that
[license](http://www.apache.org/licenses/LICENSE-2.0.html):

~~~
5. Submission of Contributions. Unless You explicitly state otherwise,
   any Contribution intentionally submitted for inclusion in the Work
   by You to the Licensor shall be under the terms and conditions of
   this License, without any additional terms or conditions.
   Notwithstanding the above, nothing herein shall supersede or modify
   the terms of any separate license agreement you may have executed
   with Licensor regarding such Contributions.
~~~

Contributors must sign-off each commit by adding a `Signed-off-by: ...`
line to commit messages to certify that they have the right to submit
the code they are contributing to the project according to the
[Developer Certificate of Origin (DCO)](https://developercertificate.org/).

## Build defaults and Ledger support

The Makefile selects cgo and Ledger support from the host and target:

- Native macOS (`HOST_OS=Darwin`, target `GOOS=darwin`) defaults to `CGO_ENABLED=1`, which keeps the Keychain keyring backend and Ledger hardware-wallet support available.
- Other host/target combinations default to `CGO_ENABLED=0` and build without the `ledger` build tag.
- An explicit `CGO_ENABLED` value always wins. `LEDGER_ENABLED` defaults to `true`, but Ledger is only added to the build tags when cgo is enabled and neither the host nor the target is OpenBSD. Setting `LEDGER_ENABLED=false` prevents the automatic Ledger tag even when cgo is enabled; a user-supplied `BUILD_TAGS` can still add it explicitly.
- `make build-all-platforms` runs each cross-build in a sub-make with cgo and Ledger disabled. A manual `GOOS`/`GOARCH` cross-build follows the same defaults unless you explicitly opt in.

To opt into cgo and Ledger on a native platform with the required C toolchain and Ledger support:

```sh
CGO_ENABLED=1 LEDGER_ENABLED=true make build
# or
CGO_ENABLED=1 LEDGER_ENABLED=true make install
```

Use this opt-in only where the toolchain supports it. In particular, cross-compiling with `CGO_ENABLED=1` requires a C cross-compiler, and Ledger is never enabled automatically for OpenBSD hosts or targets. If cgo is needed for something else but Ledger is not, pass `LEDGER_ENABLED=false` explicitly.

## Checklist for updating global parameters

When updating global parameters, you must update the following files:

For `x/emissions`:

1. `x/emissions/types/params.go`
   1. Set the default values for the new params
   2. Add a new function to return the default values
   3. Add validation for the new params
2. `x/emissions/proto/emissions/v1/params.proto`
   1. Add to the `Params` proto, tracking all global params
3. `x/emissions/proto/emissions/v1/tx.proto`
   1. Add to the proto of the tx that allows us to set new params
4. `x/emissions/keeper/msgserver/msg_server_params.go`
   1. Add code to the tx that allows us to set new params
5. Update any tests where all params need to be specified
6. Update any external docs here:
   1. https://docs.allora.network/devs/reference/params/chain

For `x/mint`:
__TBD__

## Checklist for adding new events

1. `x/emissions|mint/keeper/events.go`
   1. Add a new `New...Event` function
      1. May not always be needed
   2. Add a new `Emit...Event` function
2. `x/emissions|mint/metrics/labels.go`
   1. Add a new label to identify the new event
      1. May not always be needed
3. `x/emissions|mint/proto/emissions|mint/vX/events.proto`
   1. Update/Create the proto for the new event
4. `x/emissions|mint/types/events_test.go`
   1. Test the new event
5. `x/emissions|mint/...`
   1. Emit the new event where desired

`vX` should refer to the latest version of the respective module (the version of the highest `X`).

## Checklist for updating the state store

When updating the state store in `x/emissions`, you must update the following files:

1. `x/emissions/keeper/keeper.go`
2. `x/emissions/keeper/keeper_test.go` as needed
3. `x/emissions/types/keys.go`
4. `x/emissions/keeper/genesis.go`
5. `x/emissions/keeper/genesis_test.go`
6. `x/emissions/proto/emissions/v1/genesis.proto`

## Checklist for adding a new upgrade and migration

> At time of writing, we use a simple, incrementing versioning system per module e.g. `x/emissions` `v6`  that is incremented upon every breaking change independently of chain or other module versioning.
>
> Meanwhile, the chain abides by SemVer.

Upgrades will typically involve changing something about at least one of the chain's constituent modules, which in turn requires an upgrade of the chain itself. We first discuss what to do in a PR to "upgrade a module," then discuss how to "upgrade the chain."

1. Update `ConsensusVersion` var at top of `x/MODULE/module/module.go`
2. Register the migration below ^that, in the same file
3. Add the protobuf types as a new folder in `x/MODULE/module/vX/EXAMPLE.proto` 
4. Update the paths of all endpoints at `x/MODULE/proto/MODULE/vX/query.proto` 
5. Add the updated service to the query and/or message servers of `x/MODULE/module/autocli.go` (`Query.Service` and/or `Msg.Service`)
6. If changes to state or to logic that eventually affects state are involved, be sure to write a heavily-logged migration in `x/MODULE/migrations/vX/migrate.go`
   1. You will likely need to add the previous version's types to the adjacent `oldtypes` folder in order to manipulate preexisting state.
7. Create the upgrade handler for the chain at `app/upgrades/vA_B_C/upgrades.go`
8. Add the upgrade handler you created above to `app/upgrades.go`

## Checklist for adding a fuzzer transition (i.e. a transaction message)

1. Make the transition weight configurable through `test/fuzz/common/fuzz_config.go` and provide a default value in `test/fuzz/.config.json.example`, making sure the sum of all the weights is equal to 100;
2. If the transition management requires to be aware of a specific state, add it in `test/fuzz/simulation_data_test.go#SimulationData`;
3. Implement the transition as a func matching the `test/fuzz/transitions_test.go#StateTransitionFunc` signature, and make it available to the fuzzer in `test/fuzz/transitions_test.go#allTransitions`;
4. If the transition values cannot be random and depends on the actual state, add the related logic in `test/fuzz/transitions_test.go#pickActorAndTopicIdForStateTransition`;
5. Some additional checks on the transition can be added if needed in `test/fuzz/transitions_test.go#canTransitionOccur` and `test/fuzz/transitions_test.go#isValidTransition`;
6. Make sure the transition is executed at least once in the setup phase: `test/fuzz/actor_setup_test.go#simulateAutomaticInitialState`;

## Secondary Limitations To Keep In Mind

#### Network Requests to External Services

It is critical to avoid performing network requests to external services since it is common for services to be unavailable or rate-limit.

Imagine a service that returns exchange rates when clients query its HTTP endpoint. This service might experience downtime or be restricted in some geographical areas.

As a result, nodes may get diverging responses where some get successful responses while others errors, leading to state breakage.

#### Randomness

Randomness cannot be used in the state machine, as the state machine by definition must be deterministic. Any time you'd consider using it, instead seed a CSPRNG off of some seed.

One thing to note is that in golang, iteration order over maps is non-deterministic, so to be deterministic you must gather the keys, and sort them all prior to iterating over all values.

#### Parallelism and Shared State

Threads and Goroutines might preempt differently in different hardware. Therefore, they should be avoided for the sake of determinism. Additionally, it is hard to predict when the multi-threaded state can be updated.

#### Hardware Errors
This is out of the developer's control but is mentioned for completeness.
