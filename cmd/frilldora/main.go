package main

import (
	"context"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

type cliOptions struct {
	pathToVisible   string
	pathToInvisible string
	outputPath      string
	inputPath       string
	useCompress     bool
	useCrypto       bool
}

func main() {
	opts := cliOptions{}

	cmd := &cli.Command{
		Name:  "Frilldora",
		Usage: "cloaking tool",
		Commands: []*cli.Command{
			{
				Name:  "hide",
				Usage: "hide invisible text",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Required:    true,
						Name:        "visible",
						Aliases:     []string{"v"},
						Usage:       "path to file with visible text",
						Destination: &opts.pathToVisible,
					},
					&cli.StringFlag{
						Required:    true,
						Name:        "invisible",
						Aliases:     []string{"i"},
						Usage:       "path to file with invisible text",
						Destination: &opts.pathToInvisible,
					},
					&cli.StringFlag{
						Required:    true,
						Name:        "output",
						Aliases:     []string{"o"},
						Usage:       "path to output file",
						Destination: &opts.outputPath,
					},
					&cli.BoolFlag{
						Name:        "compress",
						Aliases:     []string{"c"},
						Usage:       "compress invisible text",
						Destination: &opts.useCompress,
					},
					&cli.BoolFlag{
						Name:        "encrypt",
						Aliases:     []string{"e"},
						Usage:       "encrypt invisible text; the password comes from " + passwordEnv + " or a terminal prompt",
						Destination: &opts.useCrypto,
					},
				},
				Action: func(_ context.Context, _ *cli.Command) error {
					return cliHide(&opts)
				},
			},
			{
				Name:  "reveal",
				Usage: "reveal invisible text",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Required:    true,
						Name:        "input",
						Aliases:     []string{"i"},
						Usage:       "path to input file",
						Destination: &opts.inputPath,
					},
					&cli.StringFlag{
						Required:    true,
						Name:        "output",
						Aliases:     []string{"o"},
						Usage:       "path to output file",
						Destination: &opts.outputPath,
					},
					&cli.BoolFlag{
						Name:        "decompress",
						Aliases:     []string{"dc"},
						Usage:       "decompress invisible text",
						Destination: &opts.useCompress,
					},
					&cli.BoolFlag{
						Name:        "decrypt",
						Aliases:     []string{"d"},
						Usage:       "decrypt invisible text; the password comes from " + passwordEnv + " or a terminal prompt",
						Destination: &opts.useCrypto,
					},
				},
				Action: func(_ context.Context, _ *cli.Command) error {
					return cliReveal(&opts)
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
