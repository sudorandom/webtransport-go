package webtransport_test

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"testing"

	"github.com/quic-go/webtransport-go"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"

	"github.com/stretchr/testify/require"
)

func TestMinimal(t *testing.T) {
	s := &webtransport.Server{
		H3: http3.Server{
			TLSConfig:          webtransport.TLSConf,
			QUICConfig:         &quic.Config{EnableDatagrams: true},
			AdditionalSettings: map[uint64]uint64{webtransport.SettingsWtMaxSessions: 1},
		},
	}
	defer s.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/webtransport", func(w http.ResponseWriter, r *http.Request) {
		conn, err := s.Upgrade(w, r)
		if err != nil {
			t.Logf("upgrading failed: %s", err)
			w.WriteHeader(404)
			return
		}
		conn.CloseWithError(0, "")
	})
	s.H3.Handler = mux

	addr, closeServer := runServer(t, s)
	defer closeServer()

	d := webtransport.Dialer{
		TLSClientConfig:    &tls.Config{RootCAs: webtransport.CertPool},
		QUICConfig:         &quic.Config{EnableDatagrams: true},
		AdditionalSettings: map[uint64]uint64{webtransport.SettingsWtMaxSessions: 1},
		T:                  t,
	}
	defer d.Close()

	url := fmt.Sprintf("https://localhost:%d/webtransport", addr.Port)
	rsp, _, err := d.Dial(context.Background(), url, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rsp.StatusCode)
}