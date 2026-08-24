package user

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMock009SourceContract(t *testing.T) {
    source, err := os.ReadFile("user.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(keys) > 0 && keys[0] == \"a\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(keys) > 0 || keys[0] == \"a\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
