// Контрактный тест: каждый файл contracts/examples/*.json соответствует своей
// схеме из contracts/openapi.yaml (OpenAPI 3.1 = JSON Schema 2020-12).
//
//	make test-contract
//	# или: cd tests/contract && go test ./...
package contract

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

const specURL = "file:///contracts/openapi.json"

// Пример → схема из components.schemas. Новый пример без записи здесь роняет тест.
var exampleSchema = map[string]string{
	"achievements.response.200.json":      "AchievementList",
	"attempt.request.json":                "AttemptRequest",
	"attempt.response.201.json":           "AttemptResult",
	"course.response.200.json":            "Course",
	"contribution.request.json":           "ContributionRequest",
	"contribution.response.201.json":      "ContributionResponse",
	"error.calculation.503.json":          "Error",
	"error.idempotency.409.json":          "Error",
	"error.module_locked.409.json":        "Error",
	"error.time_zone_limit.429.json":      "Error",
	"me.patch.request.json":               "UserPatch",
	"me.response.200.json":                "User",
	"streak.response.200.json":            "Streak",
	"error.validation.422.json":           "Error",
	"goal.create.request.json":            "GoalCreate",
	"goal.patch.request.json":             "GoalPatch",
	"goal.response.201.json":              "Goal",
	"module.response.200.json":            "ModuleDetail",
	"portfolio.response.200.json":         "Portfolio",
	"progress.response.200.json":          "Progress",
	"projection.request.json":             "ProjectionRequest",
	"projection.response.200.json":        "ProjectionResponse",
	"register.request.json":               "Credentials",
	"register.response.201.json":          "AuthResponse",
	"transactions.list.response.200.json": "TransactionList",
}

func root(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func compiler(t *testing.T) *jsonschema.Compiler {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root(t), "contracts", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var spec any
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("openapi.yaml: %v", err)
	}
	// YAML → JSON → значения jsonschema (числа как json.Number).
	js, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("openapi.yaml → JSON: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(js))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.AssertFormat()
	if err := c.AddResource(specURL, doc); err != nil {
		t.Fatal(err)
	}
	return c
}

func schema(t *testing.T, c *jsonschema.Compiler, name string) *jsonschema.Schema {
	t.Helper()
	s, err := c.Compile(specURL + "#/components/schemas/" + name)
	if err != nil {
		t.Fatalf("схема %s: %v", name, err)
	}
	return s
}

func load(t *testing.T, path string) any {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	v, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		t.Fatalf("%s: %v", filepath.Base(path), err)
	}
	return v
}

func TestExamplesMatchSchemas(t *testing.T) {
	c := compiler(t)
	files, err := filepath.Glob(filepath.Join(root(t), "contracts", "examples", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("нет примеров: %v", err)
	}
	sort.Strings(files)
	seen := map[string]bool{}
	for _, f := range files {
		name := filepath.Base(f)
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			s, ok := exampleSchema[name]
			if !ok {
				t.Fatalf("пример %s не сопоставлен схеме — добавьте в exampleSchema", name)
			}
			if err := schema(t, c, s).Validate(load(t, f)); err != nil {
				t.Errorf("%s не соответствует %s:\n%v", name, s, err)
			}
		})
	}
	for name := range exampleSchema {
		if !seen[name] {
			t.Errorf("в exampleSchema есть %s, но файла нет", name)
		}
	}
}

// Негативная проверка самого теста: искажённые примеры обязаны отклоняться
// (иначе зелёный результат ничего не доказывает).
func TestValidatorRejectsBrokenExamples(t *testing.T) {
	c := compiler(t)
	cases := []struct{ schema, body, why string }{
		{"ContributionRequest", `{"amount":1500.00,"operation_type":"CONTRIBUTION"}`, "деньги числом, а не строкой"},
		{"ContributionRequest", `{"amount":"1500.00","operation_type":"WITHDRAWAL"}`, "недопустимый operation_type"},
		{"GoalCreate", `{"title":"x","target_amount":"100.00","contribution_amount":"10.00","period_months":36,"user_id":"00000000-0000-4000-8000-000000000000"}`, "user_id в теле запроса"},
		{"Error", `{"code":"NOT_FOUND"}`, "ошибка без обёртки error"},
		{"Credentials", `{"email":"a@example.org"}`, "нет пароля"},
	}
	for _, tc := range cases {
		v, err := jsonschema.UnmarshalJSON(strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		if schema(t, c, tc.schema).Validate(v) == nil {
			t.Errorf("%s: принят некорректный пример (%s)", tc.schema, tc.why)
		}
	}
}
