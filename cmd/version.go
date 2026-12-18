package cmd

import (
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
)

var AppVersion = "0.0.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print gituser version",
	Long:  "Print version number of gituser",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("gituser version %s \n", AppVersion)
	},
}

// go install doesn't pass -ldflags, so read the module version Go embeds instead.
func resolveVersion(v string, info *debug.BuildInfo, ok bool) string {
	if v != "0.0.0" || !ok || info.Main.Version == "" {
		return v
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}

func init() {
	info, ok := debug.ReadBuildInfo()
	AppVersion = resolveVersion(AppVersion, info, ok)
	rootCmd.Version = AppVersion
	rootCmd.AddCommand(versionCmd)
}
