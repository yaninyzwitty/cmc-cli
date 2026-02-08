package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/urfave/cli/v3"
	"github.com/yaninyzwitty/cmc-cli/shared/config"
)

// entry point for cmc-cli
func main() {
	app := buildCli()
	if err := app.Run(context.Background(), os.Args); err != nil {
		slog.Error("failed to run the cli", "error", err)
		os.Exit(1)
	}
}

// buildCli is the main entrypoint for cmc-cli
func buildCli() *cli.Command {
	return &cli.Command{
		Name:    "cmc-cli",
		Usage:   "Command line cli for viewing live crypto prices",
		Version: "0.1.0",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "config",
				Aliases:  []string{"c"},
				Usage:    "path to the configuration code",
				Sources:  cli.EnvVars("APP_CONFIG"),
				Required: true,
			},
			&cli.BoolFlag{
				Name:    "dev",
				Usage:   "enable development mode (unsafe defaults)",
				Sources: cli.EnvVars("APP_DEV"),
			},
			&cli.StringFlag{
				Name:    "log-level",
				Value:   "info",
				Usage:   "log level (debug, info, warn, error)",
				Sources: cli.EnvVars("LOG_LEVEL"),
			},
			&cli.StringFlag{
				Name:    "provider",
				Value:   "coingecko",
				Usage:   "price data provider (coingecko, binance, kraken)",
				Sources: cli.EnvVars("COIN_PROVIDER"),
			},
			&cli.StringSliceFlag{
				Name:    "symbol",
				Aliases: []string{"s"},
				Usage:   "crypto symbol(s), e.g. BTC, ETH, SOL",
			},
			&cli.StringFlag{
				Name:    "fiat",
				Value:   "USD",
				Usage:   "fiat currency (USD, EUR, KES)",
				Sources: cli.EnvVars("PRICE_FIAT"),
			},
		},
		Commands: []*cli.Command{
			{
				Name:      "render-config",
				Usage:     "Render server configuration template",
				ArgsUsage: " ",
				Action: func(ctx context.Context, c *cli.Command) error {
					cfg, err := config.Load(
						config.WithEnv(c.String("env")),
						config.WithConfigDir(c.String("config")),
					)
					if err != nil {
						return cli.Exit(fmt.Errorf("Unable to load configuration environment %w", err), 1)
					}
					fmt.Println(cfg.Format) //Todo fix this
					return nil

				},
			},
		},
	}

}
