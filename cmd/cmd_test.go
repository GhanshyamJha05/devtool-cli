package cmd

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func resetAllFlags(c *cobra.Command) {
	c.Flags().VisitAll(func(f *pflag.Flag) {
		f.Changed = false
		if sv, ok := f.Value.(pflag.SliceValue); ok {
			_ = sv.Replace(nil)
		} else {
			_ = f.Value.Set(f.DefValue)
		}
	})
	for _, sub := range c.Commands() {
		resetAllFlags(sub)
	}
}

func runCommand(t *testing.T, args ...string) (string, error) {
	t.Helper()
	resetAllFlags(rootCmd)

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	var errBuf bytes.Buffer
	rootCmd.SetOut(w)
	rootCmd.SetErr(&errBuf)
	rootCmd.SetArgs(args)

	execErr := rootCmd.Execute()

	_ = w.Close()
	os.Stdout = oldStdout

	var outBuf bytes.Buffer
	_, _ = io.Copy(&outBuf, r)
	_ = r.Close()

	return outBuf.String() + errBuf.String(), execErr
}

func TestBase64Cmd(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{
			name: "encode",
			args: []string{"base64", "hello world"},
			want: base64.StdEncoding.EncodeToString([]byte("hello world")),
		},
		{
			name: "decode",
			args: []string{"base64", "--decode", "aGVsbG8gd29ybGQ="},
			want: "hello world",
		},
		{
			name:    "invalid base64",
			args:    []string{"base64", "-d", "!!!not-base64!!!"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runCommand(t, tc.args...)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v (out=%q)", err, tc.wantErr, out)
			}
			if !tc.wantErr && !strings.Contains(out, tc.want) {
				t.Errorf("output %q does not contain %q", out, tc.want)
			}
		})
	}
}

func TestUUIDCmd(t *testing.T) {
	out, err := runCommand(t, "uuid")
	if err != nil {
		t.Fatalf("uuid command failed: %v", err)
	}
	uuidRe := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	got := strings.TrimSpace(out)
	if !uuidRe.MatchString(got) {
		t.Errorf("invalid UUID v4 output: %q", got)
	}
}

func TestHashCmd(t *testing.T) {
	tmpDir := t.TempDir()
	sampleFile := filepath.Join(tmpDir, "sample.txt")
	if err := os.WriteFile(sampleFile, []byte("devtool"), 0644); err != nil {
		t.Fatal(err)
	}

	wantSHA := fmt.Sprintf("%x", sha256.Sum256([]byte("devtool")))
	wantMD5 := fmt.Sprintf("%x", md5.Sum([]byte("devtool")))

	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{
			name: "default sha256 string",
			args: []string{"hash", "--string", "devtool"},
			want: wantSHA,
		},
		{
			name: "explicit sha256 file",
			args: []string{"hash", "--sha256", sampleFile},
			want: wantSHA,
		},
		{
			name: "md5 string",
			args: []string{"hash", "--md5", "--string", "devtool"},
			want: wantMD5,
		},
		{
			name:    "mutually exclusive flags",
			args:    []string{"hash", "--md5", "--sha256", "--string", "devtool"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runCommand(t, tc.args...)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v (out=%q)", err, tc.wantErr, out)
			}
			if !tc.wantErr && !strings.Contains(out, tc.want) {
				t.Errorf("output %q does not contain %q", out, tc.want)
			}
		})
	}
}

func TestParseEpochWithUnit(t *testing.T) {
	tests := []struct {
		name       string
		epoch      int64
		unit       string
		wantFormat string
		wantYear   int
		wantErr    bool
	}{
		{
			name:       "10-digit seconds",
			epoch:      1700000000,
			unit:       "auto",
			wantFormat: "Seconds",
			wantYear:   2023,
		},
		{
			name:       "13-digit milliseconds",
			epoch:      1700000000000,
			unit:       "auto",
			wantFormat: "Milliseconds",
			wantYear:   2023,
		},
		{
			name:       "16-digit microseconds",
			epoch:      1700000000000000,
			unit:       "auto",
			wantFormat: "Microseconds",
			wantYear:   2023,
		},
		{
			name:       "19-digit nanoseconds",
			epoch:      1700000000000000000,
			unit:       "auto",
			wantFormat: "Nanoseconds",
			wantYear:   2023,
		},
		{
			name:       "explicit unit seconds for large number",
			epoch:      1700000000,
			unit:       "s",
			wantFormat: "Seconds",
			wantYear:   2023,
		},
		{
			name:    "invalid unit",
			epoch:   1700000000,
			unit:    "days",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotTime, gotFmt, err := parseEpochWithUnit(tc.epoch, tc.unit)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if gotFmt != tc.wantFormat {
				t.Errorf("format = %q, want %q", gotFmt, tc.wantFormat)
			}
			if gotTime.UTC().Year() != tc.wantYear {
				t.Errorf("year = %d, want %d", gotTime.UTC().Year(), tc.wantYear)
			}
		})
	}
}

func TestTimeCmd(t *testing.T) {
	if _, err := runCommand(t, "time", "now"); err != nil {
		t.Fatalf("time now failed: %v", err)
	}
	if _, err := runCommand(t, "time", "1700000000000000", "--unit", "us"); err != nil {
		t.Fatalf("time with --unit us failed: %v", err)
	}
	if _, err := runCommand(t, "time", "notanumber"); err == nil {
		t.Fatalf("expected error for invalid timestamp")
	}
}

