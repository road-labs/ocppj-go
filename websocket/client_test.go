package websocket_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	gorillaws "github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/road-labs/ocppj-go/websocket"
	"github.com/road-labs/ocppj-go/websocket/clientopt"
)

func TestOpen_Subprotocol(t *testing.T) {
	tests := []struct {
		name           string
		offered        []string
		selected       string
		wantErr        string
		wantNegotiated string
	}{
		{
			name:           "accepts a subprotocol that was offered",
			offered:        []string{"ocpp2.0.1", "ocpp1.6"},
			selected:       "ocpp1.6",
			wantNegotiated: "ocpp1.6",
		},
		{
			name:     "rejects a subprotocol that was not offered",
			offered:  []string{"ocpp1.6"},
			selected: "ocpp2.0.1",
			wantErr:  `server selected unexpected subprotocol "ocpp2.0.1"`,
		},
		{
			name:     "rejects a server that selects no subprotocol",
			offered:  []string{"ocpp1.6"},
			selected: "",
			wantErr:  "server did not select a subprotocol",
		},
		{
			name:           "accepts no subprotocol when none were offered",
			offered:        nil,
			selected:       "",
			wantNegotiated: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := newSubprotocolServer(t, tt.selected)

			client, err := websocket.Open(context.Background(), url, clientopt.WithSubprotocols(tt.offered))

			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				assert.Nil(t, client)
				return
			}
			require.NoError(t, err)
			t.Cleanup(func() { _ = client.Close() })
			assert.Equal(t, tt.wantNegotiated, client.Subprotocol())
		})
	}
}

// newSubprotocolServer starts a websocket server that responds with the given subprotocol, regardless of what the
// client offered. An empty subprotocol results in the Sec-WebSocket-Protocol header being omitted.
func newSubprotocolServer(t *testing.T, subprotocol string) string {
	t.Helper()

	upgrader := gorillaws.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var header http.Header
		if subprotocol != "" {
			header = http.Header{"Sec-Websocket-Protocol": []string{subprotocol}}
		}
		conn, err := upgrader.Upgrade(w, r, header)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}))
	t.Cleanup(srv.Close)

	return "ws" + strings.TrimPrefix(srv.URL, "http")
}
