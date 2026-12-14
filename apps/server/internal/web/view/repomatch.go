package view

type RepoMatch struct {
	Repo string `json:"repo"` // owner/name; "" when no tracked repo holds dir
	URL  string `json:"url"`  // the page to open: the repo's, else home
}
