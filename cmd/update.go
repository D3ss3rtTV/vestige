package cmd

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/D3ss3rtTV/vestige/internal/report"
	"github.com/spf13/cobra"
)

const brokersArchiveURL = "https://github.com/D3ss3rtTV/vestige-brokers/archive/refs/heads/main.tar.gz"

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Pull latest broker definitions from upstream",
	Long:  `Download the latest broker YAML definitions from github.com/D3ss3rtTV/vestige-brokers.`,
	RunE:  runUpdate,
}

func runUpdate(cmd *cobra.Command, args []string) error {
	report.Info("Fetching latest broker definitions...")

	resp, err := http.Get(brokersArchiveURL) //nolint:noctx
	if err != nil {
		return fmt.Errorf("fetch brokers archive: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d fetching broker archive", resp.StatusCode)
	}

	brokersDir, err := brokerDir()
	if err != nil {
		return err
	}

	count, err := extractBrokers(resp.Body, brokersDir)
	if err != nil {
		return fmt.Errorf("extract brokers: %w", err)
	}

	report.Successf("Updated %d broker definitions.", count)
	return nil
}

func brokerDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate executable: %w", err)
	}
	return filepath.Join(filepath.Dir(exe), "brokers"), nil
}

func extractBrokers(r io.Reader, destDir string) (int, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return 0, err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	count := 0

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return count, err
		}

		// Only extract top-level YAML files from the archive root
		parts := strings.SplitN(hdr.Name, "/", 3)
		if len(parts) != 2 || !strings.HasSuffix(hdr.Name, ".yaml") {
			continue
		}

		dest := filepath.Join(destDir, parts[1])
		// Prevent path traversal
		if !strings.HasPrefix(filepath.Clean(dest), filepath.Clean(destDir)) {
			continue
		}

		if err := os.MkdirAll(destDir, 0o700); err != nil {
			return count, err
		}

		f, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return count, err
		}

		if _, err := io.Copy(f, tr); err != nil { //nolint:gosec
			f.Close()
			return count, err
		}
		f.Close()
		count++
	}

	return count, nil
}
