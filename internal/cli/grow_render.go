package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

func writeGrowPromptsHuman(
	cmd *cobra.Command,
	renderer display.Renderer,
	prompt string,
	personName string,
) error {
	for _, line := range growPromptLines(formatPersonNameInText(renderer, prompt, personName)) {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "- %s\n", line); err != nil {
			return err
		}
	}
	return nil
}

func growPromptLines(prompt string) []string {
	parts := strings.Split(strings.TrimSpace(prompt), "?")
	lines := make([]string, 0, len(parts))
	for i, part := range parts {
		line := strings.TrimSpace(part)
		if line == "" {
			continue
		}
		if i < len(parts)-1 {
			line += "?"
		}
		lines = append(lines, line)
	}
	return lines
}

func writeGrowSubBlockSeparator(cmd *cobra.Command) error {
	_, err := fmt.Fprintln(cmd.OutOrStdout())
	return err
}

func writeGrowWillSectionHuman(
	cmd *cobra.Command,
	personName string,
	section *core.GrowWillSection,
	now time.Time,
) error {
	if err := writeGrowOpenActionsHuman(cmd, personName, section.OpenActions, now); err != nil {
		return err
	}
	if err := writeGrowSubBlockSeparator(cmd); err != nil {
		return err
	}
	return writeGrowOnboardingHuman(cmd, personName, section.Onboarding)
}

func writeGrowOpenActionsHuman(
	cmd *cobra.Command,
	personName string,
	actions []core.ActionEntry,
	now time.Time,
) error {
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Open Actions:"); err != nil {
		return err
	}
	if len(actions) == 0 {
		return renderActionableHint(
			cmd,
			"No open actions. Create one: ",
			fmt.Sprintf("whet actions add %s --description ...", quoteHintArg(personName)),
		)
	}
	for _, action := range actions {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), formatActionLine(action, false, renderer, now)); err != nil {
			return err
		}
	}
	return nil
}
