// Package parser reads results from the official Formula 1 website.
package parser

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/yusufdundar/formulago/model"
)

const resultsURL = "https://www.formula1.com/en/results"

var httpClient = &http.Client{Timeout: 30 * time.Second}

func fetchDocument(address string) (*goquery.Document, *url.URL, error) {
	res, err := httpClient.Get(address)
	if err != nil {
		return nil, nil, fmt.Errorf("fetch %s: %w", address, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("fetch %s: %s", address, res.Status)
	}
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", address, err)
	}
	return doc, res.Request.URL, nil
}

// FetchLatestResultsYear returns the newest season advertised by the given
// results page or its redirect, up to the current calendar year.
func FetchLatestResultsYear(initialURL string) (string, error) {
	doc, pageURL, err := fetchDocument(initialURL)
	if err != nil {
		return "", err
	}
	year := latestResultsYear(doc, pageURL, time.Now().Year())
	if year == 0 {
		return "", fmt.Errorf("no season found at %s", pageURL)
	}
	return strconv.Itoa(year), nil
}

func latestResultsYear(doc *goquery.Document, pageURL *url.URL, currentYear int) int {
	latest := 0
	consider := func(path string) {
		path, ok := strings.CutPrefix(path, "/en/results/")
		if !ok {
			return
		}
		yearText, view, ok := strings.Cut(strings.TrimSuffix(path, "/"), "/")
		if !ok || len(yearText) != 4 || (view != "races" && view != "drivers" && view != "team") {
			return
		}
		year, err := strconv.Atoi(yearText)
		if err == nil && year >= 1950 && year <= currentYear && year > latest {
			latest = year
		}
	}

	// The site renders the selected season as a button, so include the final URL.
	consider(pageURL.Path)
	doc.Find("a[href]").Each(func(_ int, link *goquery.Selection) {
		href, _ := link.Attr("href")
		target, err := pageURL.Parse(href)
		if err == nil && target.Host == pageURL.Host {
			consider(target.Path)
		}
	})
	return latest
}

func fetchResults(view string) (*goquery.Document, error) {
	year, err := FetchLatestResultsYear(resultsURL)
	if err != nil {
		return nil, err
	}
	doc, _, err := fetchDocument(resultsURL + "/" + year + "/" + view)
	return doc, err
}

func cellText(cell *goquery.Selection) string {
	return strings.Join(strings.Fields(cell.Text()), " ")
}

func driverName(cell *goquery.Selection) string {
	// The mobile layout uses a separate span for the driver's three-letter code.
	cell = cell.Clone()
	cell.Find(`span[class~="md:hidden"]`).Remove()
	first := cellText(cell.Find(`span[class~="max-lg:hidden"]`))
	last := cellText(cell.Find(`span[class~="max-md:hidden"]`))
	if first != "" && last != "" {
		return first + " " + last
	}
	return cellText(cell)
}

func raceName(cell *goquery.Selection) string {
	cell = cell.Clone()
	cell.Find("svg").Remove()
	return cellText(cell)
}

type column struct {
	header string
	read   func(*goquery.Selection) string
}

func readResults[T any](doc *goquery.Document, columns []column, makeResult func([]string) T) ([]T, error) {
	for _, table := range doc.Find("table").EachIter() {
		headers := make(map[string]int)
		table.Find("thead tr").First().ChildrenFiltered("th").Each(func(i int, header *goquery.Selection) {
			name := strings.ToLower(strings.TrimSuffix(cellText(header), "."))
			if name == "car" {
				name = "team"
			}
			headers[name] = i
		})

		indices := make([]int, 0, len(columns))
		for _, col := range columns {
			if index, ok := headers[col.header]; ok {
				indices = append(indices, index)
			}
		}
		if len(indices) != len(columns) {
			continue
		}

		var results []T
		for _, row := range table.Find("tbody tr").EachIter() {
			cells := row.ChildrenFiltered("td")
			values := make([]string, len(columns))
			for i, index := range indices {
				if index >= cells.Length() || cells.Eq(index).Is("[colspan]") {
					return nil, fmt.Errorf("unexpected row in %s results table", columns[1].header)
				}
				values[i] = columns[i].read(cells.Eq(index))
			}
			results = append(results, makeResult(values))
		}
		return results, nil
	}
	return nil, fmt.Errorf("could not find the expected Formula 1 results table")
}

var driverColumns = []column{
	{"pos", cellText}, {"driver", driverName}, {"nationality", cellText}, {"team", cellText}, {"pts", cellText},
}

var teamColumns = []column{
	{"pos", cellText}, {"team", cellText}, {"pts", cellText},
}

var raceColumns = []column{
	{"grand prix", raceName}, {"date", cellText}, {"winner", driverName},
	{"team", cellText}, {"laps", cellText}, {"time", cellText},
}

func loadResults[T any](view string, columns []column, makeResult func([]string) T) ([]T, error) {
	doc, err := fetchResults(view)
	if err != nil {
		return nil, err
	}
	results, err := readResults(doc, columns, makeResult)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", view, err)
	}
	return results, nil
}

// DriverStandings fetches the latest published driver standings.
func DriverStandings() ([]model.Driver, error) {
	return loadResults("drivers", driverColumns, func(v []string) model.Driver {
		return model.Driver{Pos: v[0], Name: v[1], Nat: v[2], Team: v[3], Pts: v[4]}
	})
}

// TeamStandings fetches the latest published constructor standings.
func TeamStandings() ([]model.Team, error) {
	return loadResults("team", teamColumns, func(v []string) model.Team {
		return model.Team{Pos: v[0], Name: v[1], Pts: v[2]}
	})
}

// RaceResults fetches the latest published season's race results.
func RaceResults() ([]model.Race, error) {
	return loadResults("races", raceColumns, func(v []string) model.Race {
		return model.Race{GrandPrix: v[0], Date: v[1], Winner: v[2], Car: v[3], Laps: v[4], Time: v[5]}
	})
}

// ParseDriver returns the driver standings and logs any fetch or parse error.
func ParseDriver() []model.Driver { return logError(DriverStandings()) }

// ParseTeam returns the constructor standings and logs any fetch or parse error.
func ParseTeam() []model.Team { return logError(TeamStandings()) }

// ParseRace returns race results and logs any fetch or parse error.
func ParseRace() []model.Race { return logError(RaceResults()) }

func logError[T any](results []T, err error) []T {
	if err != nil {
		log.Print(err)
	}
	return results
}
