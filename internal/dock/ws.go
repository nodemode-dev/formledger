package dock

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

const (
	wsGUID      = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	wsMaxFrame  = 1 << 20
	wsWriteWait = 10 * time.Second
	opCont      = 0x0
	opText      = 0x1
	opBinary    = 0x2
	opClose     = 0x8
	opPing      = 0x9
	opPong      = 0xA
)

var errWSClosed = errors.New("dock: websocket closed")

type wsConn struct {
	c    net.Conn
	br   *bufio.Reader
	mu   sync.Mutex
	once sync.Once
}

func headerHas(h http.Header, name, token string) bool {
	for _, v := range h.Values(name) {
		for _, part := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}

func upgradeCheck(r *http.Request) error {
	if !headerHas(r.Header, "Connection", "upgrade") || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return httpx.Fail(http.StatusBadRequest, "not_websocket", "this address takes a WebSocket")
	}
	if r.Header.Get("Sec-WebSocket-Version") != "13" {
		return httpx.Fail(http.StatusUpgradeRequired, "websocket_version", "WebSocket version 13 is required")
	}
	if k, err := base64.StdEncoding.DecodeString(r.Header.Get("Sec-WebSocket-Key")); err != nil || len(k) != 16 {
		return httpx.Fail(http.StatusBadRequest, "websocket_key", "the WebSocket key is missing or malformed")
	}
	return nil
}

func upgrade(w http.ResponseWriter, r *http.Request) (*wsConn, error) {
	conn, brw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + wsGUID))
	_ = conn.SetDeadline(time.Time{})
	_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
	_, err = brw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + base64.StdEncoding.EncodeToString(sum[:]) + "\r\n\r\n")
	if err == nil {
		err = brw.Flush()
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	_ = conn.SetWriteDeadline(time.Time{})
	return &wsConn{c: conn, br: brw.Reader}, nil
}

func (c *wsConn) write(op byte, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	head := make([]byte, 2, 10)
	head[0] = 0x80 | op
	switch n := len(payload); {
	case n < 126:
		head[1] = byte(n)
	case n <= 0xFFFF:
		head[1] = 126
		head = binary.BigEndian.AppendUint16(head, uint16(n))
	default:
		head[1] = 127
		head = binary.BigEndian.AppendUint64(head, uint64(n))
	}
	_ = c.c.SetWriteDeadline(time.Now().Add(wsWriteWait))
	if _, err := c.c.Write(append(head, payload...)); err != nil {
		c.close()
		return err
	}
	return nil
}

func (c *wsConn) read() (byte, []byte, error) {
	var msg []byte
	var msgOp byte
	for {
		var h [2]byte
		if _, err := io.ReadFull(c.br, h[:]); err != nil {
			return 0, nil, err
		}
		fin, op, masked, n := h[0]&0x80 != 0, h[0]&0x0F, h[1]&0x80 != 0, uint64(h[1]&0x7F)
		if !masked {
			return 0, nil, errWSClosed
		}
		switch n {
		case 126:
			var b [2]byte
			if _, err := io.ReadFull(c.br, b[:]); err != nil {
				return 0, nil, err
			}
			n = uint64(binary.BigEndian.Uint16(b[:]))
		case 127:
			var b [8]byte
			if _, err := io.ReadFull(c.br, b[:]); err != nil {
				return 0, nil, err
			}
			n = binary.BigEndian.Uint64(b[:])
		}
		if n > wsMaxFrame || uint64(len(msg))+n > wsMaxFrame {
			return 0, nil, errWSClosed
		}
		var mask [4]byte
		if _, err := io.ReadFull(c.br, mask[:]); err != nil {
			return 0, nil, err
		}
		payload := make([]byte, n)
		if _, err := io.ReadFull(c.br, payload); err != nil {
			return 0, nil, err
		}
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
		switch op {
		case opClose:
			_ = c.write(opClose, payload[:min(2, len(payload))])
			return 0, nil, errWSClosed
		case opPing:
			if err := c.write(opPong, payload); err != nil {
				return 0, nil, err
			}
		case opPong:
		case opCont:
			if msg == nil {
				return 0, nil, errWSClosed
			}
			msg = append(msg, payload...)
			if fin {
				return msgOp, msg, nil
			}
		case opText, opBinary:
			if fin {
				return op, payload, nil
			}
			msgOp, msg = op, payload
		default:
			return 0, nil, errWSClosed
		}
	}
}

func (c *wsConn) close() {
	c.once.Do(func() { c.c.Close() })
}

func (c *wsConn) shut() {
	_ = c.write(opClose, []byte{0x03, 0xE8})
	c.close()
}
