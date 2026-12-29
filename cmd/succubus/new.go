// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/skeleton"
	"github.com/neurophant/succubus/templates"
)

func newNewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "new --template <id> [--id <id>] [--set name=value] [--seed N] [--out file]",
		Short:   "Fill a skeleton of the binary and write the scenario",
		GroupID: groupAuthor,
		Example: `# a labyrinth of the class of rest-sqli from the seed 42
succubus new --template rest-sqli --id orders-api --seed 42 --out orders-api.yaml`,
		Args: cobra.NoArgs,
		RunE: runNew,
	}
	flags := cmd.Flags()
	flags.String("template", "", "the skeleton to fill, by its identifier")
	flags.String("id", "", "the identifier of the scenario; by default the one the skeleton names")
	flags.StringArray("set", nil, "the value of a slot as name=value; a slot set here takes it over the draw")
	flags.Uint64("seed", 0, "the seed the choices of the slots are drawn from; a seed not stated is drawn and printed")
	flags.String("out", "", "the file to write; by default the identifier of the scenario, and .yaml")
	return cmd
}

// runNew fills the skeleton the command line names — every slot with the value set for it,
// else with a choice drawn from the seed, else with its default — and writes the scenario
// after the check of validate passed on it. A seed not stated is drawn, and printed: the
// same seed fills the slots the same way. A file that stands is never written over.
func runNew(cmd *cobra.Command, _ []string) error {
	out := cmd.OutOrStdout()
	flags := cmd.Flags()
	limits, err := limitsOf()
	if err != nil {
		return err
	}
	skeletons, err := skeleton.Load(templates.FS())
	if err != nil {
		return err
	}
	named, _ := flags.GetString("template")
	template := skeleton.Find(skeletons, named)
	if template == nil {
		return fmt.Errorf("no skeleton of the binary is named %q; the skeletons are %s", named, namedOf(skeletons))
	}
	sets, err := setsOf(flags)
	if err != nil {
		return err
	}
	var seed uint64
	drawn := ""
	if flags.Changed("seed") {
		seed, _ = flags.GetUint64("seed")
	} else {
		seed = rand.Uint64()
		drawn = fmt.Sprintf("seed %d\n", seed)
	}
	text, err := template.Fill(sets, seed)
	if err != nil {
		return err
	}
	if given, _ := flags.GetString("id"); given != "" {
		if text, err = skeleton.WithID(text, given); err != nil {
			return err
		}
	}
	path, _ := flags.GetString("out")
	if path == "" {
		id, err := skeleton.IDOf(text)
		if err != nil {
			return err
		}
		path = id + ".yaml"
	}
	res, err := scenario.Check([]scenario.Source{{Name: path, Data: text}}, limits)
	if err != nil {
		return fmt.Errorf("the scenario does not load, and nothing is written:\n%w", err)
	}
	if err := writeNew(path, text); err != nil {
		return err
	}
	if _, err := fmt.Fprint(out, drawn); err != nil {
		return err
	}
	if err := warned(out, res.Warnings); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "wrote %s\n", path)
	return err
}

// setsOf reads the values of the slots the command line states, each as name=value.
func setsOf(flags *pflag.FlagSet) (map[string]string, error) {
	stated, _ := flags.GetStringArray("set")
	sets := make(map[string]string, len(stated))
	for _, one := range stated {
		name, value, found := strings.Cut(one, "=")
		if !found || name == "" {
			return nil, fmt.Errorf("--set takes a value as name=value, not %q", one)
		}
		sets[name] = value
	}
	return sets, nil
}

// namedOf lists the identifiers of skeletons, comma between them.
func namedOf(skeletons []*skeleton.Template) string {
	names := make([]string, len(skeletons))
	for i, template := range skeletons {
		names[i] = template.ID
	}
	return strings.Join(names, ", ")
}
