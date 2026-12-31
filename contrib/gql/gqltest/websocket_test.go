package gqltest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWsConnectRoundTrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "gqltest-token", r.Header.Get("Authorization"))
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close(websocket.StatusInternalError, "")
		mt, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		if err := conn.Write(r.Context(), mt, data); err != nil {
			return
		}
		conn.Close(websocket.StatusNormalClosure, "")
	}))
	defer srv.Close()

	c := WsConnect(srv.URL, func(h *http.Header) {
		h.Set("Authorization", "gqltest-token")
	})

	require.NoError(t, WriteOp(c, OperationMessage{Type: ConnectionInitMsg}))

	msg := ReadOp(c)
	assert.Equal(t, ConnectionInitMsg, msg.Type)

	// writing to a closed connection must surface an error rather than panic
	c.Close(websocket.StatusNormalClosure, "")
	assert.Error(t, WriteOp(c, OperationMessage{Type: ConnectionInitMsg}))
}

func TestWsConnectWithSubprocotol(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, GraphqltransportwsSubprotocol, r.Header.Get("Sec-WebSocket-Protocol"))
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			Subprotocols: []string{GraphqltransportwsSubprotocol},
		})
		if err != nil {
			return
		}
		defer conn.Close(websocket.StatusInternalError, "")
		mt, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		if err := conn.Write(r.Context(), mt, data); err != nil {
			return
		}
		conn.Close(websocket.StatusNormalClosure, "")
	}))
	defer srv.Close()

	c := WsConnectWithSubprocotol(srv.URL, GraphqltransportwsSubprotocol)

	require.NoError(t, WriteOp(c, OperationMessage{Type: GraphqltransportwsConnectionInitMsg}))

	msg := ReadOp(c)
	assert.Equal(t, GraphqltransportwsConnectionInitMsg, msg.Type)

	c.Close(websocket.StatusNormalClosure, "")
}

func TestReadOpCtxTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close(websocket.StatusInternalError, "")
		// hold the connection open without writing anything
		_, _, _ = conn.Read(r.Context())
	}))
	defer srv.Close()

	c := WsConnect(srv.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()
	_, err := ReadOpCtx(ctx, c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "deadline exceeded")

	c.Close(websocket.StatusNormalClosure, "")
}
