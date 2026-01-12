// Copyright 2024 The Score Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package command

import (
	_ "io"
	_ "log/slog"

	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{
		Use:   "score-pulumi",
		Short: "SCORE to pulumi translator",
		Long: `SCORE is a specification for defining environment agnostic configuration for cloud based workloads.
This tool produces a pulumi configuration file from the SCORE specification.
Complete documentation is available at https://score.dev`,
		// don't print the errors - we print these ourselves in main()
		SilenceErrors: true,

		// This function always runs for all subcommands
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Placeholder for logging setup
			return nil
		},
	}
)

func init() {
	// Placeholder for version
	rootCmd.Version = "0.0.1"
	rootCmd.PersistentFlags().Bool("quiet", false, "Mute any logging output")
	rootCmd.PersistentFlags().CountP("verbose", "v", "Increase log verbosity and detail by specifying this flag one or more times")

	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(generateCmd)
}

func Execute() error {
	return rootCmd.Execute()
}
