// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/cve"
	"github.com/neurophant/succubus/internal/skeleton"
	"github.com/neurophant/succubus/templates"
)

// firstYear is the year the copyright designation of the CVE Program starts from, as the
// footer of its site states it. The license of the CVE List asks every copy to carry the
// designation and the license.
const firstYear = 1999

func newCVECommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "cve --data <dir> [--kev <file>] [--since <date>] [--kev-only] [--product <text>] [--cwe <id>] [--limit <n>]",
		Short:   "Pick the records of a local copy of the CVE List, with the skeleton that imitates each",
		GroupID: groupAuthor,
		Example: `# the newest twenty records of a local copy of the CVE List
succubus cve --data cvelistV5 --limit 20`,
		Args: cobra.NoArgs,
		RunE: runCVE,
	}
	cmd.Flags().String("data", "", "the directory of a local copy of the CVE List")
	cmd.Flags().String("kev", "", "the file of the catalog of known exploited vulnerabilities of CISA")
	cmd.Flags().String("since", "", "the day of publication at the least, as YYYY-MM-DD")
	cmd.Flags().Bool("kev-only", false, "the records of the catalog alone; needs --kev")
	cmd.Flags().String("product", "", "the text a product or a vendor of the record holds, without regard to case")
	cmd.Flags().String("cwe", "", "the weakness of the record, as the dictionary names it: CWE-<number>")
	cmd.Flags().Uint("limit", 0, "how many records at the most, the newest of the order; 0: no limit")
	return cmd
}

// runCVE reads a local copy of the CVE List, keeps the records the flags ask for and prints
// them as a table: the identifier, the day of publication, the products, the weaknesses,
// whether the catalog of known exploited vulnerabilities names the record — when the catalog
// is named — and the skeletons that imitate its weaknesses. The command opens no connection
// and writes nothing.
func runCVE(cmd *cobra.Command, _ []string) error {
	data, _ := cmd.Flags().GetString("data")
	if data == "" {
		return errors.New("--data names the directory of a local copy of the CVE List")
	}
	filter := cve.Filter{}
	filter.KEVOnly, _ = cmd.Flags().GetBool("kev-only")
	filter.Product, _ = cmd.Flags().GetString("product")
	weakness, _ := cmd.Flags().GetString("cwe")
	filter.CWE = strings.ToUpper(strings.TrimSpace(weakness))
	if filter.CWE != "" && !cve.ValidWeakness(filter.CWE) {
		return fmt.Errorf("--cwe names %q: a weakness is CWE- and the number of the dictionary", weakness)
	}
	if since, _ := cmd.Flags().GetString("since"); since != "" {
		day, err := time.ParseInLocation("2006-01-02", since, time.UTC)
		if err != nil {
			return fmt.Errorf("--since names %q: a day is YYYY-MM-DD", since)
		}
		filter.Since = day
	}
	limit, _ := cmd.Flags().GetUint("limit")
	filter.Limit = int(limit)

	classes, err := cve.ParseClasses(templates.Classes())
	if err != nil {
		return err
	}
	catalogFile, _ := cmd.Flags().GetString("kev")
	if filter.KEVOnly && catalogFile == "" {
		return errors.New("--kev-only needs --kev, the file of the catalog of known exploited vulnerabilities")
	}
	catalog := cve.Catalog{}
	if catalogFile != "" {
		raw, err := os.ReadFile(catalogFile) //nolint:gosec // the path is the operator's own
		if err != nil {
			return err
		}
		if catalog, err = cve.ParseCatalog(raw); err != nil {
			return err
		}
	}
	tree, err := localCopy(data)
	if err != nil {
		return err
	}
	records, unread, err := cve.Load(tree)
	if err != nil {
		return err
	}
	return writePicked(cmd.OutOrStdout(), cve.Select(records, filter, catalog, classes), catalogFile != "", unread)
}

// localCopy returns the directory of a local copy of the CVE List as a file system; a path
// that is no directory is refused.
func localCopy(dir string) (fs.FS, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is no directory", dir)
	}
	return os.DirFS(dir), nil
}

