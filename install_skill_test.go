package laravelcf_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
)

// skillApp boots an application whose base path is a fresh temp directory.
func skillApp(t testing.TB) (*laraveltest.Client, string) {
	t.Helper()
	base := t.TempDir()
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{laravelcf.New()}},
		laraveltest.Env(map[string]string{
			"APP_BASE_PATH":              base,
			"CODICEFISCALE_DATASET_PATH": filepath.Join(base, "places.json"),
		}))
	return app, base
}

func TestInstallSkillWritesTheSkillUnderAgentsSkillsByDefault(t *testing.T) {
	app, base := skillApp(t)

	app.Command("codice-fiscale:install-skill").
		AssertSuccessful().
		AssertOutputContains("Installed the skill at")

	got, err := os.ReadFile(filepath.Join(base, ".agents", "skills", "using-laravel-codicefiscale", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != laravelcf.Skill {
		t.Errorf("the installed file is not the bundled skill")
	}
}

func TestInstallSkillRefusesASecondRunAndForceOverwrites(t *testing.T) {
	app, base := skillApp(t)
	target := filepath.Join(base, ".agents", "skills", "using-laravel-codicefiscale", "SKILL.md")
	app.Command("codice-fiscale:install-skill").AssertSuccessful()

	if err := os.WriteFile(target, []byte("my own edits"), 0o644); err != nil {
		t.Fatal(err)
	}
	app.Command("codice-fiscale:install-skill").
		AssertFailed().
		AssertErrorOutputContains("already exists").
		AssertErrorOutputContains("--force")
	if got, _ := os.ReadFile(target); string(got) != "my own edits" {
		t.Errorf("a refused run changed the file: %q", got)
	}

	app.Command("codice-fiscale:install-skill --force").AssertSuccessful()
	if got, _ := os.ReadFile(target); string(got) != laravelcf.Skill {
		t.Errorf("--force did not restore the bundled skill")
	}
}

func TestInstallSkillForceReplacesALongerFileEntirely(t *testing.T) {
	app, base := skillApp(t)
	target := filepath.Join(base, ".agents", "skills", "using-laravel-codicefiscale", "SKILL.md")
	app.Command("codice-fiscale:install-skill").AssertSuccessful()

	longer := laravelcf.Skill + "\nleftover edits that must not survive --force\n"
	if err := os.WriteFile(target, []byte(longer), 0o644); err != nil {
		t.Fatal(err)
	}
	app.Command("codice-fiscale:install-skill --force").AssertSuccessful()
	if got, _ := os.ReadFile(target); string(got) != laravelcf.Skill {
		t.Errorf("--force left the tail of the old file: %d bytes, want %d", len(got), len(laravelcf.Skill))
	}
}

func TestInstallSkillPathNamesAnotherSkillsFolder(t *testing.T) {
	app, base := skillApp(t)

	// Relative to the base path.
	app.Command("codice-fiscale:install-skill --path .claude/skills").AssertSuccessful()
	if _, err := os.Stat(filepath.Join(base, ".claude", "skills", "using-laravel-codicefiscale", "SKILL.md")); err != nil {
		t.Error(err)
	}
	// Absolute.
	elsewhere := t.TempDir()
	app.Command("codice-fiscale:install-skill --path " + elsewhere).AssertSuccessful()
	if _, err := os.Stat(filepath.Join(elsewhere, "using-laravel-codicefiscale", "SKILL.md")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(base, ".agents")); !os.IsNotExist(err) {
		t.Errorf("--path still wrote to the default folder: %v", err)
	}
}

func TestPackageNeverInstallsTheSkillOnItsOwn(t *testing.T) {
	_, base := skillApp(t)
	if _, err := os.Stat(filepath.Join(base, ".agents")); !os.IsNotExist(err) {
		t.Errorf("booting wrote into the app: %v", err)
	}
}

func TestTheSkillHasFrontMatterAndNoPHP(t *testing.T) {
	skill := laravelcf.Skill
	if !strings.HasPrefix(skill, "---\nname: using-laravel-codicefiscale\ndescription: ") {
		t.Errorf("the skill needs agentskills.io front matter naming it using-laravel-codicefiscale")
	}
	for _, php := range []string{"<?php", "->", "::class", "::"} {
		if strings.Contains(skill, php) {
			t.Errorf("the skill contains PHP syntax %q", php)
		}
	}
	if regexp.MustCompile(`\$[A-Za-z_]`).MatchString(skill) {
		t.Errorf("the skill contains a PHP $variable")
	}
	if !strings.Contains(skill, "```go") {
		t.Errorf("the skill has no Go example")
	}
}

func TestTheSkillUsesTheGlossarysTerms(t *testing.T) {
	for _, term := range []string{
		"BirthPlaceCode", "BirthPlace", "Domestic birthplace", "Foreign birthplace",
		"Retired birthplace code", "Omocodia", "Canonical form",
		"Reference-date resolution", "Plausible birth date",
		"Attributable birthplace code", "Attributable era",
	} {
		if !strings.Contains(laravelcf.Skill, term) {
			t.Errorf("the skill never uses the glossary term %q", term)
		}
	}
	// Terms the glossary tells writers to avoid.
	avoid := regexp.MustCompile(`(?i)\b(place code|city code|comune code|homograph|original code|base code|valid on the birth date)\b`)
	if m := avoid.FindString(laravelcf.Skill); m != "" {
		t.Errorf("the skill uses %q, which the glossary says to avoid", m)
	}
}
