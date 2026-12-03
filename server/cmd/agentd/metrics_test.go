package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nickstrad/mansio/server/internal/front"
	"github.com/nickstrad/mansio/server/internal/front/fronttest"
	"github.com/nickstrad/mansio/server/internal/metrics"
)

// sample returns the value of the series whose line starts with series (name plus its exact label set).
func sample(t *testing.T, text, series string) float64 {
	t.Helper()
	m := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(series) + ` (\S+)$`).FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no series %s in:\n%s", series, text)
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func scrape(t *testing.T, reg *metrics.Registry) string {
	t.Helper()
	var b strings.Builder
	if err := reg.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// A scripted fault sequence against a running agent, then one scrape of /metrics on the lifecycle listener
// shows every per-integration-point counter (outcomes, latency, in flight, breakers) for the front, admission
// and actors.
func TestMetricCatalogAfterFaultScript(t *testing.T) {
	cfg := fixture(t, []string{"db-1"}, `,"health_listen":"127.0.0.1:0","ready_interval":"50ms","ready_timeout":"30ms","statement_timeout":"5s"`)
	os.WriteFile(filepath.Join(filepath.Dir(cfg), "dbs", "db-bad.db"), []byte(strings.Repeat("not a database ", 512)), 0o644)
	addrFile := filepath.Join(t.TempDir(), "addr")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stderr syncBuf
	done := make(chan int)
	go func() { done <- realMain(ctx, []string{"-config", cfg, "-addr-file", addrFile}, &stderr) }()
	addr := waitAddr(t, addrFile, done)
	life := lifecycleAddr(t, addrFile)
	waitReady(t, life)

	send := func(db string, epoch uint64, sql string, timeoutMS string, auth bool) {
		b, _ := json.Marshal(map[string]any{"db": db, "kind": "read", "sql": sql})
		req, _ := http.NewRequest(http.MethodPost, "http://"+addr+front.QueryPath, bytes.NewReader(b))
		if auth {
			c := iss.Claims(db, "vm-1", time.Now(), time.Minute)
			c.Epoch = epoch
			req.Header.Set("Authorization", "Bearer "+iss.Mint(t, c))
		}
		if timeoutMS != "" {
			req.Header.Set(front.TimeoutHeader, timeoutMS)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, res.Body)
		res.Body.Close()
	}
	send("db-1", 1, fronttest.ScanSQL, "", true)   // ok
	send("db-1", 1, fronttest.ScanSQL, "", true)   // ok
	send("db-1", 2, fronttest.ScanSQL, "", true)   // wrong_owner: app_error
	send("db-1", 1, fronttest.BadSQL, "", true)    // bad_request: app_error
	send("db-1", 1, fronttest.ScanSQL, "", false)  // ticket_invalid: app_error
	send("db-bad", 1, fronttest.ScanSQL, "", true) // unavailable (not open): refused
	send("db-1", 1, fronttest.SlowSQL, "50", true) // expired: timeout
	res, err := http.Get("http://" + life + metricsPath)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	text := string(body)
	if !strings.HasPrefix(res.Header.Get("Content-Type"), "text/plain; version=0.0.4") {
		t.Fatalf("content type %q", res.Header.Get("Content-Type"))
	}
	for series, want := range map[string]float64{
		`mansio_requests_total{point="front",class="ok",code="ok"}`:                    2,
		`mansio_requests_total{point="front",class="app_error",code="wrong_owner"}`:    1,
		`mansio_requests_total{point="front",class="app_error",code="bad_request"}`:    1,
		`mansio_requests_total{point="front",class="app_error",code="ticket_invalid"}`: 1,
		`mansio_requests_total{point="front",class="refused",code="unavailable"}`:      1,
		`mansio_requests_total{point="front",class="app_error",code="stmt_timeout"}`:   1,
		`mansio_requests_total{point="front",class="timeout",code="expired"}`:          0, // counted: TestServerStatsCountEveryAnswer
		`mansio_requests_total{point="front",class="ambiguous",code="expired"}`:        0,
		`mansio_requests_total{point="front",class="5xx",code="internal"}`:             0,
		`mansio_request_latency_seconds_count{point="front"}`:                          7,
		`mansio_in_flight{point="front"}`:                                              0,
		`mansio_startup_pending`:                                                       1, // db-bad
		`mansio_ready`:                                                                 1,
		`mansio_admission_shed_total`:                                                  0,
		// Per-queue capacity, refusals and waits; db-1's mailbox is the default 256.
		`mansio_queue_capacity{queue="mailbox"}`:                       256,
		`mansio_queue_capacity{queue="read"}`:                          256,
		`mansio_queue_rejected_total{queue="admission",reason="full"}`: 0,
		`mansio_queue_rejected_total{queue="mailbox",reason="full"}`:   0,
		`mansio_queue_rejected_total{queue="read",reason="full"}`:      0,
	} {
		if got := sample(t, text, series); got != want {
			t.Errorf("%s = %v, want %v", series, got, want)
		}
	}
	for _, series := range []string{`mansio_in_flight_high_water{point="front"}`, `mansio_admission{stat="in_flight_high_water"}`,
		`mansio_actors`, `mansio_startup_pending_age_seconds`, `mansio_queue_capacity{queue="admission"}`,
		`mansio_queue_wait_seconds_count{queue="admission"}`, `mansio_queue_wait_seconds_count{queue="mailbox"}`} {
		if sample(t, text, series) < 1e-9 {
			t.Errorf("%s is 0", series)
		}
	}
	for _, series := range []string{`mansio_actor_queue_depth{stat="p99"}`, `mansio_admission{stat="queued"}`, `mansio_admission_drain_per_second`,
		`mansio_request_latency_seconds_bucket{point="front",le="+Inf"}`} {
		sample(t, text, series)
	}
	cancel()
	<-done
}

func TestOverloadIsVisiblePerQueue(t *testing.T) {
	cfg := fixture(t, []string{"db-1"}, `,"health_listen":"127.0.0.1:0","statement_timeout":"200ms",`+
		`"admission":{"db_in_flight":1,"db_queue":2,"tenant_in_flight":1}`)
	addrFile := filepath.Join(t.TempDir(), "addr")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stderr syncBuf
	done := make(chan int)
	go func() { done <- realMain(ctx, []string{"-config", cfg, "-addr-file", addrFile}, &stderr) }()
	addr := waitAddr(t, addrFile, done)
	life := lifecycleAddr(t, addrFile)
	waitReady(t, life)

	const burst = 12
	codes := make(chan int, burst)
	for range burst {
		go func() {
			b, _ := json.Marshal(map[string]any{"db": "db-1", "kind": "read", "sql": fronttest.SlowSQL})
			req, _ := http.NewRequest(http.MethodPost, "http://"+addr+front.QueryPath, bytes.NewReader(b))
			req.Header.Set("Authorization", "Bearer "+iss.Mint(t, iss.Claims("db-1", "vm-1", time.Now(), time.Minute)))
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				codes <- 0
				return
			}
			io.Copy(io.Discard, res.Body)
			res.Body.Close()
			codes <- res.StatusCode
		}()
	}
	var shed int
	for range burst {
		if <-codes == http.StatusServiceUnavailable {
			shed++
		}
	}
	res, err := http.Get("http://" + life + metricsPath)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	text := string(body)
	if shed < burst-3 {
		t.Fatalf("%d of %d shed; at most 3 fit the database's slot and queue", shed, burst)
	}
	if got := sample(t, text, `mansio_queue_rejected_total{queue="admission",reason="full"}`); got != float64(shed) {
		t.Errorf("admission refusals %v, want the %d shed answers", got, shed)
	}
	// The two that queued behind a 200 ms statement waited: the histogram's sum shows it, its count every
	// admitted request.
	if sum := sample(t, text, `mansio_queue_wait_seconds_sum{queue="admission"}`); sum < 0.1 {
		t.Errorf("admission wait sum %v s, want the queued requests' wait (>= 0.1 s)", sum)
	}
	if n := sample(t, text, `mansio_queue_wait_seconds_count{queue="admission"}`); n < burst-float64(shed) {
		t.Errorf("admission wait count %v, want at least the %d admitted", n, burst-shed)
	}
	if capacity := sample(t, text, `mansio_queue_capacity{queue="admission"}`); capacity <= 0 {
		t.Errorf("admission capacity %v", capacity)
	}
	cancel()
	<-done
}
