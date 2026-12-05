package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/GhanshyamJha05/devtool-cli/internal/utils"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var timeUnit string

var timeCmd = &cobra.Command{
	Use:   "time <timestamp|now>",
	Short: "Convert Unix timestamps to human-readable dates",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		input := args[0]

		if input == "now" {
			now := time.Now()
			pterm.Success.Printf("Current Unix Epoch: %d\n", now.Unix())
			pterm.Info.Printf("Local Time: %s\n", now.Format(time.RFC1123))
			pterm.Info.Printf("UTC Time:   %s\n", now.UTC().Format(time.RFC1123))
			return nil
		}

		// Attempt to parse as int64
		epoch, err := strconv.ParseInt(input, 10, 64)
		if err != nil {
			utils.PrintError("Invalid timestamp format. Provide a valid Unix epoch (e.g. 1700000000) or 'now'.")
			return fmt.Errorf("invalid timestamp format %q: %w", input, err)
		}

		t, detectedFormat, err := parseEpochWithUnit(epoch, timeUnit)
		if err != nil {
			utils.PrintError(err.Error())
			return err
		}
		pterm.Info.Printf("Detected format: %s\n", detectedFormat)

		fmt.Println()
		pterm.Success.Printf("Local Time: %s\n", t.Format(time.RFC1123))
		pterm.Success.Printf("UTC Time:   %s\n", t.UTC().Format(time.RFC1123))

		// Tell relative time
		if t.Before(time.Now()) {
			pterm.DefaultBasicText.Printf("(%s ago)\n", time.Since(t).Round(time.Second))
		} else {
			pterm.DefaultBasicText.Printf("(in %s)\n", time.Until(t).Round(time.Second))
		}

		return nil
	},
}

func parseEpochWithUnit(epoch int64, unit string) (time.Time, string, error) {
	u := strings.ToLower(strings.TrimSpace(unit))
	if u == "" || u == "auto" {
		abs := epoch
		if abs < 0 {
			abs = -abs
		}
		switch {
		case abs >= 1_000_000_000_000_000_000: // 19+ digits: nanoseconds
			return time.Unix(0, epoch), "Nanoseconds", nil
		case abs >= 100_000_000_000_000: // 15-18 digits: microseconds
			return time.UnixMicro(epoch), "Microseconds", nil
		case abs >= 100_000_000_000: // 12-14 digits: milliseconds
			return time.UnixMilli(epoch), "Milliseconds", nil
		default: // <= 11 digits: seconds
			return time.Unix(epoch, 0), "Seconds", nil
		}
	}

	switch u {
	case "s", "sec", "second", "seconds":
		return time.Unix(epoch, 0), "Seconds", nil
	case "ms", "milli", "millisecond", "milliseconds":
		return time.UnixMilli(epoch), "Milliseconds", nil
	case "us", "µs", "micro", "microsecond", "microseconds":
		return time.UnixMicro(epoch), "Microseconds", nil
	case "ns", "nano", "nanosecond", "nanoseconds":
		return time.Unix(0, epoch), "Nanoseconds", nil
	default:
		return time.Time{}, "", fmt.Errorf("invalid unit %q: must be auto, s, ms, us, or ns", unit)
	}
}

func init() {
	rootCmd.AddCommand(timeCmd)
	timeCmd.Flags().StringVarP(&timeUnit, "unit", "u", "auto", "timestamp unit (auto, s, ms, us, ns)")
}
