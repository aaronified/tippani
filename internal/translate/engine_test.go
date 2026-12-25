package translate

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestMain lets this test binary stand in for `libretranslate`: when TRANSLATE_STUB is set it serves the two routes the
// engine is asked for and records how it was started. Nothing else in the package knows it is here.
func TestMain(m *testing.M) {
	if os.Getenv("TRANSLATE_STUB") != "" {
		stubMain()
		return
	}
	os.Exit(m.Run())
}

func stubMain() {
	fs := flag.NewFlagSet("stub", flag.ExitOnError)
	port := fs.Int("port", 0, "")
	host := fs.String("host", "", "")
	only := fs.String("load-only", "", "")
	fs.Bool("disable-web-ui", false, "")
	fs.Bool("disable-files-translation", false, "")
	update := fs.Bool("update-models", false, "")
	_ = fs.Parse(os.Args[1:])
	if f := os.Getenv("STUB_LOG"); f != "" {
		line := fmt.Sprintf("start %d only=%s update=%v xdg=%s\n", time.Now().UnixNano(), *only, *update, os.Getenv("XDG_DATA_HOME"))
		fh, _ := os.OpenFile(f, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		_, _ = fh.WriteString(line)
		_ = fh.Close()
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /languages", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("[]")) })
	mux.HandleFunc("POST /translate", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Q, Source, Target string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		if d := os.Getenv("STUB_DELAY"); d != "" {
			dur, _ := time.ParseDuration(d)
			time.Sleep(dur)
		}
		if in.Target == "xx" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"xx is not supported"}`))
			return
		}
		_, _ = w.Write([]byte(fmt.Sprintf(`{"translatedText":%q}`, "["+in.Source+">"+in.Target+"] "+in.Q)))
	})
	_ = http.ListenAndServe(net.JoinHostPort(*host, fmt.Sprint(*port)), mux)
}

func newEngine(t *testing.T, offline bool) (*Engine, string) {
	t.Helper()
	t.Setenv("TRANSLATE_STUB", "1")
	log := t.TempDir() + "/log"
	t.Setenv("STUB_LOG", log)
	e := New(os.Args[0], t.TempDir(), func() bool { return offline })
	e.Ready = 20 * time.Second
	return e, log
}

func starts(t *testing.T, log string) []string {
	t.Helper()
	b, _ := os.ReadFile(log)
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func TestTranslatesAndTheEngineIsGoneAfterwards(t *testing.T) {
	e, log := newEngine(t, false)
	got, err := e.Translate(context.Background(), "bn", "en", "অতি সন্ন্যাসীতে গাজন নষ্ট")
	if err != nil {
		t.Fatal(err)
	}
	if got != "[bn>en] অতি সন্ন্যাসীতে গাজন নষ্ট" {
		t.Fatalf("got %q", got)
	}
	if n := len(starts(t, log)); n != 1 {
		t.Fatalf("engine started %d times for one request", n)
	}
	// nothing is left running: a second request starts a second engine, not a reused one
	if _, err := e.Translate(context.Background(), "bn", "en", "again"); err != nil {
		t.Fatal(err)
	}
	if n := len(starts(t, log)); n != 2 {
		t.Fatalf("a request reused a running engine (%d starts)", n)
	}
}

func TestOnlyThePairIsLoaded_AndEnglishWhenItIsTheBridge(t *testing.T) {
	e, log := newEngine(t, false)
	if _, err := e.Translate(context.Background(), "bn", "en", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Translate(context.Background(), "bn", "hi", "x"); err != nil {
		t.Fatal(err)
	}
	l := starts(t, log)
	if !strings.Contains(l[0], "only=bn,en ") {
		t.Fatalf("bn to en loaded %q", l[0])
	}
	if !strings.Contains(l[1], "only=bn,hi,en ") {
		t.Fatalf("bn to hi loaded %q (English bridges a pair with no direct model)", l[1])
	}
}

func TestModelsAreFetchedTheFirstTimeAPairIsMetAndNotAgain(t *testing.T) {
	e, log := newEngine(t, false)
	for i := 0; i < 2; i++ {
		if _, err := e.Translate(context.Background(), "bn", "en", "x"); err != nil {
			t.Fatal(err)
		}
	}
	l := starts(t, log)
	if !strings.Contains(l[0], "update=true") || !strings.Contains(l[1], "update=false") {
		t.Fatalf("fetch flags: %q then %q", l[0], l[1])
	}
	// a different pair is a first meeting
	if _, err := e.Translate(context.Background(), "hi", "en", "x"); err != nil {
		t.Fatal(err)
	}
	if l = starts(t, log); !strings.Contains(l[2], "update=true") {
		t.Fatalf("a new pair was not fetched: %q", l[2])
	}
}

func TestOfflineNeverAsksForADownload(t *testing.T) {
	e, log := newEngine(t, true)
	if _, err := e.Translate(context.Background(), "bn", "en", "x"); err != nil {
		t.Fatal(err)
	}
	if l := starts(t, log); strings.Contains(l[0], "update=true") {
		t.Fatalf("offline server asked the engine to download: %q", l[0])
	}
}

func TestModelsLiveInTheServersOwnFolder(t *testing.T) {
	e, log := newEngine(t, false)
	if _, err := e.Translate(context.Background(), "bn", "en", "x"); err != nil {
		t.Fatal(err)
	}
	if l := starts(t, log); !strings.Contains(l[0], "xdg="+e.Dir) {
		t.Fatalf("models would land outside the data folder: %q", l[0])
	}
}

func TestOneAtATime(t *testing.T) {
	e, log := newEngine(t, false)
	t.Setenv("STUB_DELAY", "400ms")
	var mu sync.Mutex
	var done []time.Time
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.Translate(context.Background(), "bn", "en", "x"); err != nil {
				t.Error(err)
			}
			mu.Lock()
			done = append(done, time.Now())
			mu.Unlock()
		}()
	}
	wg.Wait()
	l := starts(t, log)
	if len(l) != 2 {
		t.Fatalf("%d engines for two requests", len(l))
	}
	var second int64
	fmt.Sscanf(strings.Fields(l[1])[1], "%d", &second)
	first := done[0]
	if done[1].Before(first) {
		first = done[1]
	}
	if second < first.Add(-5*time.Millisecond).UnixNano() {
		t.Fatalf("the second engine started before the first request finished: two were loaded at once")
	}
}

func TestAQueueThatIsFullSaysBusy(t *testing.T) {
	e, _ := newEngine(t, false)
	t.Setenv("STUB_DELAY", "1500ms")
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 1+maxWaiting; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.Translate(context.Background(), "bn", "en", "x")
			errs <- err
		}()
	}
	time.Sleep(300 * time.Millisecond)
	if _, err := e.Translate(context.Background(), "bn", "en", "x"); !errors.Is(err, ErrBusy) {
		t.Fatalf("a full queue answered %v", err)
	}
	wg.Wait()
}

func TestAWaitingRequestLeavesWhenItsCallerDoes(t *testing.T) {
	e, _ := newEngine(t, false)
	t.Setenv("STUB_DELAY", "800ms")
	// The first request is never waited for, and a test binary that exits first leaves its engine running. A request
	// made here gets its turn only once that engine has been stopped.
	t.Cleanup(func() { _, _ = e.Translate(context.Background(), "bn", "en", "z") })
	go func() { _, _ = e.Translate(context.Background(), "bn", "en", "x") }()
	time.Sleep(200 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := e.Translate(ctx, "bn", "en", "y"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
}

func TestPairWithNoModelIsUnsupported(t *testing.T) {
	e, _ := newEngine(t, false)
	if _, err := e.Translate(context.Background(), "bn", "xx", "x"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("got %v", err)
	}
}

func TestRefusals(t *testing.T) {
	none := New("", t.TempDir(), nil)
	if _, err := none.Translate(context.Background(), "bn", "en", "x"); !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("no engine: %v", err)
	}
	e, log := newEngine(t, false)
	for name, c := range map[string][3]string{
		"same language": {"en", "en", "x"},
		"empty":         {"bn", "en", "  "},
		"not a code":    {"bengali!", "en", "x"},
	} {
		if _, err := e.Translate(context.Background(), c[0], c[1], c[2]); !errors.Is(err, ErrBadRequest) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, err := e.Translate(context.Background(), "bn", "en", strings.Repeat("a", MaxText+1)); !errors.Is(err, ErrTooLong) {
		t.Fatalf("too long: %v", err)
	}
	if n := len(starts(t, log)); n != 0 {
		t.Fatalf("a refused request still started the engine (%d)", n)
	}
}

func TestCodesLoseTheirRegion(t *testing.T) {
	for in, want := range map[string]string{"pt-BR": "pt", "BN": "bn", " hi ": "hi", "zh_CN": "zh"} {
		if got, ok := Code(in); !ok || got != want {
			t.Fatalf("%q gave %q %v", in, got, ok)
		}
	}
}
