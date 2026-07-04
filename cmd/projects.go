package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"omnifocus-cli/omni"
)

// valid project statuses, lowercased to match what projects.scpt emits.
var projectStatuses = []string{"active", "on-hold", "done", "dropped"}

var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "List OmniFocus projects",
	Long: "List all projects in the default OmniFocus document.\n\n" +
		"Output is aligned columns by default; use --json for raw JSON " +
		"(suitable for piping to jq).",
	Args: cobra.NoArgs,
	RunE: runProjects,
}

// flags
var (
	projectsJSON   bool
	projectsStatus string
)

func init() {
	rootCmd.AddCommand(projectsCmd)
	projectsCmd.Flags().
		BoolVar(&projectsJSON, "json", false, "emit raw JSON instead of a table")
	projectsCmd.Flags().
		StringVar(&projectsStatus, "status", "", "filter by status ("+strings.Join(projectStatuses, "|")+")")
}

func runProjects(cmd *cobra.Command, args []string) error {
	projects, err := omni.Projects()
	if err != nil {
		return err
	}

	if projectsStatus != "" {
		if !contains(projectStatuses, projectsStatus) {
			return fmt.Errorf(
				"invalid --status %q (valid: %s)",
				projectsStatus,
				strings.Join(projectStatuses, ", "),
			)
		}
		projects = filterByStatus(projects, projectsStatus)
	}

	if projectsJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(projects)
	}

	if len(projects) == 0 {
		fmt.Println("(no projects)")
		return nil
	}

	printTable(projects)
	return nil
}

// printTable writes the projects as space-padded columns. Column widths are
// derived from the widest value so everything lines up without an external
// table-writer dependency.
func printTable(projects []omni.Project) {
	idW := len("ID")
	statusW := len("STATUS")
	tasksW := len("TASKS")
	for _, p := range projects {
		if l := len(p.ID); l > idW {
			idW = l
		}
		if l := len(p.Status); l > statusW {
			statusW = l
		}
		if l := len(strconv.Itoa(p.TaskCount)); l > tasksW {
			tasksW = l
		}
	}

	fmt.Printf("%-*s  %-*s  %-*s  %s\n",
		idW, "ID",
		statusW, "STATUS",
		tasksW, "TASKS",
		"NAME",
	)
	for _, p := range projects {
		name := p.Name
		if p.Folder != "" {
			name = p.Name + "  [" + p.Folder + "]"
		}
		fmt.Printf("%-*s  %-*s  %-*d  %s\n",
			idW, p.ID,
			statusW, p.Status,
			tasksW, p.TaskCount,
			name,
		)
	}
}

func filterByStatus(projects []omni.Project, status string) []omni.Project {
	out := make([]omni.Project, 0, len(projects))
	for _, p := range projects {
		if p.Status == status {
			out = append(out, p)
		}
	}
	return out
}

func contains(haystack []string, needle string) bool {
	for _, h := range haystack {
		if h == needle {
			return true
		}
	}
	return false
}
