package server

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var ErrProtocol = errors.New("protocol error")

const (
	maxItems  = 1000
	maxLength = 1 << 20
)

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		if errors.Is(err, io.EOF) && line != "" {
			return "", io.ErrUnexpectedEOF
		}
		return "", err
	}

	if !strings.HasSuffix(line, "\r\n") {
		return "", fmt.Errorf("line does not end in CRLF: %w", ErrProtocol)
	}
	return strings.TrimSuffix(line, "\r\n"), nil
}

func readPrefixedInt(r *bufio.Reader, prefix byte) (int, error) {
	line, err := readLine(r)
	if err != nil {
		return 0, err
	}
	if line == "" || line[0] != prefix {
		return 0, fmt.Errorf("expected %q but got %q: %w", string(prefix), line, ErrProtocol)
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil {
		return 0, fmt.Errorf("invalid number %q: %w", line[1:], ErrProtocol)
	}
	return n, nil
}

func unexpected(err error) error {
	if errors.Is(err, io.EOF) {
		return io.ErrUnexpectedEOF
	}
	return err
}

func ReadCommand(r *bufio.Reader) ([]string, error) {
	count, err := readPrefixedInt(r, '*')
	if err != nil {
		return nil, err
	}
	if count < 1 || count > maxItems {
		return nil, fmt.Errorf("No. of Items is not defined or above max Items: %w", ErrProtocol)
	}
	words := make([]string, 0, count)
	for i := 0; i < count; i++ {
		length, err := readPrefixedInt(r, '$')
		if err != nil {
			return nil, unexpected(err)
		}
		if length < 0 || length > maxLength {
			return nil, fmt.Errorf("the length of the string is above the maxLength: %w", ErrProtocol)
		}
		buf := make([]byte, length+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, unexpected(err)
		}
		if buf[length] != '\r' || buf[length+1] != '\n' {
			return nil, fmt.Errorf("word is not followed by CRLF: %w", ErrProtocol)
		}
		words = append(words, string(buf[:length]))
	}
	return words, nil
}
