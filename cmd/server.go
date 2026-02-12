package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/urfave/cli/v3"
	"github.com/yaninyzwitty/cmc-cli/shared/config"
	"github.com/yaninyzwitty/cmc-cli/shared/display"
	"github.com/yaninyzwitty/cmc-cli/shared/provider"
	"github.com/yaninyzwitty/cmc-cli/shared/service"
)

func main() {
	app := buildCli()
	if err := app.Run(context.Background(), os.Args); err != nil {
		slog.Error("failed to run the cli", "error", err)
		os.Exit(1)
	}
}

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
				Name:    "env",
				Value:   "development",
				Usage:   "environment (development, production)",
				Sources: cli.EnvVars("APP_ENV"),
			},
			&cli.StringFlag{
				Name:    "provider",
				Value:   "coingecko",
				Usage:   "price data provider (coingecko)",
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
			&cli.BoolFlag{
				Name:    "no-color",
				Usage:   "disable colored output",
				Sources: cli.EnvVars("NO_COLOR"),
			},
		},
		Commands: []*cli.Command{
			renderConfigCmd(),
			priceCmd(),
		},
	}
}

func renderConfigCmd() *cli.Command {
	return &cli.Command{
		Name:      "render-config",
		Usage:     "Render server configuration template",
		ArgsUsage: " ",
		Action: func(ctx context.Context, c *cli.Command) error {
			cfg, err := config.Load(
				config.WithEnv(c.String("env")),
				config.WithConfigDir(c.String("config")),
			)
			if err != nil {
				return cli.Exit(fmt.Errorf("unable to load configuration environment: %w", err), 1)
			}
			fmt.Println(cfg.Format)
			return nil
		},
	}
}

func priceCmd() *cli.Command {
	return &cli.Command{
		Name:      "price",
		Usage:     "Get current cryptocurrency prices",
		ArgsUsage: "[symbols...]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "fiat",
				Value:   "USD",
				Usage:   "fiat currency for price conversion",
				Sources: cli.EnvVars("PRICE_FIAT"),
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			symbols := c.Args().Slice()
			if len(symbols) == 0 {
				symbols = c.Root().StringSlice("symbol")
			}
			if len(symbols) == 0 {
				return cli.Exit("no symbols provided. Use --symbol or pass symbols as arguments", 1)
			}

			fiat := c.String("fiat")
			if fiat == "" {
				fiat = c.Root().String("fiat")
			}

			useColor := !c.Bool("no-color") && !c.Root().Bool("no-color") && isTerminal()

			prov := newProvider(c.Root().String("provider"))
			svc, err := service.NewPriceService(prov)
			if err != nil {
				return cli.Exit(fmt.Errorf("failed to initialize price service: %w", err), 1)
			}
			formatter := display.NewFormatter(
				display.WithWriter(os.Stdout),
				display.WithColor(useColor),
			)

			prices, err := svc.GetPrices(ctx, symbols, fiat)
			if err != nil {
				return cli.Exit(fmt.Errorf("failed to fetch prices: %w", err), 1)
			}

			return formatter.Display(prices)
		},
	}
}

func newProvider(name string) provider.Provider {
	switch name {
	case "coingecko":
		return provider.NewCoinGecko()
	default:
		return provider.NewCoinGecko()
	}
}

func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
