package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/accountprovision"
	"github.com/google/uuid"
)

func TestOfflineAccountCommandsRequirePlanAndSeparateCredential(t *testing.T) {
	root := t.TempDir()
	t.Setenv("STARTER_DATABASE_DSN", filepath.Join(root, "account.sqlite"))
	t.Setenv("STARTER_ACCOUNT_TEST_PASSWORD", "cli-test-only-first-password")
	oldArgs, oldOut := os.Args, os.Stdout
	t.Cleanup(func() { os.Args = oldArgs; os.Stdout = oldOut })
	output, err := os.CreateTemp(root, "reports-")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	os.Stdout = output
	invoke := func(command string, args ...string) error {
		os.Args = append([]string{"starterctl", command, "-driver", "sqlite"}, args...)
		return run()
	}
	if err = invoke("legacy-schema-apply"); err != nil {
		t.Fatal(err)
	}
	if err = invoke("migrate"); err != nil {
		t.Fatal(err)
	}
	p := accountprovision.Plan{Format: accountprovision.Format, UUID: uuid.NewString(), Username: "firstuser", Nickname: "First user", Mode: accountprovision.LocalPassword}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "plan.json")
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err = invoke("account-check", "-plan", path, "-password-env", "NOT_SET_ACCOUNT_PASSWORD"); err != nil {
		t.Fatal("check read password env", err)
	}
	if err = invoke("account-apply", "-plan", path); err == nil {
		t.Fatal("missing reviewed hash accepted")
	}
	// Read the real check report, avoiding a duplicate hashing implementation in CLI tests.
	if err = output.Sync(); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(encoded)), "\n")
	var checked accountprovision.Report
	if err = json.Unmarshal([]byte(lines[len(lines)-1]), &checked); err != nil {
		t.Fatal(err)
	}
	args := []string{"-plan", path, "-plan-sha256", checked.PlanSHA256}
	if err = invoke("account-apply", args...); err == nil {
		t.Fatal("new local credential not required")
	}
	if err = invoke("account-apply", append(args, "-password-env", "NOT_SET_ACCOUNT_PASSWORD")...); err == nil {
		t.Fatal("unset env accepted")
	}
	if err = invoke("account-apply", append(args, "-password-env", "invalid-name")...); err == nil {
		t.Fatal("invalid env name accepted")
	}
	if err = invoke("account-apply", append(args, "-password-env", "STARTER_ACCOUNT_TEST_PASSWORD")...); err != nil {
		t.Fatal(err)
	}
	if err = invoke("account-apply", args...); err != nil {
		t.Fatal("idempotent replay required a new password", err)
	}
	if err = output.Sync(); err != nil {
		t.Fatal(err)
	}
	encoded, err = os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "cli-test-only-first-password") || strings.Contains(string(encoded), "$2a$") {
		t.Fatal("credential in command output")
	}
}
