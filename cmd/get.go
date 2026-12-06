package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/GhanshyamJha05/devtool-cli/internal/utils"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var (
	saveFile    string
	forceSave   bool
	httpMethod  string
	httpHeader  []string
	httpBody    string
	bodyFile    string
	maxBody     int64
	failOnError bool
)

type progressReader struct {
	io.Reader
	bar *pterm.ProgressbarPrinter
}

func (pr *progressReader) Read(p []byte) (n int, err error) {
	n, err = pr.Reader.Read(p)
	if pr.bar != nil && n > 0 {
		pr.bar.Add(n)
	}
	return
}

var getCmd = &cobra.Command{
	Use:   "get <url>",
	Short: "Fetch API data and display response",
	Long: `Fetch data from any HTTP/HTTPS URL and display the response.
Supports custom HTTP methods, headers, request bodies, saving output to a file, and verbose debug mode.

Examples:
  devtool get https://jsonplaceholder.typicode.com/posts/1
  devtool get https://api.github.com/users/octocat --save user.json
  devtool get https://httpbin.org/post -X POST -H "Content-Type: application/json" -d '{"ok":true}'
  devtool get https://httpbin.org/get --verbose`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		rawURL := args[0]

		if Verbose {
			utils.PrintDebug(fmt.Sprintf("Target URL: %s (%s)", rawURL, httpMethod))
		}

		var bodyReader io.Reader
		if bodyFile != "" {
			f, err := os.Open(bodyFile)
			if err != nil {
				utils.PrintError(fmt.Sprintf("Failed to open body file: %v", err))
				return fmt.Errorf("failed to open body file %q: %w", bodyFile, err)
			}
			defer f.Close()
			bodyReader = f
		} else if httpBody != "" {
			bodyReader = strings.NewReader(httpBody)
		}

		utils.PrintInfo(fmt.Sprintf("Fetching data from %s...", rawURL))

		resp, err := utils.FetchWithOptions(utils.RequestOptions{
			URL:     rawURL,
			Method:  httpMethod,
			Headers: httpHeader,
			Body:    bodyReader,
		})
		if err != nil {
			utils.PrintError(err.Error())
			return err
		}
		defer resp.BodyReader.Close()

		// Display response metadata
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			utils.PrintSuccess(fmt.Sprintf("Status: %s  |  Time: %s", resp.Status, resp.Duration.Round(1000000)))
		} else {
			utils.PrintWarning(fmt.Sprintf("Status: %s  |  Time: %s", resp.Status, resp.Duration.Round(1000000)))
			if failOnError {
				resp.BodyReader.Close()
				return fmt.Errorf("request failed with status %s", resp.Status)
			}
		}

		if Verbose {
			utils.PrintDebug(fmt.Sprintf("Content-Type: %s", resp.Headers.Get("Content-Type")))
			utils.PrintDebug(fmt.Sprintf("Content-Length: %s", resp.Headers.Get("Content-Length")))
		}

		// Save to file or stream to stdout
		if saveFile != "" {
			if !forceSave {
				if _, err := os.Stat(saveFile); err == nil {
					utils.PrintError(fmt.Sprintf("File %s already exists. Use --force to overwrite.", saveFile))
					return fmt.Errorf("file exists: %s", saveFile)
				}
			}

			file, err := os.Create(saveFile)
			if err != nil {
				utils.PrintError(fmt.Sprintf("Failed to create file: %s", err.Error()))
				return fmt.Errorf("failed to create file %q: %w", saveFile, err)
			}
			defer file.Close()

			var reader io.Reader = resp.BodyReader
			var bar *pterm.ProgressbarPrinter
			if resp.ContentLength > 0 {
				bar, _ = pterm.DefaultProgressbar.WithTotal(int(resp.ContentLength)).WithTitle("Downloading").Start()
				reader = &progressReader{Reader: resp.BodyReader, bar: bar}
			}

			written, err := io.Copy(file, reader)
			if bar != nil {
				bar.Stop()
			}

			if err != nil {
				utils.PrintError(fmt.Sprintf("Failed to save: %s", err.Error()))
				return fmt.Errorf("failed to save response: %w", err)
			}
			utils.PrintSuccess(fmt.Sprintf("Response saved to %s (%d bytes)", saveFile, written))
			return nil
		}

		fmt.Println()
		if maxBody > 0 {
			limited := io.LimitReader(resp.BodyReader, maxBody)
			if _, err := io.Copy(os.Stdout, limited); err != nil {
				return fmt.Errorf("failed to read response body: %w", err)
			}
			// Check if there are unread bytes beyond maxBody
			var extra [1]byte
			n, _ := resp.BodyReader.Read(extra[:])
			if n > 0 {
				fmt.Println()
				utils.PrintWarning(fmt.Sprintf("Response truncated at --max-body limit (%d bytes). Use --save or increase --max-body.", maxBody))
			} else {
				fmt.Println()
			}
		} else {
			if _, err := io.Copy(os.Stdout, resp.BodyReader); err != nil {
				return fmt.Errorf("failed to read response body: %w", err)
			}
			fmt.Println()
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
	getCmd.Flags().StringVarP(&saveFile, "save", "s", "", "save response to a file (e.g., --save output.json)")
	getCmd.Flags().BoolVarP(&forceSave, "force", "f", false, "force overwrite if file already exists")
	getCmd.Flags().StringVarP(&httpMethod, "method", "X", "GET", "HTTP method to use (GET, POST, PUT, DELETE, etc.)")
	getCmd.Flags().StringArrayVarP(&httpHeader, "header", "H", nil, "custom HTTP header in 'Key: Value' format (repeatable)")
	getCmd.Flags().StringVarP(&httpBody, "body", "d", "", "request body string")
	getCmd.Flags().StringVar(&bodyFile, "body-file", "", "read request body from a file")
	getCmd.Flags().Int64Var(&maxBody, "max-body", 10*1024*1024, "maximum response bytes to print to stdout (0 for unlimited)")
	getCmd.Flags().BoolVar(&failOnError, "fail", false, "return non-zero exit code on HTTP status >= 400")
	getCmd.MarkFlagsMutuallyExclusive("body", "body-file")
}
