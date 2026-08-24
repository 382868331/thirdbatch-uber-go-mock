package gomock

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisMock016SourceContract(t *testing.T) {
    source, err := os.ReadFile("call.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if c == preReq {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if c != preReq {") {
        t.Fatalf("mutated source contract is still present")
    }
}
