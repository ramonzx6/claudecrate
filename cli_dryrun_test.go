package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var binaryPath string

func buildBinary(t *testing.T) string {
	if binaryPath == "" {
		t.Fatal("binaryPath unset: TestMain must compile the binary")
	}
	return binaryPath
}

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "claudecrate-cli-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "claudecrate-test")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Env = os.Environ()
	if b, err := build.CombinedOutput(); err != nil {
		_, _ = os.Stderr.Write(b)
		panic(err)
	}
	binaryPath = bin
	code := m.Run()
	os.Exit(code)
}

func runCLI(t *testing.T, args []string, workdir, homedir string) (string, string, int) {
	t.Helper()
	bin := buildBinary(t)
	cmd := exec.Command(bin, args...)
	cmd.Dir = workdir
	env := []string{
		"HOME=" + homedir,
		"PATH=" + os.Getenv("PATH"),
		"XDG_CONFIG_HOME=" + filepath.Join(homedir, ".config"),
	}
	cmd.Env = env
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	code := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("unexpected error: %v\nstderr: %s", err, errBuf.String())
		}
	}
	return outBuf.String(), errBuf.String(), code
}

func newIsolatedEnv(t *testing.T) (workdir, home string) {
	t.Helper()
	home = t.TempDir()
	workdir = t.TempDir()
	return workdir, home
}

func TestCLI_Help(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	out, _, code := runCLI(t, []string{"--help"}, workdir, home)
	if code != 0 {
		t.Fatalf("exit %d, out: %s", code, out)
	}
	for _, want := range []string{"run", "build", "rebuild", "list", "init", "edit", "doctor", "prune"} {
		if !strings.Contains(out, want) {
			t.Errorf("help missing subcommand %q", want)
		}
	}
}

func TestCLI_NoArgsExits1(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	_, _, code := runCLI(t, nil, workdir, home)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
}

func TestCLI_MissingPositional_NamesTheArgument(t *testing.T) {
	cases := []struct {
		argv []string
		want string
	}{
		{[]string{"edit"}, "missing NAME argument"},
		{[]string{"init"}, "missing NAME argument"},
		{[]string{"edit", "a", "b"}, "unexpected extra argument"},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.argv, " "), func(t *testing.T) {
			workdir, home := newIsolatedEnv(t)
			_, stderr, code := runCLI(t, tc.argv, workdir, home)
			if code != 1 {
				t.Fatalf("expected exit 1, got %d", code)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Errorf("stderr %q should contain %q", stderr, tc.want)
			}
			if !strings.Contains(stderr, "usage:") {
				t.Errorf("stderr should include usage line, got: %s", stderr)
			}
		})
	}
}

func TestCLI_UnknownCommandExits1(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	_, stderr, code := runCLI(t, []string{"nonesuch"}, workdir, home)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d. stderr: %s", code, stderr)
	}
}

