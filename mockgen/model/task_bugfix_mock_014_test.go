package model

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMock014SourceContract(t *testing.T) {
    source, err := os.ReadFile("model.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if i := strings.LastIndex(imp, \"/vendor/\"); i != -1 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if i := strings.LastIndex(imp, \"/vendor/\"); i != + 1 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
