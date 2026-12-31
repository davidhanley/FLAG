package burp

import (
	"bytes"
	"strings"
	"testing"
)

func TestHtmlRendersNestedElements(t *testing.T) {
	got := Html(
		[]any{
			":div#app.hero",
			map[any]any{":data-role": "main"},
			[]any{":span", "Hello & <world>"},
			[]any{":br"},
		},
	)

	want := `<div id="app" class="hero" data-role="main"><span>Hello &amp; &lt;world&gt;</span><br></div>`
	if got != want {
		t.Fatalf("unexpected html: %q", got)
	}
}

func TestHtml5PrefixesDoctype(t *testing.T) {
	got := Html5([]any{":html", []any{":body", "ok"}})
	want := `<!DOCTYPE html><html><body>ok</body></html>`
	if got != want {
		t.Fatalf("unexpected html5: %q", got)
	}
}

func TestHtml5WrapsAttrMapAsHtml(t *testing.T) {
	got := Html5(
		map[any]any{":lang": "en"},
		[]any{":head", []any{":title", "Hi"}},
		[]any{":body", []any{":h1", "Hi"}},
	)
	want := `<!DOCTYPE html><html lang="en"><head><title>Hi</title></head><body><h1>Hi</h1></body></html>`
	if got != want {
		t.Fatalf("unexpected html5: %q", got)
	}
}

func TestHtmlFlattensNestedSequences(t *testing.T) {
	got := Html([]any{
		":tr",
		[]any{":th", "Name"},
		[]any{
			[]any{":th", "Event 1"},
			[]any{":th", "Event 2"},
		},
	})
	want := `<tr><th>Name</th><th>Event 1</th><th>Event 2</th></tr>`
	if got != want {
		t.Fatalf("unexpected nested seq html: %q", got)
	}
}

func TestRawBypassesEscaping(t *testing.T) {
	got := Html([]any{":p", Raw("<strong>raw</strong>")})
	want := `<p><strong>raw</strong></p>`
	if got != want {
		t.Fatalf("unexpected raw html: %q", got)
	}
}

func TestStyleMapRendersAsCSSDeclarations(t *testing.T) {
	got := Html([]any{
		":div",
		map[any]any{
			":style": map[any]any{
				":font-size": "12px",
				":color":     "red",
			},
		},
	})

	if !strings.HasPrefix(got, `<div style="`) || !strings.HasSuffix(got, `"></div>`) {
		t.Fatalf("unexpected style markup shell: %q", got)
	}
	if !strings.Contains(got, `color: red`) || !strings.Contains(got, `font-size: 12px`) {
		t.Fatalf("expected css declarations in style attr, got %q", got)
	}
	if strings.Contains(got, "map[") {
		t.Fatalf("style attr should not stringify map: %q", got)
	}
}

func TestTagTokenAndAttrMapMergeIDAndClass(t *testing.T) {
	got := Html([]any{
		":div#token-id.token-a",
		map[any]any{":id": "map-id", ":class": "token-b map-c"},
		"ok",
	})
	want := `<div id="map-id" class="token-a token-b map-c">ok</div>`
	if got != want {
		t.Fatalf("unexpected id/class merge: %q", got)
	}
}

func TestBooleanAttrsRenderAsBareOrOmitted(t *testing.T) {
	got := Html([]any{
		":input",
		map[any]any{
			":disabled": true,
			":readonly": false,
			":required": nil,
			":name":     "n",
		},
	})
	want := `<input disabled name="n">`
	if got != want {
		t.Fatalf("unexpected boolean attrs: %q", got)
	}
}

func TestHtmlWriterArityStreamsWithoutBuildingString(t *testing.T) {
	var out bytes.Buffer
	ret := Html(&out, []any{":p", "stream"})
	if ret != "" {
		t.Fatalf("writer arity should return empty string, got %q", ret)
	}
	if out.String() != `<p>stream</p>` {
		t.Fatalf("unexpected streamed html: %q", out.String())
	}
}

func TestHtml5WriterArityStreamsWithoutBuildingString(t *testing.T) {
	var out bytes.Buffer
	ret := Html5(&out, map[any]any{":lang": "en"}, []any{":body", "ok"})
	if ret != "" {
		t.Fatalf("writer arity should return empty string, got %q", ret)
	}
	want := `<!DOCTYPE html><html lang="en"><body>ok</body></html>`
	if out.String() != want {
		t.Fatalf("unexpected streamed html5: %q", out.String())
	}
}

func TestFRSStyleTableSnippet(t *testing.T) {
	got := Html([]any{
		":table.results",
		[]any{
			":tr",
			[]any{":th", "Race"},
			[]any{":th", "Category"},
		},
		[]any{
			":tr",
			[]any{":td", []any{":span", "FFA Milwaukee 2026"}},
			[]any{":td", []any{":span", "Power Hour"}},
		},
	})
	want := `<table class="results"><tr><th>Race</th><th>Category</th></tr><tr><td><span>FFA Milwaukee 2026</span></td><td><span>Power Hour</span></td></tr></table>`
	if got != want {
		t.Fatalf("unexpected frs-style html: %q", got)
	}
}
