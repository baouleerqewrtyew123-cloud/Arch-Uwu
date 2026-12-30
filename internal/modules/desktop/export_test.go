package desktop

// SetSystemPaths redirects the system-wide locations the modules read, so
// tests never depend on the machine they run on. The returned func restores them.
func SetSystemPaths(etcEnv, kvantum string, unitDirs []string) func() {
	oe, ok, ou := etcEnvironment, kvantumSystemDir, systemdUserDirs
	etcEnvironment, kvantumSystemDir = etcEnv, kvantum
	systemdUserDirs = func() []string { return unitDirs }
	return func() { etcEnvironment, kvantumSystemDir, systemdUserDirs = oe, ok, ou }
}

// SetSDDMPaths redirects the SDDM locations to a sandbox.
func SetSDDMPaths(confDir, mainConf string, themeDirs []string) func() {
	oc, om, ot := sddmConfDir, sddmMainConf, sddmThemesDirs
	sddmConfDir, sddmMainConf, sddmThemesDirs = confDir, mainConf, themeDirs
	return func() { sddmConfDir, sddmMainConf, sddmThemesDirs = oc, om, ot }
}
