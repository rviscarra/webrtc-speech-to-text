package session

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rviscarra/webrtc-speech-to-text/internal/rtc"
)

type testService struct {
	peer *testPeer
	err  error
}

func (s testService) CreatePeerConnection() (rtc.PeerConnection, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.peer, nil
}

type testPeer struct {
	closed bool
	err    error
}

func (p testPeer) ProcessOffer(offer string) (string, error) {
	return "answer", p.err
}

func (p *testPeer) Close() error {
	p.closed = true
	return nil
}

func TestSessionHandler(t *testing.T) {
	for _, tc := range []struct {
		name    string
		service testService
		status  int
		body    string
	}{
		{"offer failed", testService{peer: &testPeer{err: errors.New("invalid offer")}}, http.StatusInternalServerError, ""},
		{"create failed", testService{err: errors.New("cannot create peer")}, http.StatusInternalServerError, ""},
		{"success", testService{peer: &testPeer{}}, http.StatusOK, `{"answer":"answer"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"offer":"offer"}`))
			rec := httptest.NewRecorder()
			MakeHandler(tc.service).ServeHTTP(rec, req)
			if peer := tc.service.peer; peer != nil && peer.closed != (tc.status != http.StatusOK) {
				t.Errorf("peer closed = %v for status %d", peer.closed, tc.status)
			}
			if rec.Code != tc.status || rec.Body.String() != tc.body {
				t.Errorf("got (%d, %q), want (%d, %q)", rec.Code, rec.Body.String(), tc.status, tc.body)
			}
		})
	}
}
