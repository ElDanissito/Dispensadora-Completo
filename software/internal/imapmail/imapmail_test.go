package imapmail

import (
	"errors"
	"reflect"
	"testing"

	"github.com/emersion/go-imap/v2"
)

// fakeFetcher responde por remitente y registra a quiénes se les preguntó.
type fakeFetcher struct {
	byFrom map[string][]RawMessage
	errOn  string
	asked  []string
}

func (f *fakeFetcher) FetchUnseenFrom(from string) ([]RawMessage, error) {
	f.asked = append(f.asked, from)
	if from == f.errOn {
		return nil, errors.New("boom")
	}
	return f.byFrom[from], nil
}

func uids(msgs []RawMessage) []imap.UID {
	var out []imap.UID
	for _, m := range msgs {
		out = append(out, m.UID)
	}
	return out
}

func TestFetchUnseenFromAny_BuscaEnTodosLosRemitentes(t *testing.T) {
	f := &fakeFetcher{byFrom: map[string][]RawMessage{
		"nuevo@ayn.test": {{UID: 7}},
		"viejo@an.test":  {{UID: 3}, {UID: 4}},
	}}
	got, err := FetchUnseenFromAny(f, []string{"nuevo@ayn.test", "viejo@an.test"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"nuevo@ayn.test", "viejo@an.test"}; !reflect.DeepEqual(f.asked, want) {
		t.Errorf("remitentes consultados = %v, quería %v", f.asked, want)
	}
	if want := []imap.UID{7, 3, 4}; !reflect.DeepEqual(uids(got), want) {
		t.Errorf("UIDs = %v, quería %v", uids(got), want)
	}
}

func TestFetchUnseenFromAny_SoloElSegundoTieneCorreo(t *testing.T) {
	// El bug original: solo se consultaba el primer remitente de la allowlist.
	f := &fakeFetcher{byFrom: map[string][]RawMessage{"viejo@an.test": {{UID: 9}}}}
	got, err := FetchUnseenFromAny(f, []string{"nuevo@ayn.test", "viejo@an.test"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []imap.UID{9}; !reflect.DeepEqual(uids(got), want) {
		t.Errorf("UIDs = %v, quería %v", uids(got), want)
	}
}

func TestFetchUnseenFromAny_DeduplicaPorUID(t *testing.T) {
	f := &fakeFetcher{byFrom: map[string][]RawMessage{
		"a@x.test": {{UID: 1}, {UID: 2}},
		"b@x.test": {{UID: 2}, {UID: 5}},
	}}
	got, err := FetchUnseenFromAny(f, []string{"a@x.test", "b@x.test"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []imap.UID{1, 2, 5}; !reflect.DeepEqual(uids(got), want) {
		t.Errorf("UIDs = %v, quería %v", uids(got), want)
	}
}

func TestFetchUnseenFromAny_ErrorNoDejaResultadosParciales(t *testing.T) {
	f := &fakeFetcher{
		byFrom: map[string][]RawMessage{"a@x.test": {{UID: 1}}},
		errOn:  "b@x.test",
	}
	got, err := FetchUnseenFromAny(f, []string{"a@x.test", "b@x.test"})
	if err == nil {
		t.Fatal("esperaba error")
	}
	if got != nil {
		t.Errorf("no debe devolver resultados parciales, devolvió %v", uids(got))
	}
}

func TestFetchUnseenFromAny_SinRemitentes(t *testing.T) {
	got, err := FetchUnseenFromAny(&fakeFetcher{}, nil)
	if err != nil || len(got) != 0 {
		t.Errorf("got=%v err=%v, quería vacío sin error", got, err)
	}
}
