package v1

import (
	"time"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

// DockerOCIImage is a ocispec.Image extended with Docker specific Config.
type DockerOCIImage struct {
	ocispec.Image

	// Shadow ocispec.Image.Config
	Config DockerOCIImageConfig `json:"config,omitempty"`
}

// DockerOCIImageConfig is a ocispec.ImageConfig extended with Docker specific fields.
type DockerOCIImageConfig struct {
	ocispec.ImageConfig

	DockerOCIImageConfigExt
}

// DockerOCIImageConfigExt contains Docker-specific fields in DockerImageConfig.
type DockerOCIImageConfigExt struct {
	Healthcheck *HealthcheckConfig `json:",omitempty"` // Healthcheck describes how to check the container is healthy

	OnBuild []string `json:",omitempty"` // ONBUILD metadata that were defined on the image Dockerfile
	Shell   []string `json:",omitempty"` // Shell for shell-form of RUN, CMD, ENTRYPOINT
}

// HealthcheckTestType identifies the operation specified by the first
// element of [HealthcheckConfig.Test].
//
// The supported types are [HealthcheckTestNone], [HealthcheckTestCmd],
// and [HealthcheckTestCmdShell].
type HealthcheckTestType = string

const (
	HealthcheckTestNone     HealthcheckTestType = "NONE"      // HealthcheckTestNone disables the health check.
	HealthcheckTestCmd      HealthcheckTestType = "CMD"       // HealthcheckTestCmd executes the command directly.
	HealthcheckTestCmdShell HealthcheckTestType = "CMD-SHELL" // HealthcheckTestCmdShell executes the command using the container's configured shell.
)

// HealthcheckConfig defines the health check for a container.
type HealthcheckConfig struct {
	// Test specifies the test to perform to determine whether the container
	// is healthy. The first element specifies the test type, and subsequent
	// elements specify the command and its arguments, if applicable.
	//
	// The supported forms are:
	//
	//   - []: inherit the health check from the base image.
	//   - ["NONE"]: disable the health check.
	//   - ["CMD", arg1, arg2, ...]: execute the arguments directly.
	//   - ["CMD-SHELL", command]: execute the command using the configured
	//     shell, or the platform's default shell if none is configured.
	//
	// See HealthcheckTestType for the corresponding constants.
	Test []string `json:",omitempty"`

	// Zero means to inherit. Durations are expressed as integer nanoseconds.
	Interval      time.Duration `json:",omitempty"` // Interval is the time to wait between checks.
	Timeout       time.Duration `json:",omitempty"` // Timeout is the time to wait before considering the check to have hung.
	StartPeriod   time.Duration `json:",omitempty"` // The start period for the container to initialize before the retries starts to count down.
	StartInterval time.Duration `json:",omitempty"` // The interval to attempt healthchecks at during the start period

	// Retries is the number of consecutive failures needed to consider a container as unhealthy.
	// Zero means inherit.
	Retries int `json:",omitempty"`
}
