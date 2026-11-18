package cmd

/*
Copyright © 2026 Steffen Rumpf <github@steffen-rumpf.de>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

import (
	"github.com/spf13/cobra"
	"github.com/steffakasid/dof/internal"
)

// logCmd represents the log command
var logCmd = &cobra.Command{
	Use:   "log",
	Args:  cobra.NoArgs,
	Short: "Show commit history of repository",
	Long:  `Show commit history of the dof repository.`,
	Run:   logCmdRun,
}

func logCmdRun(cmd *cobra.Command, args []string) {
	logger.Info("Commit history of dof repository:")
	traceLogger.Debug("repoPath: ", repoFolderName)
	traceLogger.Debug("workDir:", workDir)

	dofRepo, err := internal.OpenDofRepo(workDir, repoFolderName)
	eh.IsFatalError(err)

	commits, err := dofRepo.Log()
	eh.IsFatalError(err)

	if len(commits) > 0 {
		for _, c := range commits {
			logger.Infof("%s %s %s", c.Hash.String()[:7], c.Author.When.Format("2006-01-02 15:04:05"), c.Message)
		}
	} else {
		logger.Info("No commits found!")
	}
}

func init() {
	rootCmd.AddCommand(logCmd)
	if logger == nil {
		logger = internal.NewOutputLogger(1)
	}
}
