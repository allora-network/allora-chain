package cmd

import (
	"fmt"
	"math"
	"path/filepath"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"cosmossdk.io/log"
	pruningtypes "cosmossdk.io/store/pruning/types"
	"cosmossdk.io/store/rootmulti"

	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/server"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
)

const flagAppDBBackend = "app-db-backend"

// pruneCmd prunes historical application state. Store v1.1.2 loads IAVL trees
// with async pruning, so this command reloads the stores in synchronous mode
// and waits for the deletes to finish before returning.
func pruneCmd(appCreator servertypes.AppCreator, defaultNodeHome string) *cobra.Command {
	cmd := &cobra.Command{ //nolint:exhaustruct_v5 // cobra.Command has many optional fields
		Use:   "prune [pruning-method]",
		Short: "Prune app history states by keeping the recent heights and deleting old heights",
		Long: `Prune app history states by keeping the recent heights and deleting old heights.
The pruning option is provided via the 'pruning' argument or alternatively with '--pruning-keep-recent'

- default: the last 362880 states are kept
- nothing: all historic states will be saved, nothing will be deleted (i.e. archiving node)
- everything: 2 latest states will be kept
- custom: allow pruning options to be manually specified through 'pruning-keep-recent'

Note: When the --app-db-backend flag is not specified, the default backend type is 'goleveldb'.
Supported app-db-backend types include 'goleveldb', 'rocksdb', 'pebbledb'.`,
		Example: "prune custom --pruning-keep-recent 100 --app-db-backend 'goleveldb'",
		Args:    cobra.RangeArgs(0, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			vp := viper.New()
			if err := vp.BindPFlags(cmd.Flags()); err != nil {
				return err
			}

			if len(args) > 0 {
				vp.Set(server.FlagPruning, args[0])
			} else {
				vp.Set(server.FlagPruning, pruningtypes.PruningOptionDefault)
			}
			pruningOptions, err := server.GetPruningOptionsFromFlags(vp)
			if err != nil {
				return err
			}

			cmd.Printf("get pruning options from command flags, strategy: %v, keep-recent: %v\n",
				pruningOptions.Strategy,
				pruningOptions.KeepRecent,
			)

			home := vp.GetString(flags.FlagHome)
			if home == "" {
				home = defaultNodeHome
			}

			db, err := openAppDB(home, server.GetAppDBBackend(vp))
			if err != nil {
				return err
			}

			logger := log.NewLogger(cmd.OutOrStdout())
			app := appCreator(logger, db, nil, vp)
			cms := app.CommitMultiStore()

			rootMultiStore, ok := cms.(*rootmulti.Store)
			if !ok {
				return fmt.Errorf("currently only support the pruning of rootmulti.Store type")
			}

			// App construction loads the stores with async pruning. Reload them
			// synchronously so PruneStores does not return before the deletes finish.
			rootMultiStore.SetIAVLSyncPruning(true)
			if err := rootMultiStore.LoadLatestVersion(); err != nil {
				return err
			}

			latestHeight := rootmulti.GetLatestVersion(db)
			if latestHeight <= 0 {
				return fmt.Errorf("the database has no valid heights to prune, the latest height: %v", latestHeight)
			}

			if pruningOptions.Strategy == pruningtypes.PruningNothing {
				cmd.Println("pruning strategy is nothing; no heights pruned")
				return nil
			}
			if pruningOptions.KeepRecent > uint64(math.MaxInt64) {
				return fmt.Errorf("pruning-keep-recent %d exceeds the maximum supported height", pruningOptions.KeepRecent)
			}
			if pruningOptions.KeepRecent >= uint64(latestHeight) {
				return fmt.Errorf("pruning-keep-recent %d must be less than the latest height %d", pruningOptions.KeepRecent, latestHeight)
			}

			pruningHeight := latestHeight - int64(pruningOptions.KeepRecent)
			cmd.Printf("pruning heights up to %v\n", pruningHeight)

			if err = rootMultiStore.PruneStores(pruningHeight); err != nil {
				return err
			}

			cmd.Println("successfully pruned the application root multi stores")
			return nil
		},
	}

	cmd.Flags().String(flags.FlagHome, defaultNodeHome, "The application home directory")
	cmd.Flags().String(flagAppDBBackend, "", "The type of database for application and snapshots databases")
	cmd.Flags().Uint64(server.FlagPruningKeepRecent, 0, "Number of recent heights to keep on disk (ignored if pruning is not 'custom')")
	cmd.Flags().Uint64(server.FlagPruningInterval, 10,
		`Height interval at which pruned heights are removed from disk (ignored if pruning is not 'custom'),
		this is not used by this command but kept for compatibility with the complete pruning options`)

	return cmd
}

func openAppDB(rootDir string, backendType dbm.BackendType) (dbm.DB, error) {
	dataDir := filepath.Join(rootDir, "data")
	return dbm.NewDB("application", backendType, dataDir)
}
