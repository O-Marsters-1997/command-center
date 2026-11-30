package web_test

import (
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/O-Marsters-1997/command-center/internal/web/htmltest"
)

func TestBoardFragment(t *testing.T) {
	t.Parallel()

	board := htmltest.Parse(t, renderBoard(t, seededServer(t))).One(t, "div#board")
	root, err := html.Parse(strings.NewReader(board.HTML()))
	if err != nil {
		t.Fatalf("parse board elements: %v", err)
	}
	var check func(*html.Node)
	check = func(node *html.Node) {
		if node.Type == html.ElementNode && strings.Contains(node.Data, "-") {
			t.Errorf("GET /board contains a hyphenated element <%s>", node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			check(child)
		}
	}
	check(root)
}
