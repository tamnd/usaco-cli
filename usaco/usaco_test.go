package usaco_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/usaco-cli/usaco"
)

func newTestClient(ts *httptest.Server) *usaco.Client {
	cfg := usaco.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return usaco.NewClient(cfg)
}

// contestHTML returns a minimal contest results page with N divisions, each with M problems.
func contestHTML(divisionProblems map[string][]struct{ name string; cpid int }) string {
	var sb strings.Builder
	sb.WriteString("<html><body>")
	for div, probs := range divisionProblems {
		fmt.Fprintf(&sb, "<h2> USACO 2024 December Contest, %s </h2>\n", div)
		for _, p := range probs {
			fmt.Fprintf(&sb, "<b>%s</b>\n", p.name)
			fmt.Fprintf(&sb, `<a href='index.php?page=viewproblem2&cpid=%d'>View problem</a>`+"\n", p.cpid)
		}
	}
	sb.WriteString("</body></html>")
	return sb.String()
}

func TestListContest(t *testing.T) {
	html := contestHTML(map[string][]struct{ name string; cpid int }{
		"Gold": {
			{"Problem A", 1001},
			{"Problem B", 1002},
		},
	})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, html)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	problems, err := c.ListContest(context.Background(), "dec24", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2", len(problems))
	}
	if problems[0].Name != "Problem A" {
		t.Errorf("problems[0].Name = %q, want %q", problems[0].Name, "Problem A")
	}
	if problems[0].ID != 1001 {
		t.Errorf("problems[0].ID = %d, want 1001", problems[0].ID)
	}
}

func TestListContestFilterDivision(t *testing.T) {
	html := `<html><body>
<h2> USACO 2024 December Contest, Gold </h2>
<b>Gold Problem</b>
<a href='index.php?page=viewproblem2&cpid=1001'>View problem</a>
<h2> USACO 2024 December Contest, Silver </h2>
<b>Silver Problem</b>
<a href='index.php?page=viewproblem2&cpid=2001'>View problem</a>
</body></html>`
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, html)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	problems, err := c.ListContest(context.Background(), "dec24", "Gold", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 {
		t.Fatalf("got %d problems, want 1", len(problems))
	}
	if problems[0].Division != "Gold" {
		t.Errorf("division = %q, want Gold", problems[0].Division)
	}
}

func TestContests(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	defer ts.Close()

	c := newTestClient(ts)
	contests, err := c.Contests(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(contests) != 5 {
		t.Fatalf("got %d contests, want 5", len(contests))
	}
	// Newest first: open26, feb26, jan26, dec25, open25
	if contests[0].Code != "open26" {
		t.Errorf("first contest = %q, want open26", contests[0].Code)
	}
}
