package cli

import (
	"context"
	"fmt"
	"io"

	"charm.land/huh/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/Paaswn/yoel/core"
	"github.com/spf13/cobra"
)

func newFetchCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "fetch",
		Short: "Fetch the latest problems from the server",
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, err := core.NewRegistry()
			if err != nil {
				return err
			}
			defer reg.Close()
			session, err := cliLoadSession(cmd)
			if err != nil {
				return err
			}
			before, err := reg.GetAllProblems()
			if err != nil {
				return err
			}
			if isTTY(cmd) {
				s := spinner.New().Title("Fetching problems...").Context(cmd.Context()).ActionWithErr(func(ctx context.Context) error {
					return reg.UpdateAllProblems(ctx, session)
				})
				err = s.Run()
			} else {
				err = reg.UpdateAllProblems(cmd.Context(), session)
			}
			if err != nil {
				return err
			}
			after, err := reg.GetAllProblems()
			if err != nil {
				return err
			}
			return printFetchChanges(cmd.OutOrStdout(), before, after)
		},
	}
}

func printFetchChanges(w io.Writer, before, after []core.ProblemLite) error {
	previous := make(map[int]core.ProblemLite, len(before))
	for _, p := range before {
		previous[p.ID] = p
	}
	style := lipgloss.NewStyle().Foreground(ColorGreen)
	changed := false
	for _, p := range after {
		old, exists := previous[p.ID]
		if exists && old == p {
			continue
		}
		prefix := "+ added:"
		if exists {
			prefix = "~ updated:"
			style = lipgloss.NewStyle().Foreground(lipgloss.Color("#26F7FD"))
		}
		line := fmt.Sprintf("%s %s (%d) %s [score: %g%%]", prefix, p.CodeName, p.ID, p.PrettyName, p.BestScore)
		if _, err := lipgloss.Fprintln(w, style.Render(line)); err != nil {
			return err
		}
		changed = true
	}
	if !changed {
		_, err := lipgloss.Fprintln(w, lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("Already up to date."))
		return err
	}
	return nil
}
