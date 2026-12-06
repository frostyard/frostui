package desktop

import (
	"errors"
	"net"
	"sync"
	"time"
)

// connectionSink follows Frostmail's loopback listener. It owns the
// listener and closes every accepted connection without writing to it.
type connectionSink struct {
	listener net.Listener
	stop     chan struct{}
	done     chan struct{}
	once     sync.Once

	mu      sync.Mutex
	active  map[net.Conn]struct{}
	workers sync.WaitGroup
}

func openSink(observe func(net.Conn)) (*connectionSink, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &connectionSink{
		listener: listener,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
		active:   make(map[net.Conn]struct{}),
	}
	go s.accept(observe)
	return s, nil
}

func (s *connectionSink) accept(observe func(net.Conn)) {
	defer close(s.done)
	for {
		conn, err := s.listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			// Back off on resource exhaustion, while allowing shutdown.
			select {
			case <-s.stop:
				return
			case <-time.After(50 * time.Millisecond):
				continue
			}
		}
		if observe == nil {
			_ = conn.Close()
			continue
		}
		s.mu.Lock()
		s.active[conn] = struct{}{}
		s.mu.Unlock()
		s.workers.Go(func() {
			// The observer can read the request. The sink owns the socket.
			observe(readOnlyConn{Conn: conn})
			_ = conn.Close()
			s.mu.Lock()
			delete(s.active, conn)
			s.mu.Unlock()
		})
	}
}

type readOnlyConn struct{ net.Conn }

func (readOnlyConn) Write([]byte) (int, error) {
	return 0, errors.New("the sink sends no response")
}

func (s *connectionSink) proxy() string { return "http://" + s.listener.Addr().String() }

func (s *connectionSink) close() {
	s.once.Do(func() {
		close(s.stop)
		_ = s.listener.Close()
		<-s.done
		s.mu.Lock()
		for conn := range s.active {
			_ = conn.Close()
		}
		s.mu.Unlock()
		s.workers.Wait()
	})
}
