package gomock

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisMock020SourceContract(t *testing.T) {
    source, err := os.ReadFile("controller.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := 0; i < recv.Type().NumMethod(); i++ {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := 0; i < recv.Type().NumMethod(); i-- {") {
        t.Fatalf("mutated source contract is still present")
    }
}
