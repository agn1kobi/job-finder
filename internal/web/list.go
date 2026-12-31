package web

import (
	"cmp"
	_ "embed"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/app"
	"github.com/agn1kobi/job-finder/internal/applog"
)

//go:embed web.html
var listHTML string

const firstRows = 50

type listPage struct {
	app.Overview
	All       string
	Tabs      []tab
	Columns   []column
	Message   string
	Back      string
	LongWait  int
	Online    bool
	Connected time.Time
}

type tab struct {
	Name, Link string
	Count      int
	Current    bool
}

type column struct{ Name, Link, Arrow string }

func (web *Server) list(r *http.Request) (any, error) {
	overview, err := web.app.Overview(r.Context())
	if err != nil {
		return nil, err
	}
	group, order := cmp.Or(r.FormValue("show"), "all"), cmp.Or(r.FormValue("sort"), "-applied")
	page := listPage{
		Overview: overview, Tabs: tabs(overview.Items, group, order), Columns: columns(group, order),
		Back: pageLink(group, order), LongWait: app.LongWait, Online: web.gmail != nil,
	}
	page.Items = filterItems(overview.Items, group)
	sortItems(page.Items, order)
	if len(page.Items) > firstRows && r.FormValue("rows") != "all" {
		page.All = fmt.Sprintf("Show all %d", len(page.Items))
		page.Items = page.Items[:firstRows]
	}
	if page.Online {
		if page.Connected, err = web.gmail.ConnectedSince(r.Context()); err != nil {
			return nil, err
		}
	}
	page.Message = web.takeMessage()
	return page, nil
}

var longWaits = fmt.Sprintf("no answer in %d days", app.LongWait)

func filterItems(items []app.Item, group string) []app.Item {
	var kept []app.Item
	for _, it := range items {
		if group == "all" || group == string(it.Group) || group == longWaits && it.Long {
			kept = append(kept, it)
		}
	}
	return kept
}

func sortItems(items []app.Item, order string) {
	name, down := strings.CutPrefix(order, "-")
	slices.SortStableFunc(items, func(a, b app.Item) int {
		x, y := sortText(a, name), sortText(b, name)
		if x == "" || y == "" {
			return cmp.Compare(y, x)
		}
		if down {
			x, y = y, x
		}
		return cmp.Compare(x, y)
	})
}

func sortText(it app.Item, name string) string {
	switch name {
	case "company":
		return strings.ToLower(it.Row.Company)
	case "role":
		return strings.ToLower(it.Row.Role)
	case "status":
		return string(it.Group) + " " + it.Row.Result
	case "applied":
		return it.Row.DateApplied
	case "days":
		if it.Days >= 0 {
			return fmt.Sprintf("%06d", it.Days)
		}
	}
	return ""
}

func pageLink(group, order string) string {
	return "/?" + url.Values{"show": {group}, "sort": {order}}.Encode()
}

func tabs(items []app.Item, current, order string) []tab {
	var tabs []tab
	for _, name := range []string{"all", string(applog.ToApply), string(applog.NoAnswer), longWaits, string(applog.InProgress), string(applog.Closed), string(applog.NotApplied)} {
		tabs = append(tabs, tab{name, pageLink(name, order), len(filterItems(items, name)), name == current})
	}
	return tabs
}

func columns(group, order string) []column {
	var columns []column
	for _, name := range []string{"company", "role", "status", "applied", "days"} {
		next, arrow := name, ""
		switch order {
		case name:
			next, arrow = "-"+name, "▲"
		case "-" + name:
			arrow = "▼"
		}
		columns = append(columns, column{name, pageLink(group, next), arrow})
	}
	return columns
}
