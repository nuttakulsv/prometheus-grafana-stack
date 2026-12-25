package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// A failed charge has to show up as an error in the shop's own metric, because the SLO is built on it.
func TestFailureReachesMetric(t *testing.T) {
	payment := http.NewServeMux()
	handle(payment, "POST /charge", charge)
	payment.Handle("POST /chaos", http.NewCrossOriginProtection().Handler(http.HandlerFunc(chaos)))
	p := httptest.NewServer(payment)
	defer p.Close()
	t.Setenv("PAYMENT_URL", p.URL)
	mux := http.NewServeMux()
	handle(mux, "POST /checkout", checkout)
	s := httptest.NewServer(mux)
	defer s.Close()

	rec := httptest.NewRecorder()
	promhttp.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	if want := `_count{code="502",method="POST",route="POST /checkout"} 0`; !strings.Contains(rec.Body.String(), want) {
		t.Errorf("missing %s before the first failure", want)
	}

	post := func(url string) int {
		res, err := http.Post(url, "", strings.NewReader(""))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if got := post(s.URL + "/checkout"); got != 200 {
		t.Fatal(got)
	}
	if got := post(p.URL + "/chaos?errors=100"); got != 200 {
		t.Fatal(got)
	}
	if got := post(s.URL + "/checkout"); got != 502 {
		t.Fatal(got)
	}
	if got := post(p.URL + "/chaos?errors=-1"); got != 400 {
		t.Fatal(got)
	}
	rec = httptest.NewRecorder()
	promhttp.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	for _, want := range []string{`_count{code="200",method="POST",route="POST /checkout"} 1`, `_count{code="502",method="POST",route="POST /checkout"} 1`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
}
