#!/bin/bash
set -eu  #e

# Ensure we're in integration folder
cd "$(dirname "$0")"

. ./localnet_lib.sh

# Function to check if a command exists
check_command() {
  if ! command -v "$1" &> /dev/null; then
    echo "Error: $1 is not installed."
    exit 1
  fi
}

# List of required commands
commands=("docker" "jq" "envsubst" "curl")

# Check each command
for cmd in "${commands[@]}"; do
  check_command "$cmd"
done

DOCKER_IMAGE=allorad
VALIDATOR_NUMBER="${VALIDATOR_NUMBER:-3}"
VALIDATOR_PREFIX=validator
NETWORK_PREFIX="192.168.250"
VALIDATORS_IP_START=10
VALIDATORS_RPC_PORT_START=26657
VALIDATORS_API_PORT_START=1317
VALIDATORS_GRPC_PORT_START=9090
HEADS_IP_START=20
CHAIN_ID="${CHAIN_ID:-localnet}"
LOCALNET_DATADIR="$(pwd)/$CHAIN_ID"
UPGRADE_VERSION="${UPGRADE_VERSION:-"v0.18.0"}"
DO_UPGRADE="${DO_UPGRADE:-"false"}"
if [ "$DO_UPGRADE" == "true" ]; then
    DOCKERFILE="${DOCKERFILE:-"./Dockerfile.upgrade"}"
    # localnet_lib.sh has already assigned the default budget; the upgrade image
    # builds several release binaries and needs a larger one.
    BUILD_TIME_BUDGET_SECONDS=1200
else
    DOCKERFILE="${DOCKERFILE:-"./Dockerfile.development"}"
fi
export BUILD_TIME_BUDGET_SECONDS

ACCOUNTS_TOKENS=1000000
ADDRESS_REGEX='^allo1[02-9ac-hj-np-z]{38}$'
NODE_ID_REGEX='^[0-9a-f]{40}$'

ENV_L1="${LOCALNET_DATADIR}/.env"
L1_COMPOSE=${LOCALNET_DATADIR}/compose_l1.yaml


# LOCALNET_RESET=true replaces an existing localnet without prompting.
if [ -d "$LOCALNET_DATADIR" ]; then
    if [ "${LOCALNET_RESET:-false}" == "true" ]; then
        REPLY=y
    else
        echo "Folder $LOCALNET_DATADIR already exist, need to delete it before running the script."
        read -p "Stop validators and Delete $LOCALNET_DATADIR folder??[y/N] " -n 1 -r
        echo    # (optional) move to a new line
    fi
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        # An earlier run can stop before it writes the compose file.
        if [ -f "$L1_COMPOSE" ]; then
            docker compose -f "$L1_COMPOSE" down
        fi
        rm -rf "$LOCALNET_DATADIR"
    else
        echo "Existing localnet left in place at $LOCALNET_DATADIR; delete it or rerun with LOCALNET_RESET=true."
        exit 1
    fi
fi
mkdir -p $LOCALNET_DATADIR

# --- start certificate and nginx configuration generation ---
if [ "${TLS_PROXY:-false}" == "true" ]; then
    CERT_DIR="${CERT_DIR:-${LOCALNET_DATADIR}/certs}"
    mkdir -p $CERT_DIR
    chmod 777 $CERT_DIR  # Add this line for permissive access
    # Generate self-signed certificate (before the validator loop)
    openssl req -x509 -newkey rsa:4096 -keyout $CERT_DIR/server.key -out $CERT_DIR/server.crt -days 365 -nodes -subj "/CN=localhost"
    chmod 644 $CERT_DIR/server.*
    # Generate nginx.conf for TLS termination
    cp nginx.conf.tmpl ${LOCALNET_DATADIR}/nginx.conf
fi
# --- end certificate and nginx configuration generation ---


UID_GID="$(id -u):$(id -g)"
# echo "NETWORK_PREFIX=$NETWORK_PREFIX" >> ${ENV_L1}
echo "CHAIN_ID=$CHAIN_ID" >> ${ENV_L1}
echo "ALLORA_RPC=http://${NETWORK_PREFIX}.${VALIDATORS_IP_START}:26657" >> ${ENV_L1}  # Take validator0

# LOCALNET_REUSE_IMAGE=true starts from the image an earlier run built.
if [ "${LOCALNET_REUSE_IMAGE:-false}" == "true" ]; then
    echo "Reuse the docker image"
    docker image inspect "$DOCKER_IMAGE" > /dev/null
else
    echo "Build the docker image"
    pushd ..
    build_image_with_retry -t $DOCKER_IMAGE -f $DOCKERFILE .
    popd
fi

echo "Copy generate_genesis.sh into localnet data directory so it can go into the container"
cp generate_genesis.sh ${LOCALNET_DATADIR}/generate_genesis.sh

