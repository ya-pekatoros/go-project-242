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
		Usage:     "print size of a file or directory",
		ArgsUsage: "<path>",
		Action:    printPathSize,
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printPathSize(_ context.Context, cmd *cli.Command) error {
	args := cmd.Args()
	if args.Len() != 1 {
		return errors.New("only one path is allowed")
	}

	path := args.First()
	size, err := code.GetPathSize(path)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(cmd.Writer, "%dB\t%s\n", size, path)
	return err
}
