package search

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/webjson"

	"curiovault/internal/application"
)

// asked runs a search against a wiki that answers body, with what it was asked.
func asked(t *testing.T, words string, from int, body string) (application.Found, url.Values, error) {
	t.Helper()
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	found, err := New(srv.Client(), srv.URL).Find(t.Context(), words, from)
	return found, got, err
}

// The shape of a real answer, cut short: the pages out of order, one that lists meanings, one with
// no short description and one that says it has none.
const answered = `{"continue":{"gsroffset":50,"continue":"gsroffset||"},"query":{"searchinfo":{"totalhits":4324},"pages":[
{"pageid":2,"ns":0,"title":"Sundial (weapon)","index":2,"pageprops":{"wikibase-shortdesc":"Cold War weapon project"}},
{"pageid":1,"ns":0,"title":"Sundial","index":1,"pageprops":{"wikibase-shortdesc":"Device that tells the time of day"}},
{"pageid":3,"ns":0,"title":"Sundial (disambiguation)","index":3,"pageprops":{"disambiguation":""}},
{"pageid":4,"ns":0,"title":"Sundial cannon","index":4},
{"pageid":5,"ns":0,"title":"Sundial Bridge","index":5,"pageprops":{"wikibase-shortdesc":"None"}}]}}`

// FR-046, FR-047: the titles come in the search's own order with their short descriptions, those
// that only list meanings left out; where the next ones start is told.
func TestTheAnswerIsReadInItsOrder(t *testing.T) {
	t.Parallel()
	found, sent, err := asked(t, " sundial ", 0, answered)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range found.Entries {
		got = append(got, e.Topic.Title+": "+e.Short)
	}
	const want = "Sundial: Device that tells the time of day; Sundial (weapon): Cold War weapon project; Sundial cannon: ; Sundial Bridge: "
	if s := strings.Join(got, "; "); s != want {
		t.Errorf("found %q, want %q", s, want)
	}
	if found.Total != 4324 || found.Next != 50 {
		t.Errorf("%d in all, the next from %d", found.Total, found.Next)
	}
	if sent.Get("gsrsearch") != "sundial" || sent.Get("gsroffset") != "0" {
		t.Errorf("asked for %v", sent)
	}
	if again, _, _ := asked(t, "sundial", 50, answered); again.Next != 0 {
		t.Errorf("the same ones would be asked for again, from %d", again.Next)
	}
}

// FR-048 to FR-050: nothing found, a search too busy, another fault and no answer at all are each
// told apart; words that cannot be searched for are not sent.
func TestWhatIsNotAnAnswerIsToldApart(t *testing.T) {
	t.Parallel()
	if found, _, err := asked(t, "zzzqqq", 0, `{"batchcomplete":true,"query":{"searchinfo":{"totalhits":0}}}`); err != nil || found.Total != 0 || len(found.Entries) != 0 {
		t.Errorf("nothing found is %+v, %v", found, err)
	}
	for body, want := range map[string]error{
		`{"error":{"code":"cirrussearch-too-busy-error","info":"Search is currently too busy."}}`: application.ErrBusy,
		`{"error":{"code":"internal_api_error"}}`:                                                 ErrAnswer,
		`<html>`: webjson.ErrMalformed,
	} {
		if _, _, err := asked(t, "sundial", 0, body); !errors.Is(err, want) {
			t.Errorf("%s is told as %v", body, err)
		}
	}
	for _, words := range []string{"  ", strings.Repeat("a", 301)} {
		if _, sent, err := asked(t, words, 0, answered); !errors.Is(err, ErrWords) || sent != nil {
			t.Errorf("%q was sent as %v: %v", words, sent, err)
		}
	}
}
