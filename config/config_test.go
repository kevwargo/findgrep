package config_test

import (
	"embed"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/kevwargo/findgrep/config"
)

const datadir = "testdata"

//go:embed all:testdata
var fixtures embed.FS

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		dir      string
		expected string
	}{
		{
			dir:      "1/2/3",
			expected: "expected-3.yml",
		},
		{
			dir:      "1/2",
			expected: "expected-2.yml",
		},
		{
			dir:      "1",
			expected: "expected-1.yml",
		},
	} {
		t.Run(tc.expected, func(tt *testing.T) {
			expectedBody, err := fixtures.ReadFile(filepath.Join(datadir, tc.expected))
			require.NoError(tt, err)

			var expected config.Config
			require.NoError(tt, yaml.Unmarshal(expectedBody, &expected))

			actual, err := config.LoadFS(filepath.Join(datadir, tc.dir), fixtures)
			require.NoError(tt, err)

			require.Equal(tt, &expected, actual, "%s %s", tc.dir, tc.expected)
		})
	}
}
