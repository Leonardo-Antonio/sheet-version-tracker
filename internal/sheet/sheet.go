package sheet

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"excelversion/internal/version"
)

type Row struct {
	Developer string
	Sprint    string
	Branch    string
	Task      string
	Repo      string
	Final     string
	Done      string
}

func Fetch(sheetID, gid string) ([]Row, error) {
	url := fmt.Sprintf(
		"https://docs.google.com/spreadsheets/d/%s/export?format=csv&gid=%s",
		sheetID, gid,
	)
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d descargando %s", resp.StatusCode, url)
	}
	return parseCSV(resp.Body)
}

func parseCSV(r io.Reader) ([]Row, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}

	idx := map[string]int{
		"developer": -1,
		"sprint":    -1,
		"branch":    -1,
		"task":      -1,
		"repo":      -1,
		"final":     -1,
		"f. done":   -1,
	}
	for i, h := range records[0] {
		key := strings.ToLower(strings.TrimSpace(h))
		if _, ok := idx[key]; ok {
			idx[key] = i
		}
	}
	if idx["repo"] == -1 || idx["final"] == -1 {
		return nil, fmt.Errorf("no se encontraron las columnas 'Repo' y 'Final' en el header")
	}

	get := func(rec []string, i int) string {
		if i < 0 || i >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[i])
	}

	rows := make([]Row, 0, len(records)-1)
	for _, rec := range records[1:] {
		rows = append(rows, Row{
			Developer: get(rec, idx["developer"]),
			Sprint:    get(rec, idx["sprint"]),
			Branch:    get(rec, idx["branch"]),
			Task:      get(rec, idx["task"]),
			Repo:      get(rec, idx["repo"]),
			Final:     get(rec, idx["final"]),
			Done:      get(rec, idx["f. done"]),
		})
	}
	return rows, nil
}

// RowsFor returns rows whose Repo exactly matches repo and have a usable
// Final version, sorted descending by version with duplicates removed.
func RowsFor(rows []Row, repo string) []Row {
	var out []Row
	for _, r := range rows {
		if r.Repo == repo && r.Final != "" && r.Final != "-" {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return version.Less(out[j].Final, out[i].Final)
	})
	return dedupeByFinal(out)
}

func dedupeByFinal(rows []Row) []Row {
	seen := make(map[string]struct{}, len(rows))
	out := make([]Row, 0, len(rows))
	for _, r := range rows {
		if _, ok := seen[r.Final]; ok {
			continue
		}
		seen[r.Final] = struct{}{}
		out = append(out, r)
	}
	return out
}
