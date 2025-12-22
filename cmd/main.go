package main

import (
	"bufio"
	"chess/cmd/storage"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
)

const (
	wsGuid      = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	opCodeMask  = 0x0F
	finBitMask  = 0x80
	maskBitMask = 0x80
	payloadMask = 0x7F
)

type WsHandler struct {
	db *storage.BTree
}

func (h WsHandler) performWsHandshake(writer http.ResponseWriter, request *http.Request) error {
	upgrade := request.Header.Get("Upgrade")
	connection := strings.ToLower(request.Header.Get("Connection"))
	wsClientKey := request.Header.Get("Sec-WebSocket-Key")

	if upgrade != "websocket" || !strings.Contains(connection, "upgrade") || wsClientKey == "" {
		writer.WriteHeader(http.StatusBadRequest)
		return errors.New("failed to performWsHandshake")
	}

	sha1Hash := sha1.Sum([]byte(wsClientKey + wsGuid))
	wsAcceptKey := base64.StdEncoding.EncodeToString(sha1Hash[:])

	// server handshake to upgrade to websockets
	writer.Header().Add("Upgrade", "websocket")
	writer.Header().Add("Connection", "Upgrade")
	writer.Header().Add("Sec-WebSocket-Accept", wsAcceptKey)
	writer.WriteHeader(http.StatusSwitchingProtocols)

	return nil
}

func (h WsHandler) parseFrame(buf *bufio.Reader) ([]byte, error) {
	// parse the firstByte
	firstByte, err := buf.ReadByte()
	if err != nil {
		return nil, err
	}

	fin := (finBitMask & firstByte) != 0
	opcode := opCodeMask & firstByte

	fmt.Printf("PACKET: fin: %v | opcode: %d\n", fin, opcode)

	secondByte, err := buf.ReadByte()
	if err != nil {
		return nil, err
	}

	hasMask := (maskBitMask & secondByte) != 0
	if !hasMask {
		return nil, errors.New("the client message should always be masked")
	}

	payloadLen := uint64(payloadMask & secondByte)
	if payloadLen > 125 {
		if payloadLen == 126 {
			payloadBytes := [2]byte{}
			io.ReadFull(buf, payloadBytes[:])
			payloadLen = uint64(binary.BigEndian.Uint16(payloadBytes[:]))
		} else {
			payloadBytes := [8]byte{}
			io.ReadFull(buf, payloadBytes[:])
			payloadLen = uint64(binary.BigEndian.Uint64(payloadBytes[:]))
		}
	}

	maskKey := [4]byte{}
	io.ReadFull(buf, maskKey[:])

	payload := make([]byte, payloadLen)
	io.ReadFull(buf, payload)
	for i := range payload {
		payload[i] = payload[i] ^ maskKey[i%4]
	}

	return payload, nil
}

func (h WsHandler) writeFrame(buf *bufio.Writer, payload []byte) {
	header := [2]byte{}

	const (
		fin    = 0x80
		opcode = 0x01
	)

	header[0] = byte(fin | opcode)

	var extendedHeader []byte
	payloadLen := len(payload)
	if payloadLen > 125 {
		if payloadLen <= math.MaxUint16 {
			header[1] = 126
			extendedHeader = make([]byte, 2)
			binary.BigEndian.PutUint16(extendedHeader, uint16(payloadLen))
		} else {
			header[1] = 127
			extendedHeader = make([]byte, 8)
			binary.BigEndian.PutUint64(extendedHeader, uint64(payloadLen))
		}
	} else {
		extendedHeader = make([]byte, 0)
		header[1] = byte(payloadLen)
	}

	buf.Write(header[:])
	buf.Write(extendedHeader[:])
	buf.Write(payload[:])

	buf.Flush()
}

func (h WsHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.RequestURI != "/ws" {
		writer.WriteHeader(http.StatusNotFound)
		return
	}

	err := h.performWsHandshake(writer, request)
	if err != nil {
		return
	}

	hijacker, ok := writer.(http.Hijacker)
	if !ok {
		http.Error(writer, "hijacking not supported", http.StatusInternalServerError)
		return
	}

	conn, buf, err := hijacker.Hijack()
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	for {
		payload, err := h.parseFrame(buf.Reader)
		if err != nil {
			fmt.Println("failed to read frame:", err.Error())
			return
		}

		command := strings.Split(string(payload), " ")

		if len(command) < 2 || len(command) > 3 {
			fmt.Println("invalid command")
			return
		}

		answer := ""

		switch command[0] {
		case "GET":
			key, _ := strconv.Atoi(command[1])
			val, _ := h.db.Get(uint32(key))
			answer = strconv.Itoa(int(val))
		case "SET":
			key, _ := strconv.Atoi(command[1])
			val, _ := strconv.Atoi(command[2])
			h.db.Set(uint32(key), uint32(val))
		}

		if answer != "" {
			h.writeFrame(buf.Writer, []byte(answer))
		}
	}
}

func StartServer(db *storage.BTree) {
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		panic("failed to start listener on port 8080")
	}
	fmt.Println("server started on port 8080")

	handler := WsHandler{db: db}

	err = http.Serve(listener, handler)
	if err != nil {
		panic("failed to create http server")
	}
}

func main() {
	db, err := storage.NewBTree("chess.db")
	if err != nil {
		panic(fmt.Errorf("failed to initialize bTree: %w", err))
	}

	StartServer(db)
}
