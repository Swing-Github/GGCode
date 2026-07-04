package skills

// LoadBuiltins returns embedded skills compiled into the binary.
// Currently empty — all skills are loaded from disk at runtime
// (user-level ~/.GGCode/skills/ or project-level .GGCode/skills/).
func LoadBuiltins() []*Skill {
	return nil
}
