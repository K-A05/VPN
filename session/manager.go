package session

import (
	"context"
	"time"
	"sync"
	"log"
	"net"
)

type Manager struct{
	sessions map[string]*Session// key = stringified IP
	mu      sync.RWMutex // concurrent access from loops

	FromTun chan []byte
	ToTun   chan []byte

	FromNet chan []byte
	ToNet   chan []byte

	timeout time.Duration
}

func NewManager(timeout time.Duration) *Manager{ // Constructor for Session Manager struct
	return &Manager{
		sessions: make(map[string]*Session),
		FromTun:  make(chan []byte, 1024),
		ToTun:    make(chan []byte, 1024),
		FromNet:  make(chan []byte, 1024),
		ToNet:    make(chan []byte, 1024),
		timeout: timeout,
	}
}


func srcIP(packet []byte) net.IP{ // extracting the inner IP by Parsing raw bytes.
	if len(packet) < 20 {
		return nil
	}
	return net.IP(packet[12:16])
}

func (m *Manager) getSession(ip net.IP) *Session{
	key := ip.String()

	m.mu.RLock()
	s, ok := m.sessions[key]
	m.mu.RUnlock()
	if ok {
		return s
	}

	// Create new session
	m.mu.Lock()
	defer m.mu.Unlock()

	//Second check after Lock, avoids races
	if s, ok = m.sessions[key]; ok{
		return s
	}

	s = &Session{
		DeviceIP: ip,
		Outbound: make(chan []byte, 256),
		Inbound:  make(chan []byte, 256),
		LastSeen: time.Now(),
	}

	m.sessions[key] = s
	log.Printf("New Session created for %s", key)
	return s
}

func (m *Manager) Run(ctx context.Context){
	go m.handleTun(ctx)
	go m.handleNet(ctx)
	go m.cleanupLoop(ctx)
}

func (m *Manager) handleTun(ctx context.Context){
	for{
		select{
		case <- ctx.Done():
			return
		
		case pkt := <-m.FromTun:
			ip := srcIP(pkt)
			if ip == nil{
				continue
			}

			s := m.getSession(ip)
			s.LastSeen = time.Now()
			m.ToNet <- pkt
		}
	}
}

func (m *Manager) handleNet(ctx context.Context) {
	for{
		select {
		case <- ctx.Done():
			return
		case pkt := <- m.FromNet:
			m.ToTun <- pkt
		}
	}
}

// Session cleanup to prevent mem leak, stale crpyto and Zombie IPs
func (m *Manager) cleanupLoop(ctx context.Context){
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select{
		case <- ctx.Done():
			return
		case <- ticker.C:
			now := time.Now()

			m.mu.Lock()
			for k, s := range m.sessions {
				if now.Sub(s.LastSeen) > m.timeout {
					close(s.Outbound)
					close(s.Inbound)
					delete(m.sessions, k)
					log.Printf("session expired: %s", k)
				}
			}
		}
	}
}