echo "Set permissions on data folder"
docker run \
    -u 0:0 \
    -v ${LOCALNET_DATADIR}:/data \
    --entrypoint=chown \
    $DOCKER_IMAGE -R $(id -u):$(id -g) /data

docker run \
    -u 0:0 \
    -v ${LOCALNET_DATADIR}:/data \
    --entrypoint=chmod \
    $DOCKER_IMAGE -R 777 /data

echo "Generate genesis and accounts"
docker run \
    -u $(id -u):$(id -g) \
    -v ${LOCALNET_DATADIR}:/data \
    -e COMMON_HOME_DIR=/data \
    -e HOME=/data \
    -e VALIDATOR_NUMBER=$VALIDATOR_NUMBER \
    --entrypoint=/data/generate_genesis.sh \
    $DOCKER_IMAGE

echo "Ensure permissions on data folder after genesis generation"
docker run \
    -u 0:0 \
    -v ${LOCALNET_DATADIR}:/data \
    --entrypoint=chmod \
    $DOCKER_IMAGE -R 777 /data

echo "Updating expedited_voting_period in genesis.json"
genesis_file="${LOCALNET_DATADIR}/genesis/config/genesis.json"
tmp_file=$(mktemp)
jq '.app_state.gov.params.expedited_voting_period = "20s" | .app_state.gov.params.voting_period = "20s"' "$genesis_file" > "$tmp_file" && mv "$tmp_file" "$genesis_file"
echo "Updating remove_stake_delay_window in genesis.json"
jq '.app_state.emissions.params.remove_stake_delay_window = "10"' "$genesis_file" > "$tmp_file" && mv "$tmp_file" "$genesis_file"

echo "Whitelist faucet account"
FAUCET_ADDRESS=$(capture_allorad "faucet address" "$ADDRESS_REGEX" /data/genesis \
    keys show faucet -a --keyring-backend=test)

echo FAUCET_ADDRESS=$FAUCET_ADDRESS >> ${ENV_L1}
docker run -t \
    -u $(id -u):$(id -g) \
    -v ${LOCALNET_DATADIR}:/data \
    --entrypoint=dasel \
    $DOCKER_IMAGE \
        put -t string -v "$FAUCET_ADDRESS" 'app_state.emissions.core_team_addresses.append()' -f /data/genesis/config/genesis.json
echo "Faucet addr: $FAUCET_ADDRESS"


for ((i=0; i<$VALIDATOR_NUMBER; i++)); do
    valName="${VALIDATOR_PREFIX}${i}"
    echo "Running cosmovisor init for $valName"
    docker run -t \
        -u $(id -u):$(id -g) \
        -v ${LOCALNET_DATADIR}:/data \
        --entrypoint=cosmovisor \
        --env HOME=/data/${valName} \
        --env DAEMON_HOME=/data/${valName} \
        --env DAEMON_NAME=allorad \
        $DOCKER_IMAGE \
            init /usr/local/bin/allorad
    if [ "$DO_UPGRADE" == "true" ]; then
        echo "Setting $UPGRADE_VERSION upgrade for $valName"
        docker run -t \
            -u $(id -u):$(id -g) \
            -v ${LOCALNET_DATADIR}:/data \
            --entrypoint=mkdir \
            $DOCKER_IMAGE \
                -p /data/${valName}/cosmovisor/upgrades/${UPGRADE_VERSION}/bin

        docker run -t \
            -u $(id -u):$(id -g) \
            -v ${LOCALNET_DATADIR}:/data \
            --entrypoint=cp \
            $DOCKER_IMAGE \
            /usr/local/bin/allorad-${UPGRADE_VERSION} /data/${valName}/cosmovisor/upgrades/${UPGRADE_VERSION}/bin/allorad
    fi

done

echo "Generate L1 peers, put them in persisent-peers and in genesis.json"
PEERS=""
for ((i=0; i<$VALIDATOR_NUMBER; i++)); do
    valName="${VALIDATOR_PREFIX}${i}"
    ipAddress="${NETWORK_PREFIX}.$((VALIDATORS_IP_START+i))"
    addr=$(capture_allorad "$valName node ID" "$NODE_ID_REGEX" "/data/${valName}" \
        tendermint show-node-id)
    delim=$([ $i -lt $(($VALIDATOR_NUMBER - 1)) ] && printf "," || printf "")
    PEERS="${PEERS}${addr}@${ipAddress}:26656${delim}"
done

echo "PEERS=$PEERS" >> ${ENV_L1}
echo "Generate docker compose file"
NETWORK_PREFIX=$NETWORK_PREFIX envsubst < compose_l1_header.yaml > $L1_COMPOSE

