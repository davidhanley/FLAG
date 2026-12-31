package runtime

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBurpHtmlThroughStaticBind(t *testing.T) {
	// Burp is a libraries/*.lib module for FLAG code; the runtime still exposes
	// the static GoBind_* adapters used by that library.
	got := Call(
		GoBind_burp_Html,
		NewArray(
			NewKeyword("div#app.hero"),
			NewMap(NewKeyword("data-role"), NewSymbol("main")),
			NewArray(NewKeyword("span"), NewSymbol("Hello & <world>")),
			NewArray(NewKeyword("br")),
		),
	)

	want := `<div id="app" class="hero" data-role="main"><span>Hello &amp; &lt;world&gt;</span><br></div>`
	if !isType[*stringImpl](got) || got.StringValue() != want {
		t.Fatalf("unexpected burp html: %q", got.String())
	}
}

func TestBurpHtmlFlattensForLikeSequences(t *testing.T) {
	got := Call(
		GoBind_burp_Html,
		NewArray(
			NewKeyword("tr"),
			NewArray(NewKeyword("th"), NewString("Name")),
			NewArray(
				NewArray(NewKeyword("th"), NewString("Event 1")),
				NewArray(NewKeyword("th"), NewString("Event 2")),
			),
		),
	)
	want := `<tr><th>Name</th><th>Event 1</th><th>Event 2</th></tr>`
	if !isType[*stringImpl](got) || got.StringValue() != want {
		t.Fatalf("unexpected nested burp html: %q", got.String())
	}
}

func TestBurpHtmlWriterArityThroughStaticBind(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "burp.html")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create file: %v", err)
	}
	defer func() { _ = file.Close() }()

	got := Call(
		GoBind_burp_Html,
		NewFile(file),
		NewArray(NewKeyword("p"), NewString("streamed")),
	)
	if !isType[*stringImpl](got) || got.StringValue() != "" {
		t.Fatalf("writer arity return = %q, want empty string", got.String())
	}

	if err := file.Close(); err != nil {
		t.Fatalf("close file: %v", err)
	}
	bytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(bytes) != "<p>streamed</p>" {
		t.Fatalf("streamed output = %q, want %q", string(bytes), "<p>streamed</p>")
	}
}
