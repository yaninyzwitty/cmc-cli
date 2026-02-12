package display

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/yaninyzwitty/cmc-cli/shared/provider"
)

const (
	colorReset = "\033[0m"
	colorGreen = "\033[32m"
	colorRed   = "\033[31m"
	colorCyan  = "\033[36m"
	colorBold  = "\033[1m"
)

type Formatter struct {
	writer       io.Writer
	useColor     bool
	maxLineWidth int
}

type formatterOption func(*Formatter)

func WithWriter(w io.Writer) formatterOption {
	return func(f *Formatter) {
		if w != nil {
			f.writer = w
		}
	}
}

func WithColor(enabled bool) formatterOption {
	return func(f *Formatter) {
		f.useColor = enabled
	}
}

func WithMaxLineWidth(width int) formatterOption {
	return func(f *Formatter) {
		if width > 0 {
			f.maxLineWidth = width
		}
	}
}

func NewFormatter(opts ...formatterOption) *Formatter {
	f := &Formatter{
		writer:       os.Stdout,
		useColor:     true,
		maxLineWidth: 80,
	}
	for _, opt := range opts {
		opt(f)
	}
	return f
}

func (f *Formatter) Display(prices []provider.PriceData) error {
	if len(prices) == 0 {
		return nil
	}

	if len(prices) == 1 {
		return f.displaySingle(prices[0])
	}
	return f.displayTable(prices)
}

func (f *Formatter) displaySingle(p provider.PriceData) error {
	var sb strings.Builder

	sb.WriteString(f.colorize("┌─────────────────────────────────────\n", colorCyan))
	sb.WriteString(fmt.Sprintf("│ %s (%s)\n", f.colorize(p.Name, colorBold), p.Symbol))
	sb.WriteString(f.colorize("├─────────────────────────────────────\n", colorCyan))
	sb.WriteString(fmt.Sprintf("│ %-13s %s %s\n", "Price:", f.formatPrice(p.CurrentPrice), p.Currency))
	sb.WriteString(fmt.Sprintf("│ %-13s %s\n", "Market Cap:", f.formatMarketCap(p.MarketCap)))
	sb.WriteString(fmt.Sprintf("│ %-13s %s\n", "24h Change:", f.formatChange(p.PriceChangePct)))
	sb.WriteString(f.colorize("├─────────────────────────────────────\n", colorCyan))
	sb.WriteString(fmt.Sprintf("│ %-13s %s\n", "7d Trend:", f.sparkline(p.Sparkline, 20)))
	sb.WriteString(f.colorize("└─────────────────────────────────────\n", colorCyan))

	_, err := fmt.Fprint(f.writer, sb.String())
	return err
}

func (f *Formatter) displayTable(prices []provider.PriceData) error {
	tw := tabwriter.NewWriter(f.writer, 0, 0, 2, ' ', 0)

	fmt.Fprintln(tw, f.colorize("SYMBOL\tNAME\tPRICE\t24H CHANGE\tMARKET CAP\t7D TREND", colorBold))
	fmt.Fprintln(tw, strings.Repeat("─", f.maxLineWidth))

	for _, p := range prices {
		fmt.Fprintf(tw, "%s\t%s\t%s %s\t%s\t%s\t%s\n",
			f.colorize(p.Symbol, colorBold),
			f.truncate(p.Name, 12),
			f.formatPrice(p.CurrentPrice),
			p.Currency,
			f.formatChange(p.PriceChangePct),
			f.formatMarketCap(p.MarketCap),
			f.sparkline(p.Sparkline, 12),
		)
	}

	return tw.Flush()
}

func (f *Formatter) formatPrice(price float64) string {
	switch {
	case price >= 1000:
		return f.formatWithCommas(price, 2)
	case price >= 1:
		return fmt.Sprintf("%.4f", price)
	case price >= 0.01:
		return fmt.Sprintf("%.6f", price)
	default:
		return fmt.Sprintf("%.8f", price)
	}
}

func (f *Formatter) formatWithCommas(n float64, decimals int) string {
	prefix := ""
	if n < 0 {
		prefix = "-"
		n = -n
	}

	format := fmt.Sprintf("%%.%df", decimals)
	parts := strings.Split(fmt.Sprintf(format, n), ".")

	intPart := parts[0]
	for i := len(intPart) - 3; i > 0; i -= 3 {
		intPart = intPart[:i] + "," + intPart[i:]
	}

	if len(parts) == 2 {
		return prefix + intPart + "." + parts[1]
	}
	return prefix + intPart
}

func (f *Formatter) formatMarketCap(cap float64) string {
	switch {
	case cap >= 1e12:
		return fmt.Sprintf("$%.2fT", cap/1e12)
	case cap >= 1e9:
		return fmt.Sprintf("$%.2fB", cap/1e9)
	case cap >= 1e6:
		return fmt.Sprintf("$%.2fM", cap/1e6)
	default:
		return fmt.Sprintf("$%.0f", cap)
	}
}

func (f *Formatter) formatChange(pct float64) string {
	if pct >= 0 {
		return f.colorize(fmt.Sprintf("▲ %.2f%%", pct), colorGreen)
	}
	return f.colorize(fmt.Sprintf("▼ %.2f%%", math.Abs(pct)), colorRed)
}

func (f *Formatter) sparkline(prices []float64, maxLen int) string {
	if len(prices) < 2 {
		return "N/A"
	}

	blocks := []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

	minPrice, maxPrice := prices[0], prices[0]
	for _, p := range prices {
		if p < minPrice {
			minPrice = p
		}
		if p > maxPrice {
			maxPrice = p
		}
	}

	if maxPrice == minPrice {
		return strings.Repeat(string(blocks[3]), min(maxLen, len(prices)))
	}

	step := 1
	if len(prices) > maxLen {
		step = len(prices) / maxLen
	}

	result := make([]rune, 0, maxLen)
	for i := 0; i < len(prices) && len(result) < maxLen; i += step {
		normalized := (prices[i] - minPrice) / (maxPrice - minPrice)
		idx := int(normalized * float64(len(blocks)-1))
		if idx < 0 {
			idx = 0
		}
		if idx >= len(blocks) {
			idx = len(blocks) - 1
		}
		result = append(result, blocks[idx])
	}

	return string(result)
}

func (f *Formatter) truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-1]) + "…"
}

func (f *Formatter) colorize(text, color string) string {
	if !f.useColor {
		return text
	}
	return color + text + colorReset
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
