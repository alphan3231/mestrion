package agent

// Copilot runs the GitHub Copilot CLI in ACP mode.
func Copilot() Profile {
	return Profile{
		ID:                    "copilot",
		Name:                  "Copilot",
		Bin:                   "copilot",
		Args:                  []string{"--acp"},
		LoginHint:             "copilot login",
		WorkspaceSkillDirs:    []string{".github", ".agents", ".claude"},
		GlobalSkillDirs:       []string{".copilot/skills", ".agents/skills"},
		SkipPermissionsConfig: map[string]string{"allow_all": "on"},
		BackupEntries: []BackupEntry{
			{Path: ".copilot", Skip: []string{"logs", "session-state/.session-operation-locks"}},
		},
	}
}