func TestCLI_List(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	out, _, code := runCLI(t, []string{"list"}, workdir, home)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{"base", "nodejs", "golang"} {
		if !strings.Contains(out, want) {
			t.Errorf("list missing bundled profile %q. out:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "user profiles dir:") {
		t.Errorf("list should print user profiles dir, out:\n%s", out)
	}
}

func TestCLI_RunDryRun_ExplicitProfile(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	out, stderr, code := runCLI(t, []string{"run", "--dry-run", "--profile", "base"}, workdir, home)
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stderr, "profile base [bundled] (explicit --profile flag)") {
		t.Errorf("expected resolution line on stderr, got: %s", stderr)
	}
	if !strings.Contains(out, "docker run --rm -it") {
		t.Errorf("expected docker run command on stdout, got: %s", out)
	}
	if !strings.Contains(out, "--dangerously-skip-permissions") {
		t.Errorf("expected default claude arg, got: %s", out)
	}
	if !strings.Contains(out, "/workspace/"+filepath.Base(workdir)+"-") {
		t.Errorf("workdir should be mounted at /workspace/<basename>-<hash>, got: %s", out)
	}
}

func TestCLI_RunDryRun_AutoDetectGolang(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	if err := os.WriteFile(filepath.Join(workdir, "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, stderr, code := runCLI(t, []string{"run", "--dry-run"}, workdir, home)
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stderr, "profile golang") {
		t.Errorf("expected golang auto-detect, stderr: %s", stderr)
	}
	if !strings.Contains(stderr, "auto-detected") {
		t.Errorf("expected auto-detected reason, stderr: %s", stderr)
	}
}

func TestCLI_RunDryRun_AutoDetectNodejs(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	if err := os.WriteFile(filepath.Join(workdir, "package.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, stderr, code := runCLI(t, []string{"run", "--dry-run"}, workdir, home)
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stderr, "profile nodejs") {
		t.Errorf("expected nodejs auto-detect, stderr: %s", stderr)
	}
}

func TestCLI_RunDryRun_ProjectConfig(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	if err := os.WriteFile(filepath.Join(workdir, ".claudecrate"), []byte("profile: nodejs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, stderr, _ := runCLI(t, []string{"run", "--dry-run"}, workdir, home)
	if !strings.Contains(stderr, "per-project .claudecrate") {
		t.Errorf("expected project-config reason, stderr: %s", stderr)
	}
	if !strings.Contains(stderr, "profile nodejs") {
		t.Errorf("expected nodejs from project config, stderr: %s", stderr)
	}
}

func TestCLI_RunDryRun_GlobalDefault(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	cfgDir := filepath.Join(home, ".config", "claudecrate")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "config.yaml"), []byte("default_profile: nodejs\nauto_detect: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, stderr, _ := runCLI(t, []string{"run", "--dry-run"}, workdir, home)
	if !strings.Contains(stderr, "global config default_profile") {
		t.Errorf("expected global-default reason, stderr: %s", stderr)
	}
}

func TestCLI_RunDryRun_BuiltinFallback(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	_, stderr, _ := runCLI(t, []string{"run", "--dry-run"}, workdir, home)
	if !strings.Contains(stderr, "built-in default (base)") {
		t.Errorf("expected builtin reason, stderr: %s", stderr)
	}
}

func TestCLI_RunDryRun_DashDashArgsPropagated(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	out, _, _ := runCLI(t, []string{"run", "--dry-run", "--profile", "base", "--", "--print", "hello"}, workdir, home)
	if !strings.HasSuffix(strings.TrimSpace(out), "--print hello") {
		t.Errorf("expected trailing claude args, got: %s", out)
	}
}

func TestCLI_RunDryRun_ConfigEnvAndMounts(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	cfgDir := filepath.Join(home, ".config", "claudecrate")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "config.yaml"), []byte(`env:
  GLOBAL: g
mounts:
  - /a:/b:ro
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, ".claudecrate"), []byte(`profile: base
env:
  PROJ: p
mounts:
  - /c:/d
`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, _ := runCLI(t, []string{"run", "--dry-run"}, workdir, home)
	for _, needle := range []string{"-e GLOBAL=g", "-e PROJ=p", "-v /a:/b:ro", "-v /c:/d"} {
		if !strings.Contains(out, needle) {
			t.Errorf("expected %q in command, out: %s", needle, out)
		}
	}
}

func TestCLI_RunDryRun_AnthropicKeyForwarding(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	bin := buildBinary(t)
	cmd := exec.Command(bin, "run", "--dry-run", "--profile", "base")
	cmd.Dir = workdir
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"ANTHROPIC_API_KEY=sk-test",
	}
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "-e ANTHROPIC_API_KEY") {
		t.Errorf("expected -e ANTHROPIC_API_KEY when set, got: %s", out)
	}

	cmd = exec.Command(bin, "run", "--dry-run", "--profile", "base")
	cmd.Dir = workdir
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"ANTHROPIC_API_KEY=",
	}
	out, err = cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "-e ANTHROPIC_API_KEY") {
		t.Errorf("empty key should NOT be forwarded, got: %s", out)
	}
}

func TestCLI_Init_ScaffoldsUserProfile(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	out, stderr, code := runCLI(t, []string{"init", "myprof"}, workdir, home)
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	df := filepath.Join(home, ".config", "claudecrate", "profiles", "myprof", "Dockerfile")
	if _, err := os.Stat(df); err != nil {
		t.Fatalf("Dockerfile not created at %s: %v", df, err)
	}
	if !strings.Contains(out, df) {
		t.Errorf("init output should mention path, got: %s", out)
	}
}

func TestCLI_Init_FailsOnDuplicate(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	if _, _, code := runCLI(t, []string{"init", "dup"}, workdir, home); code != 0 {
		t.Fatal("first init failed")
	}
	_, _, code := runCLI(t, []string{"init", "dup"}, workdir, home)
	if code != 1 {
		t.Errorf("duplicate init should exit 1, got %d", code)
	}
}

func TestCLI_RunDryRun_UnknownProfile(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	_, stderr, code := runCLI(t, []string{"run", "--profile", "no-such-thing", "--dry-run"}, workdir, home)
	if code != 1 {
		t.Errorf("expected exit 1 for unknown profile, got %d", code)
	}
	if !strings.Contains(stderr, "no-such-thing") {
		t.Errorf("error should name the missing profile, got: %s", stderr)
	}
}

func TestCLI_RunDryRun_MultiContainer(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	profDir := filepath.Join(home, ".config", "claudecrate", "profiles", "withdb")
	if err := os.MkdirAll(profDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profDir, "Dockerfile"), []byte(`FROM alpine
ENTRYPOINT ["claude"]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profDir, "profile.yaml"), []byte(`services:
  - name: db
    image: postgres:16
`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := runCLI(t, []string{"run", "--dry-run", "--profile", "withdb"}, workdir, home)
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	for _, needle := range []string{"docker-compose.yaml", "claude:", "db:", "postgres:16", "docker compose -f", "run --rm claude"} {
		if !strings.Contains(out, needle) {
			t.Errorf("missing %q in dry-run output: %s", needle, out)
		}
	}
}

func TestCLI_RunDryRun_PublishedImage(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	profDir := filepath.Join(home, ".config", "claudecrate", "profiles", "pub")
	if err := os.MkdirAll(profDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profDir, "Dockerfile"), []byte("FROM alpine\nENTRYPOINT [\"claude\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profDir, "profile.yaml"), []byte("image: ghcr.io/example/x:latest\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, code := runCLI(t, []string{"run", "--dry-run", "--profile", "pub"}, workdir, home)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(out, "ghcr.io/example/x:latest") {
		t.Errorf("expected published image reference, got: %s", out)
	}
	out2, _, _ := runCLI(t, []string{"run", "--dry-run", "--rebuild", "--profile", "pub"}, workdir, home)
	if !strings.Contains(out2, "claudecrate-pub:") {
		t.Errorf("expected local build tag with --rebuild, got: %s", out2)
	}
}

func TestCLI_PruneDryRun_NothingToDo(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker not available")
	}
	out, _, code := runCLI(t, []string{"prune", "--dry-run"}, workdir, home)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(out, "no claudecrate-managed images") {
		t.Errorf("expected nothing-to-do message, got: %s", out)
	}
}

func TestCLI_DoctorReports(t *testing.T) {
	workdir, home := newIsolatedEnv(t)
	out, _, _ := runCLI(t, []string{"doctor"}, workdir, home)
	if !strings.Contains(out, "config directory") || !strings.Contains(out, "writable") {
		t.Errorf("doctor missing filesystem check: %s", out)
	}
}
