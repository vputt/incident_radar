package config

import (
	"flag"
	"io"
)

type flagValues struct {
	path   string
	format string
	output string
	from   string
	to     string
}

func newFlagSet(values *flagValues) *flag.FlagSet {
	flagSet := flag.NewFlagSet("incident-radar", flag.ContinueOnError)
	flagSet.SetOutput(io.Discard)
	registerFlags(flagSet, values)

	return flagSet
}

func registerFlags(flagSet *flag.FlagSet, values *flagValues) {
	flagSet.StringVar(&values.path, "path", "", "Path to the input file")
	flagSet.StringVar(&values.path, "p", "", "Path to the input file (shorthand)")
	flagSet.StringVar(&values.format, "format", string(DefaultFormat), "Report format")
	flagSet.StringVar(&values.format, "f", string(DefaultFormat), "Report format (shorthand)")
	flagSet.StringVar(&values.output, "output", "", "Path to the output file")
	flagSet.StringVar(&values.output, "o", "", "Path to the output file (shorthand)")
	flagSet.StringVar(&values.from, "from", "", "Start date for the time range")
	flagSet.StringVar(&values.to, "to", "", "End date for the time range")
}
