package cmd

import (
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
)

// version is set at build time for released binaries:
//
//	go build -ldflags "-X github.com/faradayfan/sygkro/cmd.version=1.2.3"
var version = ""

// resolveVersion returns the version to report. Released binaries carry the
// version set at build time. A binary installed with `go install module@version`
// carries the module version in its build information. Anything else is a
// development build.
func resolveVersion(buildTime string, readBuildInfo func() (*debug.BuildInfo, bool)) string {
	if buildTime != "" {
		return buildTime
	}
	if info, ok := readBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return strings.TrimPrefix(v, "v")
		}
	}
	return "dev"
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version number of Sygkro",
		Long:  `Print the version number of Sygkro`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "Sygkro version: %s\n", resolveVersion(version, debug.ReadBuildInfo))
		},
	}
}
