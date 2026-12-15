package config

import "testing"

// The README says these can be set in the environment, which works only for keys that are declared here.
func TestSettingsCanComeFromTheEnvironment(t *testing.T) {
	t.Setenv("SNI_FXPAKLINK_VERIFY_FILES", "false")
	Config.SetEnvPrefix("SNI")
	setConfigDefaults()
	bindConfigEnv()
	if !Config.IsSet("fxpaklink_verify_files") || Config.GetBool("fxpaklink_verify_files") {
		t.Fatal("SNI_FXPAKLINK_VERIFY_FILES=false is ignored")
	}
}
