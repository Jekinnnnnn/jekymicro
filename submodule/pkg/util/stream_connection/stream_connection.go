package stream_connection

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"sync"
	"time"
)

var (
	ErrReadDataMissHeader        error = errors.New("read data fail.miss header")
	ErrReadDataFollowNotSameType error = errors.New("read data fail.follow message not same type")
)

const (
	TAG_FIRST_NO_FOLLOW  = uint16(0)
	TAG_FIRST_HAS_FOLLOW = uint16(1)
	TAG_HALF_WAY         = uint16(2)
	TAG_LAST             = uint16(3)

	MESSAGE_TYPE_SHIFT_BIT = 14
	MESSAGE_TYPE_MASK      = 0x3
	TAG_SHIFT_BIT          = 12
	TAG_MASK               = 0x3
	HEADER_LEN             = 2

	MAX_WRITE_LEN_PER_CALL = math.MaxUint16 >> 4
	MAX_READ_LEN_PER_CALL  = uint16(256)
	BYTE_SLICE_INIT_SIZE   = 1024

	UNKNOW_MESSAGE_TYPE = uint16(15)
)

var (
	tmpByteSlicePool = sync.Pool{
		New: func() interface{} {
			return bytes.NewBuffer(make([]byte, 0, BYTE_SLICE_INIT_SIZE))
		},
	}
	readDataPool = sync.Pool{
		New: func() interface{} {
			return bytes.NewBuffer(make([]byte, 0, BYTE_SLICE_INIT_SIZE))
		},
	}
)

// TODO follow message don't pack message type
func encodeMessageHeader(messageType uint16, tag uint16, dataLen uint16) uint16 {
	return messageType<<MESSAGE_TYPE_SHIFT_BIT | tag<<TAG_SHIFT_BIT | dataLen
}

func decodeMessageHeader(header uint16) (uint16, uint16, uint16) {
	dataLen := header & MAX_WRITE_LEN_PER_CALL
	tag := header >> TAG_SHIFT_BIT & TAG_MASK
	messageType := header >> MESSAGE_TYPE_SHIFT_BIT & MESSAGE_TYPE_MASK
	return messageType, tag, dataLen
}

func copyIOData(byteBuffer *bytes.Buffer) []byte {
	ori := byteBuffer.Bytes()
	dst := make([]byte, len(ori))
	copy(dst, ori)
	return dst
}

func Read(conn net.Conn) (uint16, []byte, error) {
	data := readDataPool.Get().(*bytes.Buffer)
	defer func() {
		data.Reset()
		readDataPool.Put(data)
	}()

	fetch := func(fetchLen uint16) error {
		for fetchLen > 0 {
			readCnt := MAX_READ_LEN_PER_CALL
			if fetchLen < readCnt {
				readCnt = fetchLen
			}
			fetchBuffer := make([]byte, readCnt)
			_, err := io.ReadFull(conn, fetchBuffer)
			if err != nil {
				return err
			}
			data.Write(fetchBuffer)
			fetchLen -= uint16(readCnt)
		}
		return nil
	}
	messageType := UNKNOW_MESSAGE_TYPE
ReadLoop:
	for {
		headerBuffer := make([]byte, HEADER_LEN)
		_, err := io.ReadFull(conn, headerBuffer)
		if err != nil {
			return messageType, nil, err
		}
		header := binary.BigEndian.Uint16(headerBuffer)
		curMessageType, tag, sendLen := decodeMessageHeader(header)
		if messageType == UNKNOW_MESSAGE_TYPE {
			messageType = curMessageType
		} else if messageType != curMessageType {
			return messageType, nil, ErrReadDataFollowNotSameType
		}
		switch tag {
		case TAG_FIRST_NO_FOLLOW, TAG_LAST:
			err := fetch(sendLen)
			if err != nil {
				return messageType, nil, err
			}
			break ReadLoop
		case TAG_FIRST_HAS_FOLLOW, TAG_HALF_WAY:
			err := fetch(sendLen)
			if err != nil {
				return messageType, nil, err
			}
			continue
		default:
			return messageType, nil, fmt.Errorf("unknow tag=%d", tag)
		}
	}
	return messageType, copyIOData(data), nil
}

func Write(conn net.Conn, messageType uint16, data []byte) error {
	dataLen := len(data)
	message := tmpByteSlicePool.Get().(*bytes.Buffer)
	defer func() {
		message.Reset()
		tmpByteSlicePool.Put(message)
	}()
	send := func(tag uint16, sendData []byte) error {
		message.Reset() // Reset the buffer for reuse
		sendLen := uint16(len(sendData))
		headerVal := encodeMessageHeader(messageType, tag, sendLen)

		var headerBytes [HEADER_LEN]byte
		binary.BigEndian.PutUint16(headerBytes[:], headerVal)
		n, err := message.Write(headerBytes[:])
		if err != nil {
			return err
		}
		if n != HEADER_LEN {
			return fmt.Errorf("write header error")
		}

		n, err = message.Write(sendData)
		if err != nil {
			return nil
		}
		if n != int(sendLen) {
			return fmt.Errorf("write send data error")
		}

		_, err = conn.Write(copyIOData(message))
		return err
	}
	if dataLen > MAX_WRITE_LEN_PER_CALL {
		// split
		begin := 0
		end := MAX_WRITE_LEN_PER_CALL
		tag := TAG_FIRST_HAS_FOLLOW
		for {
			err := send(tag, data[begin:end])
			if err != nil {
				return err
			}
			begin = end
			switch tag {
			case TAG_FIRST_HAS_FOLLOW, TAG_HALF_WAY:
				if begin+MAX_WRITE_LEN_PER_CALL >= dataLen {
					// one call is enough
					tag = TAG_LAST
					end = dataLen
				} else {
					// has rest data
					tag = TAG_HALF_WAY
					end = begin + MAX_WRITE_LEN_PER_CALL
				}
			case TAG_LAST:
				// send rest data successfully,write finish
				return nil
			}
		}
	} else {
		return send(TAG_FIRST_NO_FOLLOW, data)
	}
}

func WriteWithDeadline(conn net.Conn, messageType uint16, data []byte, deadline time.Time) error {
	err := conn.SetWriteDeadline(deadline)
	if err != nil {
		return err
	}
	err = Write(conn, messageType, data)
	if err != nil {
		return err
	}
	return conn.SetWriteDeadline(time.Time{})
}

func ReadWithDeadline(conn net.Conn, deadline time.Time) (messageType uint16, data []byte, err error) {
	err = conn.SetReadDeadline(deadline)
	if err != nil {
		return
	}
	messageType, data, err = Read(conn)
	if err != nil {
		return
	}
	err = conn.SetReadDeadline(time.Time{})
	return
}
