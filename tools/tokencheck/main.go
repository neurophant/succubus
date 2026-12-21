// SPDX-License-Identifier: MIT

// Command tokencheck calibrates the estimate the tarpit makes of the tokens in the bodies
// it sends. It makes the bodies with the generator of the product — a document of every
// sort and of every size at every seed, and the inline bodies of the scenarios —, counts
// their tokens with real tokenizers, and states how far the estimate stands from the count.
//
// It is a tool of development outside the binary of the product: no tokenizer, and nothing
// else of it, runs on the side of the defender while the tarpit answers.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/neurophant/succubus/internal/generator"
	"github.com/neurophant/succubus/internal/tokens"
)

// The bounds of the criterion: the owner's design decisions. The estimate keeps the order
// of the count when, for every sort of content and every size, the median of est/real
// stands within its bounds, a tenth of it stands above the least tenth, and nine tenths of
// it below the most.
const (
	medianLeast = 0.67
	medianMost  = 1.5
	tenthLeast  = 0.5
	tenthMost   = 2.0
)

func main() {
	if err := run(os.Stdout, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tokencheck:", err)
		os.Exit(1)
	}
}

// run reads every body, counts its tokens and reports; the defaults of the command line
// are those of the calibration the plan runs.
func run(out io.Writer, args []string) error {
	flags := flag.NewFlagSet("tokencheck", flag.ContinueOnError)
	seeds := flags.Int("n", 20, "the seeds every sort of content is read over, at every size")
	sizes := flags.String("sizes", "16,64,256,512", "the sizes of a generated document, in kilobytes")
	encodings := flags.String("encodings", "cl100k_base,o200k_base", "the tokenizers the tokens are counted with")
	dir := flags.String("scenarios", "../../scenarios", "the directory of the scenarios whose inline bodies are read")
	first := flags.Uint64("seed", 1, "the first of the seeds")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *seeds < 1 {
		return errors.New("n: at least one seed is read")
	}
	kb, err := kilobytes(*sizes)
	if err != nil {
		return err
	}
	// Two sorts of content are inline bodies, and each sort of document the generator makes
	// is one too: each of them is looked for in what was counted.
	sorts := []tokens.Kind{tokens.Text, tokens.JSON}
	for _, name := range generator.Kinds() {
		kind, _ := tokens.Parse(name)
		sorts = append(sorts, kind)
	}
	samples, err := bodies(*dir, kb, *first, *seeds)
	if err != nil {
		return err
	}
	counted, err := count(samples, strings.Split(*encodings, ","))
	if err != nil {
		return err
	}
	return report(out, counted, sorts)
}

// kilobytes reads the sizes of the command line: numbers above zero, apart by commas.
func kilobytes(sizes string) ([]int, error) {
	var kb []int
	for _, size := range strings.Split(sizes, ",") {
		n, err := strconv.Atoi(size)
		if err != nil || n < 1 {
			return nil, fmt.Errorf("sizes: %q is no size in kilobytes", size)
		}
		kb = append(kb, n)
	}
	return kb, nil
}
