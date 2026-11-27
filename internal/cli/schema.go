package cli

import (
	"github.com/spf13/cobra"
)

var schemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Register and inspect payload schemas",
	Long: `Register and inspect payload schemas.

A schema is JSON Schema plus one annotation: ` + "`ordered_enum`" + `. Marking a
property's ` + "`enum`" + ` as ordered declares that its values run from first to
last, and that declaration is what makes ordered threshold comparisons —
` + "`any(risk >= medium)`" + ` — mean something. Docket learns the ORDER from the
document; it never learns what the values mean.

A registered name@version is frozen, exactly as a workflow is: re-registering
the same bytes is a success that changes nothing, and re-registering different
bytes is a CONFLICT. A run pins the schema its payloads are validated against,
so the bytes cannot be swapped underneath it.

A registered version is never deleted. ` + "`schema deprecate`" + ` retires one
from service: it stays readable and keeps serving the runs that pinned it, but
new payload references to it are refused and ` + "`schema list`" + ` hides it
unless --deprecated is passed.`,
}

func init() {
	rootCmd.AddCommand(schemaCmd)
}