# --- start adding nginx configuration to compose file ---
if [ "${TLS_PROXY:-false}" == "true" ]; then
    CERT_DIR=$CERT_DIR \
    LOCALNET_DATADIR=$LOCALNET_DATADIR \
    NETWORK_PREFIX=$NETWORK_PREFIX \
    envsubst < tls_proxy.tmpl >> $L1_COMPOSE
fi
# --- end nginx configuration ---

for ((i=0; i<$VALIDATOR_NUMBER; i++)); do
    ipAddress="${NETWORK_PREFIX}.$((VALIDATORS_IP_START+i))" \
    moniker="${VALIDATOR_PREFIX}${i}" \
    validatorPort=$((VALIDATORS_RPC_PORT_START+i)) \
    validatorApiPort=$((VALIDATORS_API_PORT_START+i)) \
    validatorGrpcPort=$((VALIDATORS_GRPC_PORT_START+i)) \
    PEERS=$PEERS \
    NETWORK_PREFIX=$NETWORK_PREFIX \
    LOCALNET_DATADIR=$LOCALNET_DATADIR \
    UID_GID=$UID_GID \
    envsubst < validator.tmpl >> $L1_COMPOSE
done

echo "symlinking genesis.json to genesis/config/genesis.json"
rm ${LOCALNET_DATADIR}/genesis.json
ln -s ${LOCALNET_DATADIR}/genesis/config/genesis.json ${LOCALNET_DATADIR}/genesis.json

echo "Launching the network"
docker compose -f $L1_COMPOSE up -d

echo "Waiting validator is up"
curl -o /dev/null --connect-timeout 5 \
    --retry 10 \
    --retry-delay 10 \
    --retry-all-errors \
    http://localhost:$VALIDATORS_RPC_PORT_START/status

echo "Checking the network is up and running"
validators=()
for ((v=0; v<$VALIDATOR_NUMBER; v++)); do
    validators+=("localhost:$((VALIDATORS_RPC_PORT_START+v))")
done

echo "Populate validators.json with validators addresses"
jq --compact-output --null-input '$ARGS.positional' --args -- "${validators[@]}" > ${LOCALNET_DATADIR}/validators.json

# timeout_commit is 5s, so a 5s gap can sample the same height on a healthy chain.
# Each validator is compared against its own first sample: a node that is ahead
# but stalled must not pass on another node's baseline.
heights=()
for ((v=0; v<$VALIDATOR_NUMBER; v++)); do
    height=$(curl -s http://localhost:$((VALIDATORS_RPC_PORT_START+v))/status|jq -r .result.sync_info.latest_block_height)
    heights+=("$height")
    echo "Got first height: $height from validator: http://localhost:$((VALIDATORS_RPC_PORT_START+v))"
done
sleep 12

chain_status=0
for ((v=0; v<$VALIDATOR_NUMBER; v++)); do
    height=$(curl -s http://localhost:$((VALIDATORS_RPC_PORT_START+v))/status|jq -r .result.sync_info.latest_block_height)
    echo "Got height: $height from validator: http://localhost:$((VALIDATORS_RPC_PORT_START+v))"
    if [ "$height" -gt "${heights[$v]}" ]; then
        chain_status=$((chain_status+1))
    fi
done

docker run -t \
    -u $(id -u):$(id -g) \
    -v ${LOCALNET_DATADIR}:/data \
    -e HOME=/data/${valName} \
    --entrypoint=allorad \
    $DOCKER_IMAGE \
    --home /data/genesis config set client keyring-backend test

if [ $chain_status -eq $VALIDATOR_NUMBER ]; then
    echo "Chain is up and running"
    echo
    echo "Some useful commands:"
    echo "  - 'docker compose -f $L1_COMPOSE logs -f' -- To see logs of the containers"
    echo "  - 'docker compose -f $L1_COMPOSE logs -f validator[0-...]' -- To see logs of the specified validator"
    echo "  - 'docker compose -f $L1_COMPOSE down' -- To stop all the validators"
    echo "  - http://localhost:2665[7-...] -- Validators RPC address, port = 26657 + VALIDATOR_NUMBER"
    echo "  -   - 'curl http://localhost:26658/status|jq .' -- To get validator1 (26657+1=26658) RPC address"
    echo "  - gRPC endpoints available at localhost:909[0-...] -- gRPC address, port = 9090 + VALIDATOR_NUMBER"
    echo "  - Example query: grpcurl -plaintext localhost:9090 list"
    echo "To use allorad commands, you can specify \'$LOCALNET_DATADIR/genesis\' as --home, eg.:"
    echo "  - 'allorad --home $LOCALNET_DATADIR/genesis status'"
else
    echo "Chain is not producing blocks"
    echo "If run locally you can check the logs with: docker logs validator0"
    echo "and connect to the validators ..."
    exit 1
fi
