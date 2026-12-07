package parser

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func TestFetchLatestResultsYear(t *testing.T) {
	current := time.Now().Year()
	resultsPath := "/en/results/" + time.Now().Format("2006") + "/races"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/en/results":
			http.Redirect(w, r, resultsPath, http.StatusFound)
		case resultsPath:
			w.Write([]byte(`<button>Current season</button><a href="/en/results/1950/races">1950</a>
				<a href="/en/results/2999/races">2999</a>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	year, err := FetchLatestResultsYear(server.URL + "/en/results")
	if err != nil || year != time.Now().Format("2006") {
		t.Fatalf("FetchLatestResultsYear() = %q, %v (want %d)", year, err, current)
	}
	if _, err := FetchLatestResultsYear(server.URL + "/missing"); err == nil {
		t.Fatal("expected a fetch error")
	}
}

func TestReadResults(t *testing.T) {
	const name = `<span class="max-lg:hidden">Kimi</span>&nbsp;<span class="max-md:hidden">Antonelli</span><span class="md:hidden">ANT</span>`
	tests := []struct {
		name    string
		html    string
		columns []column
		want    string
	}{
		{
			"drivers with reordered columns", `<table><thead><tr><th>Driver</th><th>Pos.</th><th>Nationality</th><th>Team</th><th>Pts.</th></tr></thead>
			<tbody><tr><td>` + name + `</td><td>1</td><td>ITA</td><td>Mercedes</td><td>442</td></tr></tbody></table>`,
			driverColumns, "1|Kimi Antonelli|ITA|Mercedes|442",
		},
		{
			"teams", `<table><thead><tr><th>Pos.</th><th>Team</th><th>Pts.</th></tr></thead>
			<tbody><tr><td>1</td><td><a>Mercedes</a></td><td>736</td></tr></tbody></table>`,
			teamColumns, "1|Mercedes|736",
		},
		{
			"races with flag title", `<table><thead><tr><th>Grand Prix</th><th>Date</th><th>Winner</th><th>Team</th><th>Laps</th><th>Time</th></tr></thead>
			<tbody><tr><td><a><svg><title>Flag of United States</title></svg>United States</a></td><td>25 Oct</td><td>` + name + `</td>
			<td>Mercedes</td><td>56</td><td>1:30:15.001</td></tr></tbody></table>`,
			raceColumns, "United States|25 Oct|Kimi Antonelli|Mercedes|56|1:30:15.001",
		},
		{
			"empty season", `<table><thead><tr><th>Pos.</th><th>Team</th><th>Pts.</th></tr></thead><tbody></tbody></table>`,
			teamColumns, "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(tt.html))
			if err != nil {
				t.Fatal(err)
			}
			rows, err := readResults(doc, tt.columns, func(values []string) string { return strings.Join(values, "|") })
			if err != nil || strings.Join(rows, "\n") != tt.want {
				t.Fatalf("readResults() = %v, %v (want %q)", rows, err, tt.want)
			}
		})
	}
}

func TestReadResultsMissingTable(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<h1>Service unavailable</h1>"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := readResults(doc, teamColumns, func(values []string) []string { return values }); err == nil {
		t.Fatal("expected an error for a page without a results table")
	}
}
