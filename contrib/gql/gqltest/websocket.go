package gqltest

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/coder/websocket"
)

type HeaderFunc func(h *http.Header)

func WsConnect(url string, hfs ...HeaderFunc) *websocket.Conn {
	return WsConnectWithSubprocotol(url, "", hfs...)
}

func WsConnectWithSubprocotol(url, subprocotol string, hfs ...HeaderFunc) *websocket.Conn {
	h := make(http.Header)
	for _, hf := range hfs {
		hf(&h)
	}
	var subs []string
	if subprocotol != "" {
		subs = []string{subprocotol}
	}
	c, _, err := websocket.Dial(context.Background(), url, &websocket.DialOptions{
		HTTPHeader:   h,
		Subprotocols: subs,
	})
	if err != nil {
		panic(err)
	}
	return c
}

type OperationMessage struct {
	Payload json.RawMessage `json:"payload,omitempty"`
	ID      string          `json:"id,omitempty"`
	Type    string          `json:"type"`
}

const (
	ConnectionInitMsg      = "connection_init"      // Client -> Server
	ConnectionTerminateMsg = "connection_terminate" // Client -> Server
	StartMsg               = "start"                // Client -> Server
	StopMsg                = "stop"                 // Client -> Server
	ConnectionAckMsg       = "connection_ack"       // Server -> Client
	ConnectionErrorMsg     = "connection_error"     // Server -> Client
	DataMsg                = "data"                 // Server -> Client
	ErrorMsg               = "error"                // Server -> Client
	CompleteMsg            = "complete"             // Server -> Client
	ConnectionKeepAliveMsg = "ka"                   // Server -> Client
)

// copied out from websocket_graphql_transport_ws.go to keep these private

const (
	GraphqltransportwsSubprotocol = "graphql-transport-ws"

	GraphqltransportwsConnectionInitMsg = "connection_init"
	GraphqltransportwsConnectionAckMsg  = "connection_ack"
	GraphqltransportwsSubscribeMsg      = "subscribe"
	GraphqltransportwsNextMsg           = "next"
	GraphqltransportwsCompleteMsg       = "complete"
	GraphqltransportwsPingMsg           = "ping"
	GraphqltransportwsPongMsg           = "pong"
)

// ReadOp reads an operation message from the websocket connection
func ReadOp(conn *websocket.Conn) OperationMessage {
	msg, err := ReadOpCtx(context.Background(), conn)
	if err != nil {
		panic(err)
	}
	return msg
}

// ReadOpCtx reads an operation message from the websocket connection,
// returning the error instead of panicking; the connection becomes
// unusable after ctx cancellation or any read error.
func ReadOpCtx(ctx context.Context, conn *websocket.Conn) (OperationMessage, error) {
	_, data, err := conn.Read(ctx)
	if err != nil {
		return OperationMessage{}, err
	}
	var msg OperationMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return OperationMessage{}, err
	}
	return msg, nil
}

// WriteOp writes an operation message to the websocket connection
func WriteOp(conn *websocket.Conn, msg OperationMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return conn.Write(context.Background(), websocket.MessageText, data)
}
