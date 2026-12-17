package step

import (
	"testing"

	"github.com/bitrise-io/go-utils/v2/log"
	"github.com/bitrise-io/go-xcode/v2/xcodecommand"
	"github.com/stretchr/testify/require"
)

func Test_findIDEDistrubutionLogsPath(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		want    string
		wantErr bool
	}{
		{
			name:   "match double quotes",
			output: `IDEDistribution: -[IDEDistributionLogging _createLoggingBundleAtPath:]: Created bundle at path "sample.xcdistributionlogs".`,
			want:   "sample.xcdistributionlogs",
		},
		{
			name:   "match single quotes",
			output: `IDEDistribution: -[IDEDistributionLogging _createLoggingBundleAtPath:]: Created bundle at path 'sample.xcdistributionlogs'.`,
			want:   "sample.xcdistributionlogs",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := log.NewLogger()

			got, err := findIDEDistrubutionLogsPath(tt.output, logger)
			if (err != nil) != tt.wantErr {
				t.Errorf("findIDEDistrubutionLogsPath() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("findIDEDistrubutionLogsPath() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_filterSPMAdditionalOptions(t *testing.T) {
	tests := []struct {
		name              string
		xcodebuildOptions string
		want              []string
	}{
		{
			name:              "no SPM options",
			xcodebuildOptions: "-scheme MyScheme -configuration Release",
		},
		{
			name:              "with SPM flags",
			xcodebuildOptions: "-scheme MyScheme -skipPackagePluginValidation -skipMacroValidation -clonedSourcePackagesDirPath /path/to/packages",
			want:              []string{"-skipPackagePluginValidation", "-skipMacroValidation", "-clonedSourcePackagesDirPath", "/path/to/packages"},
		},
		{
			name:              "build settings and user defaults",
			xcodebuildOptions: "-scheme MyScheme CODE_SIGNING_ALLOWED=NO -IDEPackageSupportUseBuiltinSCM=YES -quiet",
			want:              []string{"CODE_SIGNING_ALLOWED=NO", "-IDEPackageSupportUseBuiltinSCM=YES"},
		},
		{
			name:              "package flag missing its value",
			xcodebuildOptions: "-skipMacroValidation -clonedSourcePackagesDirPath",
			want:              []string{"-skipMacroValidation"},
		},
		{
			name:              "with package registry options",
			xcodebuildOptions: "-scheme MyScheme -packageDependencySCMToRegistryTransformation useRegistryIdentityAndSources -packageAuthorizationProvider netrc -defaultPackageRegistryURL https://registry.example.com",
			want:              []string{"-packageDependencySCMToRegistryTransformation", "useRegistryIdentityAndSources", "-packageAuthorizationProvider", "netrc", "-defaultPackageRegistryURL", "https://registry.example.com"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := xcodecommand.ParseOptions(tt.xcodebuildOptions)
			require.NoError(t, err)
			require.Equal(t, tt.want, filterSPMAdditionalOptions(opts).Args())
		})
	}
}
