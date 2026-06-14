package usaco

// Problem is a single USACO competition problem.
type Problem struct {
	Rank     int    `json:"rank"     csv:"rank"     tsv:"rank"`
	ID       int    `json:"id"       csv:"id"       tsv:"id"`
	Name     string `json:"name"     csv:"name"     tsv:"name"`
	Contest  string `json:"contest"  csv:"contest"  tsv:"contest"`
	Division string `json:"division" csv:"division" tsv:"division"`
	Year     string `json:"year"     csv:"year"     tsv:"year"`
	URL      string `json:"url"      csv:"url"      tsv:"url"`
}

// Contest is a USACO competition round.
type Contest struct {
	Rank   int    `json:"rank"   csv:"rank"   tsv:"rank"`
	Code   string `json:"code"   csv:"code"   tsv:"code"`
	Name   string `json:"name"   csv:"name"   tsv:"name"`
	Year   string `json:"year"   csv:"year"   tsv:"year"`
	Season string `json:"season" csv:"season" tsv:"season"`
	URL    string `json:"url"    csv:"url"    tsv:"url"`
}
