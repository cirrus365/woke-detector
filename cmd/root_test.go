package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/get-woke/woke/pkg/output"
	"github.com/get-woke/woke/pkg/parser"

	"github.com/mitchellh/go-homedir"
	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

// run profiling with
// go test -v -cpuprofile cpu.prof -memprofile mem.prof -bench=. ./cmd
// memory:
//
//	go tool pprof mem.prof
//
// cpu:
//
//	go tool pprof cpu.prof
func BenchmarkRootRunE(b *testing.B) {
	zerolog.SetGlobalLevel(zerolog.NoLevel)
	output.Stdout = io.Discard
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		assert.NoError(b, rootRunE(new(cobra.Command), []string{".."}))
	}
}

func TestInitConfig(t *testing.T) {
	tests := []struct {
		desc    string
		cfgFile string
	}{
		{
			desc:    "good config",
			cfgFile: "../testdata/good.yml",
		},
		{
			desc:    "no config",
			cfgFile: "",
		},
		{
			desc:    "invalid config",
			cfgFile: "../testdata/invalid.yml",
		},
	}

	overrideHomeDir(t)

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			t.Cleanup(func() {
				cfgFile = ""
				initConfig()
			})
			cfgFile = tt.cfgFile
			initConfig()
			assert.Equal(t, tt.cfgFile, viper.ConfigFileUsed())
		})
	}
}

func TestFindDefaultConfig(t *testing.T) {
	local, home := t.TempDir(), t.TempDir()
	write := func(dir, name string) string {
		path := filepath.Join(dir, name)
		assert.NoError(t, os.WriteFile(path, []byte("rules: []\n"), 0600))
		return path
	}
	dirs := []string{local, home}
	assert.Empty(t, findDefaultConfig(dirs))
	homeNew := write(home, ".woke-detector.yaml")
	assert.Equal(t, homeNew, findDefaultConfig(dirs))
	localLegacy := write(local, ".woke.yml")
	assert.Equal(t, localLegacy, findDefaultConfig(dirs))
	localNew := write(local, ".woke-detector.yml")
	assert.Equal(t, localNew, findDefaultConfig(dirs))
}

func TestInitConfigDefaultNames(t *testing.T) {
	originalDir, err := os.Getwd()
	assert.NoError(t, err)
	dir := t.TempDir()
	overrideHomeDir(t)
	assert.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		assert.NoError(t, os.Chdir(originalDir))
		homedir.Reset()
		cfgFile = ""
		initConfig()
	})

	assert.NoError(t, os.WriteFile(".woke.yaml", []byte("rules: []\n"), 0600))
	cfgFile = ""
	initConfig()
	assert.Equal(t, ".woke.yaml", viper.ConfigFileUsed())

	assert.NoError(t, os.WriteFile(".woke-detector.yaml", []byte("rules: []\n"), 0600))
	initConfig()
	assert.Equal(t, ".woke-detector.yaml", viper.ConfigFileUsed())
}

func TestParseArgs(t *testing.T) {
	t.Cleanup(func() {
		stdin = false
	})
	assert.Equal(t, parser.DefaultPath, parseArgs([]string{}))
	assert.Equal(t, []string{"../.."}, parseArgs([]string{"../.."}))

	stdin = true
	assert.Equal(t, []string{os.Stdin.Name()}, parseArgs([]string{}))
	assert.Equal(t, []string{os.Stdin.Name()}, parseArgs([]string{"../.."}))
}

func TestRunE(t *testing.T) {
	origStdout := output.Stdout
	t.Cleanup(func() {
		// Reset back to original
		output.Stdout = origStdout
	})

	t.Run("no findings found", func(t *testing.T) {
		buf := new(bytes.Buffer)
		output.Stdout = buf

		err := rootRunE(new(cobra.Command), []string{"../testdata/good.yml"})
		assert.NoError(t, err)

		got := buf.String()
		expected := "No findings found.\n"
		assert.Equal(t, expected, got)
	})

	t.Run("no findings found with custom message", func(t *testing.T) {
		buf := new(bytes.Buffer)
		output.Stdout = buf
		setTestConfigFile(t, "../testdata/.woke-custom-exit-success.yaml")
		err := rootRunE(new(cobra.Command), []string{"../testdata/good.yml"})
		assert.NoError(t, err)

		got := buf.String()
		expected := "this is a test\n"
		assert.Equal(t, expected, got)
	})

	t.Run("findings w error", func(t *testing.T) {
		exitOneOnFailure = true
		// don't ignore testdata folder
		noIgnore = true

		t.Cleanup(func() {
			exitOneOnFailure = false
		})
		err := rootRunE(new(cobra.Command), []string{"../testdata"})
		assert.Error(t, err)
		assert.Regexp(t, regexp.MustCompile(`^files with findings: \d`), err.Error())
	})

	t.Run("no rules enabled", func(t *testing.T) {
		disableDefaultRules = true
		t.Cleanup(func() {
			disableDefaultRules = false
		})

		err := rootRunE(new(cobra.Command), []string{"../testdata"})
		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrNoRulesEnabled)
	})

	t.Run("invalid printer", func(t *testing.T) {
		outputName = "foo"
		t.Cleanup(func() {
			outputName = "text"
		})
		err := rootRunE(new(cobra.Command), []string{"../testdata"})
		assert.Error(t, err)
		assert.Equal(t, "foo is not a valid printer type", err.Error())
	})

	t.Run("invalid config", func(t *testing.T) {
		setTestConfigFile(t, "../testdata/invalid.yaml")
		err := rootRunE(new(cobra.Command), []string{"../testdata"})
		assert.Error(t, err)
	})
}

func TestRunEDefaultWokeRules(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "source.go")
	err := os.WriteFile(filename, []byte("enableDiversityEquityInclusion\nwhitelist and blacklist\nallowlist // woke-detectorignore:rule=allowlist\n"), 0600)
	assert.NoError(t, err)

	originalOutput, originalOutputName, originalNoIgnore := output.Stdout, outputName, noIgnore
	t.Cleanup(func() {
		output.Stdout, outputName, noIgnore = originalOutput, originalOutputName, originalNoIgnore
	})
	buf := new(bytes.Buffer)
	output.Stdout, outputName, noIgnore = buf, "simple", false

	assert.NoError(t, rootRunE(new(cobra.Command), []string{filename}))
	assert.Contains(t, buf.String(), "`DiversityEquityInclusion` matches a configured term, review its use")
	assert.NotContains(t, buf.String(), "whitelist")
	assert.NotContains(t, buf.String(), "allowlist")
}

// helper functions

func setTestConfigFile(t *testing.T, filename string) {
	origConfigFile := viper.ConfigFileUsed()
	t.Cleanup(func() {
		viper.SetConfigFile(origConfigFile)
	})
	viper.SetConfigFile(filename)
}

// overrideHomeDir to avoid pulling in a config file in the home directory
// while running tests
func overrideHomeDir(t *testing.T) {
	origHome := os.Getenv("HOME")
	t.Cleanup(func() {
		os.Setenv("HOME", origHome)
		homedir.Reset()
	})
	os.Setenv("HOME", "foo")
	homedir.Reset()
}
