package cmd

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"os"

	"github.com/GhanshyamJha05/devtool-cli/internal/utils"

	"github.com/spf13/cobra"
)

var useMD5 bool
var useSHA256 bool
var isString bool

var hashCmd = &cobra.Command{
	Use:   "hash <file_or_string>",
	Short: "Compute MD5 or SHA-256 hash",
	Long: `Compute the MD5 or SHA-256 hash of a file (default) or a direct string.
Files are streamed (not read entirely into memory), so large files are safe.

Example:
  devtool hash config.json
  devtool hash --md5 config.json
  devtool hash --string "my secret string"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]

		var h hash.Hash
		if useMD5 {
			h = md5.New()
		} else {
			// default to SHA256 if nothing or only sha256 is specified
			h = sha256.New()
		}

		if isString {
			if _, err := io.WriteString(h, target); err != nil {
				utils.PrintError(fmt.Sprintf("Failed to hash string: %v", err))
				return err
			}
		} else {
			file, err := os.Open(target)
			if err != nil {
				utils.PrintError(fmt.Sprintf("Failed to open file: %v", err))
				return err
			}
			defer file.Close()

			if _, err := io.Copy(h, file); err != nil {
				utils.PrintError(fmt.Sprintf("Failed to read file: %v", err))
				return err
			}
		}

		fmt.Printf("%x\n", h.Sum(nil))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(hashCmd)
	hashCmd.Flags().BoolVar(&useMD5, "md5", false, "compute MD5 hash instead of SHA-256")
	hashCmd.Flags().BoolVar(&useSHA256, "sha256", true, "compute SHA-256 hash (default)")
	hashCmd.Flags().BoolVar(&isString, "string", false, "treat the argument as a string rather than a filepath")
	hashCmd.MarkFlagsMutuallyExclusive("md5", "sha256")
}