func TestJWTCmd(t *testing.T) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"sub":"123","exp":%d}`, time.Now().Add(time.Hour).Unix())))
	token := header + "." + payload + ".signature"

	out, err := runCommand(t, "jwt", token)
	if err != nil {
		t.Fatalf("jwt command failed: %v", err)
	}
	if !strings.Contains(out, "HS256") || !strings.Contains(out, "123") {
		t.Errorf("unexpected jwt output: %q", out)
	}

	if _, err := runCommand(t, "jwt", "invalid.token"); err == nil {
		t.Fatalf("expected error for malformed JWT")
	}
}

func TestFormatCmdInPlaceCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	validFile := filepath.Join(tmpDir, "valid.json")
	invalidFile := filepath.Join(tmpDir, "invalid.json")

	if err := os.WriteFile(validFile, []byte(`{"a":1,"b":2}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(invalidFile, []byte(`{invalid`), 0644); err != nil {
		t.Fatal(err)
	}

	// Single file invalid --in-place should fail and NOT leave .tmp behind
	if _, err := runCommand(t, "format", invalidFile, "--in-place"); err == nil {
		t.Fatalf("expected error formatting invalid JSON")
	}
	if _, err := os.Stat(invalidFile + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("temp file %s.tmp was not cleaned up", invalidFile)
	}

	// Directory --in-place should format valid.json and clean up invalid.json.tmp
	if _, err := runCommand(t, "format", tmpDir, "--in-place"); err != nil {
		t.Fatalf("directory format failed: %v", err)
	}
	if _, err := os.Stat(invalidFile + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("temp file %s.tmp was not cleaned up in dir mode", invalidFile)
	}
	formatted, err := os.ReadFile(validFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(formatted), "\n") {
		t.Errorf("expected pretty-printed JSON, got %q", string(formatted))
	}
}

func TestCleanAndUndoIdempotency(t *testing.T) {
	tmpDir := t.TempDir()
	f1 := filepath.Join(tmpDir, "photo.png")
	f2 := filepath.Join(tmpDir, "notes.txt")
	if err := os.WriteFile(f1, []byte("png"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("txt"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := runCommand(t, "clean", tmpDir); err != nil {
		t.Fatalf("clean failed: %v", err)
	}

	movedPhoto := filepath.Join(tmpDir, "Images", "photo.png")
	if _, err := os.Stat(movedPhoto); err != nil {
		t.Fatalf("expected %s to exist after clean: %v", movedPhoto, err)
	}

	// Simulate partial restore: move photo.png back manually before running undo
	if err := os.Rename(movedPhoto, f1); err != nil {
		t.Fatal(err)
	}

	// Undo should skip already-restored photo.png, restore notes.txt, and remove undo file
	if _, err := runCommand(t, "undo", tmpDir); err != nil {
		t.Fatalf("undo failed: %v", err)
	}
	if _, err := os.Stat(f1); err != nil {
		t.Errorf("expected %s to exist: %v", f1, err)
	}
	if _, err := os.Stat(f2); err != nil {
		t.Errorf("expected %s to exist: %v", f2, err)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, ".devtool-undo.json")); !os.IsNotExist(err) {
		t.Errorf("expected .devtool-undo.json to be removed after complete undo")
	}
}

func TestGetCmd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			w.Header().Set("X-Test-Header", r.Header.Get("X-Custom"))
			_, _ = fmt.Fprintf(w, "POST:%s:%s", r.Header.Get("X-Custom"), string(body))
			return
		}
		_, _ = w.Write([]byte("0123456789ABCDEF"))
	}))
	defer srv.Close()

	// POST with custom header and body
	out, err := runCommand(t, "get", srv.URL, "-X", "POST", "-H", "X-Custom: abc", "-d", "payload")
	if err != nil {
		t.Fatalf("get POST failed: %v", err)
	}
	if !strings.Contains(out, "POST:abc:payload") {
		t.Errorf("unexpected POST output: %q", out)
	}

	// --max-body truncation
	out, err = runCommand(t, "get", srv.URL, "--max-body", "5")
	if err != nil {
		t.Fatalf("get --max-body failed: %v", err)
	}
	if !strings.Contains(out, "01234") || strings.Contains(out, "56789") {
		t.Errorf("expected truncated output at 5 bytes, got %q", out)
	}

	// --save
	savePath := filepath.Join(t.TempDir(), "out.txt")
	if _, err := runCommand(t, "get", srv.URL, "--save", savePath); err != nil {
		t.Fatalf("get --save failed: %v", err)
	}
	saved, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(saved) != "0123456789ABCDEF" {
		t.Errorf("saved content = %q, want %q", string(saved), "0123456789ABCDEF")
	}
}

func TestCompletionCmd(t *testing.T) {
	if _, err := runCommand(t, "completion", "bash"); err != nil {
		t.Fatalf("completion bash failed: %v", err)
	}
	var buf bytes.Buffer
	if err := rootCmd.GenBashCompletionV2(&buf, true); err != nil {
		t.Fatalf("GenBashCompletionV2 failed: %v", err)
	}
	if !strings.Contains(buf.String(), "__start_devtool") {
		t.Errorf("unexpected completion output: %q", buf.String()[:min(len(buf.String()), 200)])
	}
}
