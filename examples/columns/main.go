// Port of ref/rich/examples/columns.py
//
// This example shows how to display content in columns.
//
// The data is pulled from https://randomuser.me
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	richcolumns "github.com/chhongzh/go-rich/columns"
	richconsole "github.com/chhongzh/go-rich/console"
	richcore "github.com/chhongzh/go-rich/core"
	richgeometry "github.com/chhongzh/go-rich/geometry"
	richpanel "github.com/chhongzh/go-rich/panel"
)

// getContent extracts text from a user dict.
func getContent(user map[string]any) string {
	location, _ := user["location"].(map[string]any)
	name, _ := user["name"].(map[string]any)
	country := stringField(location, "country")
	fullName := stringField(name, "first") + " " + stringField(name, "last")
	return fmt.Sprintf("[b]%s[/b]\n[yellow]%s", fullName, country)
}

// stringField returns m[key] as a string (empty string when absent).
func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	value, _ := m[key].(string)
	return value
}

// normalizeJSON converts json.Number values to int64 or float64 so that
// pretty-printing matches Python's json.loads (which yields int or float).
func normalizeJSON(value any) any {
	switch typed := value.(type) {
	case json.Number:
		text := typed.String()
		if !strings.ContainsAny(text, ".eE") {
			if parsed, err := strconv.ParseInt(text, 10, 64); err == nil {
				return parsed
			}
		}
		if parsed, err := strconv.ParseFloat(text, 64); err == nil {
			return parsed
		}
		return text
	case map[string]any:
		for key, item := range typed {
			typed[key] = normalizeJSON(item)
		}
		return typed
	case []any:
		for index, item := range typed {
			typed[index] = normalizeJSON(item)
		}
		return typed
	default:
		return value
	}
}

func main() {
	if code := run(); code != 0 {
		os.Exit(code)
	}
}

func run() int {
	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Get("https://randomuser.me/api/?results=30")
	if err != nil {
		// As in Python, the network error propagates.
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		fmt.Fprintf(os.Stderr, "HTTP error %s\n", response.Status)
		return 1
	}
	decoder := json.NewDecoder(response.Body)
	decoder.UseNumber()
	var payload map[string]any
	if err := decoder.Decode(&payload); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	normalizeJSON(payload)
	users, _ := payload["results"].([]any)

	console := richconsole.NewConsole()

	console.PrintWith([]any{users}, richcore.WithPrintOverflow(richgeometry.OverflowIgnore), richcore.WithPrintCrop(false))
	userRenderables := make([]richgeometry.RenderableType, 0, len(users))
	for _, item := range users {
		user, _ := item.(map[string]any)
		userRenderables = append(userRenderables, richpanel.NewPanel(getContent(user)))
	}
	console.Print(richcolumns.NewColumns(userRenderables))
	return 0
}
