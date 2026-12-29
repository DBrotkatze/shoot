package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/loopopen/shoot/internal/constructor"
)

func runGetSetJSONCase(t *testing.T, srcFile, src, typeName, genFile, runtimeTest string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example\n\ngo 1.24.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, srcFile), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	srcMap := generate(Golden{
		cmd:   "shoot new -getset -json -type=" + typeName,
		names: []string{genFile},
	}, constructor.New(), dir)
	generated, ok := srcMap[genFile]
	if !ok {
		t.Fatalf("generated files: %v", srcMap)
	}
	if err := os.WriteFile(filepath.Join(dir, genFile), generated, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gen_test.go"), []byte(runtimeTest), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated package failed to compile/test: %v\n%s\nGenerated:\n%s", err, string(out), generated)
	}
	return string(generated)
}

func TestConstructorGetSetGetterOnlyWithJSON(t *testing.T) {
	src := "package example\n\n// @getter\ntype ReadOnly struct {\n\tid   int\n\tname string\n}\n"
	testSrc := "package example\n\nimport (\n\t\"encoding/json\"\n\t\"testing\"\n)\n\nfunc TestReadOnlyJSON(t *testing.T) {\n\tv := NewReadOnly(42, \"alice\")\n\tb, err := json.Marshal(v)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(b) != \"{\\\"id\\\":42,\\\"name\\\":\\\"alice\\\"}\" {\n\t\tt.Fatalf(\"unexpected json: %s\", string(b))\n\t}\n}\n"
	generated := runGetSetJSONCase(t, "readonly.go", src, "ReadOnly", "readonly.shootnew.readonly.go", testSrc)
	if strings.Contains(generated, "SetId(") || strings.Contains(generated, "SetName(") {
		t.Fatalf("getter-only type must not reference nonexistent setters:\n%s", generated)
	}
	if !strings.Contains(generated, "MarshalJSON()") {
		t.Fatalf("expected MarshalJSON in generated code:\n%s", generated)
	}
	if strings.Contains(generated, "UnmarshalJSON(") {
		t.Fatalf("getter-only type without exported fields should not generate UnmarshalJSON:\n%s", generated)
	}
}

func TestConstructorGetSetSetterOnlyWithJSON(t *testing.T) {
	src := "package example\n\n// @setter\ntype WriteOnly struct {\n\tid   int\n\tname string\n}\n"
	testSrc := "package example\n\nimport (\n\t\"encoding/json\"\n\t\"testing\"\n)\n\nfunc TestWriteOnlyJSON(t *testing.T) {\n\tvar v WriteOnly\n\tif err := json.Unmarshal([]byte(\"{\\\"id\\\":7,\\\"name\\\":\\\"bob\\\"}\"), &v); err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif v.id != 7 || v.name != \"bob\" {\n\t\tt.Fatalf(\"unexpected unmarshaled struct: %+v\", v)\n\t}\n}\n"
	generated := runGetSetJSONCase(t, "writeonly.go", src, "WriteOnly", "writeonly.shootnew.writeonly.go", testSrc)
	if strings.Contains(generated, ".Id()") || strings.Contains(generated, ".Name()") {
		t.Fatalf("setter-only type must not reference nonexistent getters:\n%s", generated)
	}
	if !strings.Contains(generated, "UnmarshalJSON(") {
		t.Fatalf("expected UnmarshalJSON in generated code:\n%s", generated)
	}
	if strings.Contains(generated, "MarshalJSON()") {
		t.Fatalf("setter-only type without exported fields should not generate MarshalJSON:\n%s", generated)
	}
}

func TestConstructorGetSetGetterOnlyWithExportedFieldAndJSON(t *testing.T) {
	src := "package example\n\n// @getter\ntype MixedReadOnly struct {\n\tid    int\n\tLabel string\n}\n"
	testSrc := "package example\n\nimport (\n\t\"encoding/json\"\n\t\"testing\"\n)\n\nfunc TestMixedReadOnlyJSON(t *testing.T) {\n\tv := NewMixedReadOnly(9, \"tag\")\n\tb, err := json.Marshal(v)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(b) != \"{\\\"id\\\":9,\\\"label\\\":\\\"tag\\\"}\" {\n\t\tt.Fatalf(\"unexpected json: %s\", string(b))\n\t}\n\tvar out MixedReadOnly\n\tif err := json.Unmarshal([]byte(\"{\\\"id\\\":99,\\\"label\\\":\\\"new\\\"}\"), &out); err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif out.Label != \"new\" || out.id != 0 {\n\t\tt.Fatalf(\"unexpected unmarshaled struct: %+v\", out)\n\t}\n}\n"
	generated := runGetSetJSONCase(t, "mixed.go", src, "MixedReadOnly", "mixed.shootnew.mixedreadonly.go", testSrc)
	if strings.Contains(generated, "SetId(") {
		t.Fatalf("getter-only type must not reference nonexistent SetId:\n%s", generated)
	}
}
