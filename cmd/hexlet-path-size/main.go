package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"code"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:      "hexlet-path-size",
		Usage:     "print size of a file or directory; supports -r (recursive), -H (human-readable), -a (include hidden)",
		ArgsUsage: "<path>",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "recursive",
				Aliases:     []string{"r"},
				Usage:       "recursive size of directories",
				DefaultText: "false",
			},
			&cli.BoolFlag{
				Name:        "human",
				Aliases:     []string{"H"},
				Usage:       "human-readable sizes (auto-select unit)",
				DefaultText: "false",
			},
			&cli.BoolFlag{
				Name:        "all",
				Aliases:     []string{"a"},
				Usage:       "include hidden files and directories",
				DefaultText: "false",
			},
		},
		Action: calculateAndPrintPathSize,
	}

	err := cmd.Run(context.Background(), os.Args)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func calculateAndPrintPathSize(_ context.Context, cmd *cli.Command) error {
	args := cmd.Args()
	if args.Len() != 1 {
		return errors.New("only one path is allowed")
	}

	path := args.First()
	size, err := code.GetPathSize(path, cmd.Bool("all"), cmd.Bool("recursive"))
	if err != nil {
		return err
	}

	formattedSize := code.FormatSize(size, cmd.Bool("human"))
	_, err = fmt.Fprintf(cmd.Writer, "%s\t%s\n", formattedSize, path)
	return err
}
