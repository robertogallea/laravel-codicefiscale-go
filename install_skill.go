package laravelcf

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/console"
)

// Skill is the usage skill for AI agents that codice-fiscale:install-skill
// writes: a SKILL.md in the agentskills.io format that describes the Go API of
// the core and the adapter, and nothing else.
//
//go:embed skills/using-laravel-codicefiscale/SKILL.md
var Skill string

// skillName is the skill's folder name, which is also its name.
const skillName = "using-laravel-codicefiscale"

// defaultSkillsPath is the folder Laravel for Go applications keep their
// agent skills in, relative to the application's base path.
const defaultSkillsPath = ".agents/skills"

// InstallSkill is the codice-fiscale:install-skill command: it writes [Skill]
// to <base>/.agents/skills/using-laravel-codicefiscale/SKILL.md, where Laravel
// for Go applications already keep their skills.
//
// It is opt-in: nothing runs it for you. It refuses to overwrite an existing
// file, so the application keeps its own edits, unless --force is given.
// --path names another skills folder, relative to the application's base path
// or absolute.
type InstallSkill struct {
	path  string
	force bool
}

// Name implements [laravel.Command].
func (*InstallSkill) Name() string { return "codice-fiscale:install-skill" }

// Description implements [laravel.Command].
func (*InstallSkill) Description() string {
	return "Install the codice fiscale usage skill for AI agents"
}

// Flags implements [laravel.Command].
func (c *InstallSkill) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.path, "path", defaultSkillsPath, "The skills `dir`ectory to write into, relative to the application's base path or absolute")
	flags.BoolVar(&c.force, "force", false, "Overwrite the skill if it is already installed")
}

// Run implements [laravel.Command].
func (c *InstallSkill) Run(ctx context.Context, con *console.Console) error {
	// An absolute path stays as it is: Join would nest it under the base.
	skills := c.path
	if !filepath.IsAbs(skills) {
		skills = filepath.Join(config.From(ctx).App.BasePath, skills)
	}
	target := filepath.Join(skills, skillName, "SKILL.md")

	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if !c.force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(target, flags, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists; pass --force to overwrite it", target)
	}
	if err != nil {
		return err
	}
	if _, err := file.WriteString(Skill); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	con.Linef("Installed the skill at %s.", target)
	return nil
}
