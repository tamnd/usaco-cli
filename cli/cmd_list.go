package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) listCmd() *cobra.Command {
	var contest, division string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List USACO problems from a contest",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if contest == "" {
				return codeError(exitUsage, fmt.Errorf("--contest is required (e.g. dec24, jan25, open25)"))
			}
			limit := a.effectiveLimit(50)
			problems, err := a.client.ListContest(cmd.Context(), contest, division, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(problems, len(problems))
		},
	}
	cmd.Flags().StringVar(&contest, "contest", "", "contest code (e.g. dec24, jan25, feb25, open25)")
	cmd.Flags().StringVar(&division, "division", "", "filter by division: Bronze|Silver|Gold|Platinum")
	return cmd
}

func (a *App) contestsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "contests",
		Short: "List all USACO contest rounds",
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit := a.effectiveLimit(100)
			contests, err := a.client.Contests(cmd.Context(), limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(contests, len(contests))
		},
	}
}
