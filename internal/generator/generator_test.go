package generator

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akeyless-community/akeyless-ui-webhook-builder/internal/constants"
	"github.com/akeyless-community/akeyless-ui-webhook-builder/internal/types"
)

func TestGenerateBashScriptHandlesQuotesAndMetacharacters(t *testing.T) {
	tmp := t.TempDir()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origDir) }()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}

	mappings := map[string][]types.Step{
		constants.FieldNewPassword: {
			{
				Type:      "change",
				Selectors: [][]string{{`input[name='pwd']`, `aria/New' $(id) ` + "`uname`"}},
			},
		},
	}

	if err := GenerateBashScript(mappings); err != nil {
		t.Fatalf("GenerateBashScript returned error: %v", err)
	}

	scriptPath := filepath.Join(tmp, "custom_logic.sh")
	data, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("failed to read generated script: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "AKEYLESS_JQ_FILTER") {
		t.Fatalf("expected single-quoted heredoc jq filter in generated script")
	}
	if strings.Contains(content, "updated_recording.json") {
		t.Fatalf("generated script should use a temporary file instead of static updated_recording.json")
	}

	cmd := exec.Command("bash", "-n", scriptPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated script failed bash syntax check: %v\n%s", err, string(out))
	}
}
