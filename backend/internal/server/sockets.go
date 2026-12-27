package server

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

const (
	sessionEnded = 4001
	retryLater   = websocket.CloseTryAgainLater
)

func (s *store) socket(w http.ResponseWriter, r *http.Request) {
	u := user(r)
	play := r.URL.Path == "/play"
	code := r.URL.Query().Get("code")
	s.Lock()
	room := s.members[u]
	s.Unlock()
	if play && (room == nil || room.code != code) {
		http.Error(w, missing, 403)
		return
	}
	up := websocket.Upgrader{CheckOrigin: sameOrigin, HandshakeTimeout: 5 * time.Second}
	c, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	p := &peer{out: make(chan []byte, 64), done: make(chan int, 1)}
	peers := s.presence
	if play {
		peers = s.play
	}
	s.Lock()
	if play && s.members[u] != room {
		s.Unlock()
		c.Close()
		return
	}
	if old := peers[u]; old != nil {
		old.stop(sessionEnded)
	}
	peers[u] = p
	if play {
		s.publish(room)
	} else {
		s.broadcast()
	}
	s.Unlock()
	go p.write(c)
	defer func() {
		p.stop(retryLater)
		s.Lock()
		defer s.Unlock()
		if peers[u] != p {
			return
		}
		delete(peers, u)
		if play {
			s.publish(room)
		} else {
			s.broadcast()
		}
	}()
	c.SetReadLimit(4096)
	extend := func(string) error { return c.SetReadDeadline(time.Now().Add(60 * time.Second)) }
	extend("")
	c.SetPongHandler(extend)
	for {
		var cmd Command
		if c.ReadJSON(&cmd) != nil {
			return
		}
		if play {
			s.command(u, p, cmd)
		}
	}
}

func (s *store) command(u string, p *peer, cmd Command) {
	s.Lock()
	defer s.Unlock()
	r := s.members[u]
	if r == nil || s.play[u] != p {
		return
	}
	g := r.round
	seat := cmd.Player == 1 || cmd.Player == 2
	authorized := seat && (r.code == "local" || r.players[cmd.Player-1] == u)
	connected := s.connected(r) == [2]bool{true, true}
	if authorized && !r.closed && g != nil && g.ID == cmd.Round &&
		g.Apply(cmd.Kind, cmd.Player, cmd.Column, cmd.Request, connected) {
		s.publish(r)
	} else {
		p.send(Failure{invalid})
	}
}

func (p *peer) write(c *websocket.Conn) {
	defer c.Close()
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case code := <-p.done:
			msg := websocket.FormatCloseMessage(code, "")
			c.WriteControl(websocket.CloseMessage, msg, time.Now().Add(time.Second))
			return
		case <-ticker.C:
			if c.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)) != nil {
				return
			}
		case msg := <-p.out:
			c.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if c.WriteMessage(websocket.TextMessage, msg) != nil {
				return
			}
		}
	}
}
