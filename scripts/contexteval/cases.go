// Purpose: Define reproducible input-token and comprehension cases without private project data.
// Pattern: Deterministic evaluation fixtures.
// Usage: The contexteval command sends each case's original and represented tool result.
// Related: scripts/contexteval/main.go, internal/agent/context/representation/representation_test.go.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type evalCase struct{ name, body, question, expected string }

func envelope(result string) string {
	return `{"status":"completed","return_status":"value","result":` + result + `,"tool_calls":1}`
}

func cases() []evalCase {
	var rows []string
	for i := range 80 {
		status := "passed"
		if i == 37 || i == 68 {
			status = "failed"
		}
		rows = append(rows, fmt.Sprintf(`{"file_path":"src/unit_%02d.go","check_status":%q,"elapsed_ms":10,"owner_name":"team_%d"}`, i, status, i%4))
	}
	// Whitespace and optional Unicode escapes exercise standard JSON rewriting.
	table := envelope("[\n        " + strings.Join(rows, ",\n        ") + "\n]")
	var mixed []string
	for i := range 40 {
		value := `null`
		if i == 17 {
			value = `""`
		}
		if i == 23 {
			value = `"null"`
		}
		mixed = append(mixed, fmt.Sprintf(`{"record_id":%d,"exact_value":%s,"large_identifier":"900719925474099312345","file_path":"src/한글_%d.go"}`, i, value, i))
	}
	mixedTable := strings.ReplaceAll(envelope("["+strings.Join(mixed, ",")+"]"), "한글", `\ud55c\uae00`)
	logs := "INFO start\n" + strings.Repeat("INFO passed\n", 120) + "ERROR rare: config mismatch\n" + strings.Repeat("INFO passed\n", 45) + "INFO finished"
	logBody, _ := json.Marshal(map[string]any{"Status": "exited", "ExitCode": 1, "Truncated": false, "Stdout": logs, "Stderr": ""})
	logJSON := strings.ReplaceAll(string(logBody), "INFO", `\u0049NFO`)
	code := "package fixture\n\n// Empty lines must remain.\n" + strings.Repeat("// context comment\n", 120) + "func Value() int {\n\treturn 41\n}\n"
	codeBody, _ := json.Marshal(code)
	var quoted strings.Builder
	for i := range 80 {
		status := "ok"
		if i == 37 {
			status = "failed"
		}
		line, _ := json.Marshal(map[string]any{"file_path": fmt.Sprintf("src/unit_%02d.go", i), "status": status, "message": "The checker said \"complete\"; path=C:\\workspace\\src"})
		quoted.Write(line)
		quoted.WriteByte('\n')
	}
	quotedBody, _ := json.Marshal(map[string]any{"Status": "exited", "ExitCode": 1, "Stdout": quoted.String(), "Stderr": "", "Truncated": false})
	var jsx strings.Builder
	for i := range 80 {
		fmt.Fprintf(&jsx, "<Panel file=\"src/unit_%02d.tsx\" enabled={a && b}>value</Panel>\n", i)
	}
	jsxBody, _ := json.Marshal(map[string]any{"Status": "exited", "ExitCode": 0, "Stdout": jsx.String(), "Stderr": "", "Truncated": false})
	return []evalCase{
		{"jsx_log", envelope(string(jsxBody)), `Return {"lines":number of nonempty lines,"has_and":whether the text contains &&,"last_path":the file path in the last line}.`, `{"lines":80,"has_and":true,"last_path":"src/unit_79.tsx"}`},
		{"quoted_log", envelope(string(quotedBody)), `Return {"total":number of JSON log records,"failed":[file_path of every failed record],"last":last file_path,"message":the exact message of the first record}.`, `{"total":80,"failed":["src/unit_37.go"],"last":"src/unit_79.go","message":"The checker said \"complete\"; path=C:\\workspace\\src"}`},
		{"table_lookup", table, `Return {"first":first file_path,"middle":file_path at zero-based index 37,"last":last file_path,"owner":owner_name at index 37}.`, `{"first":"src/unit_00.go","middle":"src/unit_37.go","last":"src/unit_79.go","owner":"team_1"}`},
		{"table_exhaustive", table, `List every failed file in source order. Return {"failed":[file_path,...],"total":total record count}.`, `{"failed":["src/unit_37.go","src/unit_68.go"],"total":80}`},
		{"table_aggregate", table, `Return {"sum_ms":sum of elapsed_ms for all records,"team_2_count":number with owner_name team_2}.`, `{"sum_ms":800,"team_2_count":20}`},
		{"types_unicode", mixedTable, `Return {"empty_ids":record_ids with exact_value an empty string,"string_null_ids":record_ids with exact_value the string null,"null_count":number of JSON null values,"path":file_path for record_id 17,"large_id":large_identifier for record_id 17}.`, `{"empty_ids":[17],"string_null_ids":[23],"null_count":38,"path":"src/한글_17.go","large_id":"900719925474099312345"}`},
		{"log_rare", envelope(logJSON), `Return {"exit_code":ExitCode,"error":"the complete ERROR line without its newline","last":"the final log line"}.`, `{"exit_code":1,"error":"ERROR rare: config mismatch","last":"INFO finished"}`},
		{"log_counts", envelope(logJSON), `Return {"passed":total occurrences of INFO passed,"before_error":INFO passed occurrences before ERROR,"after_error":INFO passed occurrences after ERROR,"total_lines":number of log lines}.`, `{"passed":165,"before_error":120,"after_error":45,"total_lines":168}`},
		{"source_passthrough", envelope(string(codeBody)), `Return {"return_value":integer returned by Value,"blank_after_package":whether there is an empty line immediately after package fixture}.`, `{"return_value":41,"blank_after_package":true}`},
	}
}
