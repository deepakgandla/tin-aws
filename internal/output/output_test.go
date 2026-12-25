package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestJSON(t *testing.T) {
	var buf bytes.Buffer
	input := struct { Name string `json:"name"` }{Name: "tin"}
	if err := JSON(&buf, input); err != nil { t.Fatal(err) }
	var got map[string]string
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil { t.Fatal(err) }
	if got["name"] != "tin" { t.Fatalf("unexpected JSON: %s", buf.String()) }
}

func TestTable(t *testing.T) {
	var buf bytes.Buffer
	if err := Table(&buf, []string{"SERVICE", "STATUS"}, [][]string{{"S3", "planned"}}); err != nil { t.Fatal(err) }
	if !strings.Contains(buf.String(), "SERVICE") || !strings.Contains(buf.String(), "S3") { t.Fatalf("unexpected table: %q", buf.String()) }
}
