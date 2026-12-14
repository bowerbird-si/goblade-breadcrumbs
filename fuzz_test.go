package breadcrumbs_test

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-breadcrumbs"
	"golang.org/x/net/html"
)

var htmlViews = []string{"bootstrap4", "bootstrap5", "bulma", "foundation6", "materialize", "tailwind", "uikit"}

func FuzzTrailGenerate(f *testing.F) {
	f.Add([]byte{0})
	f.Add([]byte{1, 2, 3, 4})
	f.Add([]byte{2, 3, 4, 1})
	f.Fuzz(func(t *testing.T, edges []byte) {
		if len(edges) == 0 || len(edges) > 128 {
			return
		}
		b := breadcrumbs.New()
		for i, edge := range edges {
			check(t, b.For(string(rune(i)), func(trail *breadcrumbs.Trail, _ ...any) error {
				if edge != 0 {
					if err := trail.Parent(string(rune(int(edge) % len(edges)))); err != nil {
						return err
					}
				}
				trail.Push("crumb")
				return nil
			}))
		}
		crumbs, err := b.Generate(t.Context(), "\x00")
		if err != nil {
			if !errors.Is(err, breadcrumbs.ErrCycle) && !errors.Is(err, breadcrumbs.ErrDepth) {
				t.Fatal(err)
			}
			return
		}
		if len(crumbs) < 1 || len(crumbs) > breadcrumbs.MaxParentDepth+1 {
			t.Fatalf("invalid trail length %d", len(crumbs))
		}
	})
}

func FuzzRenderViews(f *testing.F) {
	f.Add("<script>alert(1)</script>", `/" onclick="x`, uint8(0))
	f.Add("Café — 日本語 😀", "/path?x=1&y=2", uint8(2))
	f.Add("Linked", "0", uint8(5))
	b := breadcrumbs.New()
	check(f, b.For("list", func(t *breadcrumbs.Trail, params ...any) error {
		t.PushLink(params[0].(string), params[1].(string)).Push("Current")
		return nil
	}))
	f.Fuzz(func(t *testing.T, title, url string, which uint8) {
		if len(title)+len(url) > 4096 {
			return
		}
		out, err := b.View(t.Context(), "breadcrumbs::"+htmlViews[int(which)%len(htmlViews)], "list", title, url)
		check(t, err)
		tokenizer := html.NewTokenizer(strings.NewReader(out))
		for {
			switch tokenizer.Next() {
			case html.ErrorToken:
				if tokenizer.Err() != io.EOF {
					t.Fatal(tokenizer.Err())
				}
				return
			case html.StartTagToken, html.SelfClosingTagToken:
				switch token := tokenizer.Token(); token.Data {
				case "nav", "ol", "ul", "li", "a", "span", "div":
					for _, attr := range token.Attr {
						switch attr.Key {
						case "aria-label", "aria-current", "class", "href", "role":
						default:
							t.Fatalf("unexpected attribute %q", attr.Key)
						}
					}
				default:
					t.Fatalf("unexpected element %q", token.Data)
				}
			}
		}
	})
}

func TestJSONLDScriptEscaping(t *testing.T) {
	b := breadcrumbs.New()
	check(t, b.For("home", func(trail *breadcrumbs.Trail, _ ...any) error {
		trail.PushWith("</ScRiPt><!--<script>", nil, map[string]any{"image": "<img>"})
		return nil
	}))
	assertJSONLD(t, b, "</ScRiPt><!--<script>", "/a?q=</script>")
}

func FuzzJSONLD(f *testing.F) {
	f.Add("</script><!--<script>", "/a?q=</script>")
	f.Add("Café 😀 \u2028", "/a?x=1&y=2")
	f.Add("", "")
	b := breadcrumbs.New()
	check(f, b.For("home", func(trail *breadcrumbs.Trail, p ...any) error {
		trail.PushWith(p[0].(string), nil, map[string]any{"image": p[0]})
		return nil
	}))
	f.Fuzz(func(t *testing.T, title, url string) {
		if len(title)+len(url) > 4096 || !utf8.ValidString(title) || !utf8.ValidString(url) {
			return
		}
		assertJSONLD(t, b, title, url)
	})
}

func assertJSONLD(t *testing.T, b *breadcrumbs.Breadcrumbs, title, url string) {
	t.Helper()
	ctx := breadcrumbs.WithFullURL(t.Context(), url)
	out, err := b.View(ctx, "breadcrumbs::json-ld", "home", title)
	check(t, err)
	const start = `<script type="application/ld+json">`
	body, ok := strings.CutPrefix(out, start)
	if !ok || !strings.HasSuffix(body, "</script>\n") {
		t.Fatalf("unexpected script wrapper %q", out)
	}
	body = strings.TrimSuffix(body, "</script>\n")
	if strings.ContainsAny(body, "<>") {
		t.Fatalf("unescaped script contents %q", body)
	}
	var doc struct {
		Items []struct {
			Item struct {
				ID   string `json:"@id"`
				Name string `json:"name"`
			} `json:"item"`
		} `json:"itemListElement"`
	}
	check(t, json.Unmarshal([]byte(body), &doc))
	if len(doc.Items) != 1 || doc.Items[0].Item.ID != url || doc.Items[0].Item.Name != title {
		t.Fatalf("JSON-LD data changed: %s", body)
	}
}

func TestJSONLDEncodingError(t *testing.T) {
	b := breadcrumbs.New()
	check(t, b.For("invalid", func(trail *breadcrumbs.Trail, _ ...any) error {
		trail.PushWith("Now", nil, map[string]any{"image": math.Inf(1)})
		return nil
	}))
	out, err := b.View(t.Context(), "breadcrumbs::json-ld", "invalid")
	if !errors.Is(err, goblade.ErrRender) || out != "" {
		t.Fatalf("got %q, %v", out, err)
	}
}