// writePicked prints the selection as a table; under it, when the copy holds records that
// could not be read, how many and the first of them; and under them the designation and the
// license the CVE List asks a copy to carry.
func writePicked(w io.Writer, rows []cve.Row, withCatalog bool, unread []cve.Unread) error {
	head := "CVE\tPUBLISHED\tPRODUCT\tCWE\t"
	if withCatalog {
		head += "KEV\t"
	}
	table := newTable(w)
	if _, err := fmt.Fprintln(table, head+"SKELETON"); err != nil {
		return err
	}
	for _, row := range rows {
		cells := []string{row.ID, day(row.Published), leading(row.Products), listed(row.Weaknesses)}
		if withCatalog {
			cells = append(cells, known(row.KEV))
		}
		cells = append(cells, listed(row.Skeletons))
		if _, err := fmt.Fprintln(table, strings.Join(cells, "\t")); err != nil {
			return err
		}
	}
	if err := table.Flush(); err != nil {
		return err
	}
	if len(unread) > 0 {
		if _, err := fmt.Fprintf(w, "Records of the copy that could not be read, and stand in no selection: %d; the first: %s\n",
			len(unread), unread[0]); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "The CVE List: Copyright © %d-%d, The MITRE Corporation. Used under the CVE Program Terms of Use, https://www.cve.org/Legal/TermsOfUse\n",
		firstYear, time.Now().UTC().Year())
	return err
}

// listed joins the names of a list into a cell; an empty list reads as a dash.
func listed(names []string) string {
	if len(names) == 0 {
		return "-"
	}
	return strings.Join(names, ", ")
}

// leading writes the products of a record into a cell: the first of them names the record,
// and the count says how many more stand behind it. A record without a product reads as a dash.
func leading(names []string) string {
	if len(names) == 0 {
		return "-"
	}
	if len(names) == 1 {
		return names[0]
	}
	return fmt.Sprintf("%s (+%d)", names[0], len(names)-1)
}

// known prints whether the catalog names a record.
func known(kev bool) string {
	if kev {
		return "yes"
	}
	return "-"
}

// day prints a day of the calendar; a record that names none reads none.
func day(at time.Time) string {
	if at.IsZero() {
		return "none is named"
	}
	return at.Format("2006-01-02")
}

// ofRecord is what the command fills into the instruction on a record: the record itself and
// the skeleton of its class. The skeleton named on the command line stands when one is named;
// else the first of the class of the first weakness of the record that the table names; when
// the table names none of them, the instruction stands without a skeleton and says so.
func ofRecord(record cve.Record, classes cve.Classes, skeletons []*skeleton.Template, named string) (map[string]string, error) {
	template := skeleton.Find(skeletons, named)
	if named != "" && template == nil {
		return nil, fmt.Errorf("no skeleton of the binary is named %q; the skeletons are %s", named, namedOf(skeletons))
	}
	if named == "" {
		if _, lead := classes.Lead(record.Weaknesses); len(lead) > 0 {
			template = skeleton.Find(skeletons, lead[0])
		}
	}
	parts := map[string]string{
		"cve":         record.ID,
		"published":   day(record.Published),
		"products":    namedList(record.Products),
		"weaknesses":  namedList(record.Weaknesses),
		"description": record.Description,
		"references":  links(record.References),
		"year":        strconv.Itoa(time.Now().UTC().Year()),
	}
	if template == nil {
		parts["skeleton"] = "No skeleton of the binary imitates the weakness of this record. Write the labyrinth from the record alone."
	} else {
		parts["skeleton"] = "```yaml\n" + template.Text() + "\n```"
	}
	if parts["description"] == "" {
		parts["description"] = "The record carries no description in English."
	}
	return parts, nil
}

// namedList joins a list of names; an empty list reads as one.
func namedList(names []string) string {
	if len(names) == 0 {
		return "none is named"
	}
	return strings.Join(names, ", ")
}

// links writes the links of a record one to a line, as a list; a record without links reads as one.
func links(references []string) string {
	if len(references) == 0 {
		return "  - none is named"
	}
	lines := make([]string, len(references))
	for i, reference := range references {
		lines[i] = "  - " + reference
	}
	return strings.Join(lines, "\n")
}
