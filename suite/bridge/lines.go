package bridge

import (
	"bufio"
	"bytes"
	"context"
	"io"
)

func copyToDaemon(ctx context.Context, dst io.Writer, page stream, maxLineBytes int) {
	for ctx.Err() == nil {
		line, err := page.Receive()
		if err != nil || len(line) > maxLineBytes || bytes.ContainsRune(line, '\n') || ctx.Err() != nil {
			return
		}
		framed := make([]byte, len(line)+1)
		copy(framed, line)
		framed[len(line)] = '\n'
		if n, err := dst.Write(framed); err != nil || n != len(framed) {
			return
		}
	}
}

func copyToPage(ctx context.Context, page stream, src io.Reader, maxLineBytes int) {
	reader := bufio.NewReader(src)
	for ctx.Err() == nil {
		line, ok := readLine(reader, maxLineBytes)
		if !ok || ctx.Err() != nil || page.Send(line) != nil {
			return
		}
	}
}

// Own each returned slice because Wails queues it without copying. Check
// fragments before appending so a peer that never sends LF cannot grow a line
// beyond the limit. EOF before LF discards the incomplete line.
func readLine(reader *bufio.Reader, maxLineBytes int) ([]byte, bool) {
	var line []byte
	for {
		part, err := reader.ReadSlice('\n')
		switch err {
		case nil:
			part = part[:len(part)-1]
		case bufio.ErrBufferFull:
		default:
			return nil, false
		}
		if len(part) > maxLineBytes-len(line) {
			return nil, false
		}
		line = append(line, part...)
		if err == nil {
			return line, true
		}
	}
}
