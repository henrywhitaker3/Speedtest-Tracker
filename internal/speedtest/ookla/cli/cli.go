// Package cli
package cli

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/httpclient"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/speedtest"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"go.opentelemetry.io/otel/attribute"
)

func NewProvider(ctx context.Context, ooklaVersion string) (*ooklaCaller, error) {
	if err := ensureBinary(ctx, ooklaVersion); err != nil {
		return nil, fmt.Errorf("ensure ookla binary: %w", err)
	}
	return &ooklaCaller{}, nil
}

type ooklaCaller struct{}

func (o *ooklaCaller) ListServers(ctx context.Context) (speedtest.ServerEnvelope, error) {
	execArgs := []string{"--servers", "--format=json"}
	execCtx, span := tracing.NewSpan(ctx, "exec")
	span.SetAttributes(
		attribute.String("exec.binary", binaryFile),
		attribute.StringSlice("exec.args", execArgs),
	)

	cmd := exec.CommandContext(execCtx, binaryFile, execArgs...)
	raw, err := cmd.Output()
	span.End()
	if err != nil {
		err := fmt.Errorf("list nearest servers: %w", err)
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			err = fmt.Errorf("%w: %s", err, string(exitErr.Stderr))
		}
		return speedtest.ServerEnvelope{}, err
	}

	var servers speedtest.ServerEnvelope
	if err := json.Unmarshal(raw, &servers); err != nil {
		return speedtest.ServerEnvelope{}, fmt.Errorf("unmarshal server data: %w", err)
	}

	return servers, nil
}

func (o *ooklaCaller) RunTest(ctx context.Context, server int) (results.SpeedtestOutput, error) {
	execArgs := append([]string{}, agrs...)
	if server != 0 {
		execArgs = append(execArgs, fmt.Sprintf("--server-id=%d", server))
	}

	execCtx, execSpan := tracing.NewSpan(ctx, "exec")
	execSpan.SetAttributes(
		attribute.String("exec.binary", binaryFile),
		attribute.StringSlice("exec.args", execArgs),
	)

	cmd := exec.CommandContext(execCtx, binaryFile, execArgs...)
	raw, err := cmd.Output()
	execSpan.End()
	if err != nil {
		err := fmt.Errorf("run speedtest: %w", err)
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			err = fmt.Errorf("%w: %s", err, string(exitErr.Stderr))
		}
		return results.SpeedtestOutput{}, err
	}

	slog.DebugContext(ctx, "got raw speedtest output", "output", string(raw))
	var output results.SpeedtestOutput
	if err := json.Unmarshal(raw, &output); err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("unmarshal output: %w", err)
	}
	slog.DebugContext(ctx, "got parsed speedtest output", "output", output)

	output.Provider = new("ookla-cli")

	return output, nil
}

const (
	binaryFile          = "/tmp/speedtest-cli"
	downloadURLTemplate = "https://install.speedtest.net/app/cli/ookla-speedtest-%s-%s.tgz"
)

var (
	agrs = []string{
		"--format=json",
		"--accept-license",
		"--accept-gdpr",
	}
	linuxArchitectures = map[string]string{
		"386":   "i386",
		"amd64": "x86_64",
		"arm":   "armhf",
		"arm64": "aarch64",
	}
)

func downloadURL(version string) (string, error) {
	return downloadURLForPlatform(version, runtime.GOOS, runtime.GOARCH)
}

func downloadURLForPlatform(version, goos, goarch string) (string, error) {
	switch goos {
	case "darwin":
		return fmt.Sprintf(downloadURLTemplate, version, "macosx-universal"), nil
	case "linux":
		architecture, ok := linuxArchitectures[goarch]
		if !ok {
			return "", fmt.Errorf("unsupported Linux architecture %q", goarch)
		}
		return fmt.Sprintf(downloadURLTemplate, version, "linux-"+architecture), nil
	default:
		return "", fmt.Errorf("unsupported operating system %q", goos)
	}
}

// EnsureBinary downloads the ookla speedtest cli
func ensureBinary(ctx context.Context, version string) error {
	url, err := downloadURL(version)
	if err != nil {
		return err
	}

	slog.InfoContext(ctx, "downloading ookla binary", "url", url)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	req = req.WithContext(ctx)

	resp, err := httpclient.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("download binary: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("got status code %d", resp.StatusCode)
	}

	if err := extractBinary(resp.Body, binaryFile); err != nil {
		return fmt.Errorf("extract binary: %w", err)
	}

	return nil
}

func extractBinary(archive io.Reader, destination string) error {
	gzipReader, err := gzip.NewReader(archive)
	if err != nil {
		return fmt.Errorf("open gzip stream: %w", err)
	}
	defer func() {
		_ = gzipReader.Close()
	}()

	tarReader := tar.NewReader(gzipReader)
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			return fmt.Errorf("speedtest executable not found")
		}
		if err != nil {
			return fmt.Errorf("read archive: %w", err)
		}
		if !header.FileInfo().Mode().IsRegular() || path.Base(header.Name) != "speedtest" {
			continue
		}

		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return fmt.Errorf("create binary directory: %w", err)
		}
		binary, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
		if err != nil {
			return fmt.Errorf("open binary file: %w", err)
		}
		defer func() {
			_ = binary.Close()
		}()
		if _, err := io.Copy(binary, tarReader); err != nil {
			return fmt.Errorf("write binary: %w", err)
		}
		if err := binary.Chmod(0o755); err != nil {
			return fmt.Errorf("set binary permissions: %w", err)
		}
		if err := binary.Close(); err != nil {
			return fmt.Errorf("close binary file: %w", err)
		}

		return nil
	}
}
