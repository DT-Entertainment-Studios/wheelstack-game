package server

import (
	"bytes"
	"encoding/json"
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	*testing.T
	url string
}

func setup(t *testing.T) fixture {
	t.Helper()
	srv := httptest.NewServer(New("../../../frontend/build"))
	t.Cleanup(srv.Close)
	return fixture{t, srv.URL}
}

func (f fixture) post(u, kind string, a Action, status int) string {
	f.Helper()
	b, _ := json.Marshal(a)
	req, err := http.NewRequest("POST", f.url+"/api/"+kind, bytes.NewReader(b))
	if err != nil {
		f.Fatal(err)
	}
	req.Header.Set("X-Forwarded-User", u)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		f.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != status {
		f.Fatal(kind, res.Status)
	}
	var out Action
	if status == 200 {
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
			f.Fatal(err)
		}
	}
	return out.Code
}

func (f fixture) dial(u, path string, status int) *websocket.Conn {
	f.Helper()
	c, res, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(f.url, "http")+path, http.Header{"X-Forwarded-User": {u}})
	if res == nil || res.StatusCode != status {
		f.Fatal(err, res)
	}
	if c != nil {
		f.Cleanup(func() { c.Close() })
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
	} else {
		res.Body.Close()
	}
	return c
}

func (f fixture) read(c *websocket.Conn) Snapshot {
	f.Helper()
	var v Snapshot
	if err := c.ReadJSON(&v); err != nil || v.Me == 0 {
		f.Fatal(err, v)
	}
	return v
}

func (f fixture) send(c *websocket.Conn, v Snapshot, p int, kind string) {
	f.Helper()
	cmd := Command{Kind: kind, Round: v.Game.ID, Player: p, Column: 3}
	if v.Game.Pending != nil {
		cmd.Request = v.Game.Pending.ID
	}
	if err := c.WriteJSON(cmd); err != nil {
		f.Fatal(err)
	}
}

func TestLocalRefresh(t *testing.T) {
	f := setup(t)
	f.post("A", "local", Action{Mode: "full"}, 200)
	path := "/play?code=local"
	c := f.dial("A", path, 101)
	v := f.read(c)
	p := v.Game.Turn
	f.send(c, v, p, "drop")
	v = f.read(c)
	f.send(c, v, p, "ask")
	v = f.read(c)
	q := v.Game.Pending
	board := v.Game.Board
	if q == nil || q.ID == "" || q.Player != p || q.Index != 0 || board[0][2] != p {
		t.Fatal(v.Game)
	}
	f.dial("B", path, 403)
	f.post("B", "join", Action{Code: "local"}, 409)
	replacement := f.dial("A", path, 101)
	c.Close()
	v = f.read(replacement)
	if v.Game.Pending == nil || *v.Game.Pending != *q || v.Game.Board != board {
		t.Fatal(v.Game)
	}
	f.send(replacement, v, 3-p, "approve")
	v = f.read(replacement)
	if v.Game.Pending != nil || v.Game.Board[0][2] != 0 || len(v.Game.Moves) != 0 || v.Game.Turn != p {
		t.Fatal(v.Game)
	}
}

func TestOnlineReconnect(t *testing.T) {
	f := setup(t)
	code := f.post("A", "create", Action{Mode: "full"}, 200)
	a := Action{Code: code}
	path := "/play?code=" + code
	f.post("B", "join", a, 200)
	f.post("C", "join", a, 409)
	f.dial("C", path, 403)
	c1 := f.dial("A", path, 101)
	f.read(c1)
	c2 := f.dial("B", path, 101)
	f.read(c1)
	f.read(c2)
	f.post("B", "start", a, 409)
	f.post("A", "start", a, 200)
	v := f.read(c1)
	f.read(c2)
	p := v.Game.Turn
	u := v.Players[2-p]
	if p == 2 {
		c1, c2 = c2, c1
	}
	pr := f.dial(u, "/presence", 101)
	var state Presence
	if err := pr.ReadJSON(&state); err != nil {
		t.Fatal(err)
	}
	pr.Close()
	f.send(c1, v, p, "drop")
	v = f.read(c1)
	f.read(c2)
	if v.Game.Turn != 3-p || !v.Connected[2-p] {
		t.Fatal(v)
	}
	c2.Close()
	paused := f.read(c1)
	if paused.Connected[2-p] {
		t.Fatal(paused)
	}
	c2 = f.dial(u, path, 101)
	back := f.read(c2)
	f.read(c1)
	if back.Game.Board != v.Game.Board || back.Game.Turn != v.Game.Turn {
		t.Fatal(back)
	}
	f.send(c1, v, p, "ask")
	v = f.read(c1)
	f.read(c2)
	c2.Close()
	f.read(c1)
	f.send(c1, v, p, "resign")
	v = f.read(c1)
	c2 = f.dial(u, path, 101)
	back = f.read(c2)
	f.read(c1)
	if !back.Game.Result.Resigned || back.Game.Result.Winner != 3-p || back.Game.Pending != nil {
		t.Fatal(back)
	}
	f.send(c2, back, 3-p, "ask")
	var failure Failure
	if err := c2.ReadJSON(&failure); err != nil || failure.Error == "" {
		t.Fatal(err, failure)
	}
	f.send(c1, v, p, "replay")
	f.read(c1)
	f.read(c2)
	f.send(c2, v, 3-p, "replay")
	next := f.read(c1)
	if next.Mode != "full" || next.Game.ID == v.Game.ID || next.Game.Turn != p || len(next.Game.Moves) > 0 {
		t.Fatal(next)
	}
}

func TestLocalDrawReplay(t *testing.T) {
	f := setup(t)
	f.post("A", "local", Action{Mode: "full"}, 200)
	c := f.dial("A", "/play?code=local", 101)
	v := f.read(c)
	for col := 1; col <= 7; col++ {
		for range 6 {
			cmd := Command{Kind: "drop", Round: v.Game.ID, Player: v.Game.Turn, Column: col}
			if err := c.WriteJSON(cmd); err != nil {
				t.Fatal(err)
			}
			v = f.read(c)
		}
	}
	if v.Game.Result == nil || v.Game.Result.Winner != 0 || v.Game.Scores != [2]int{3, 3} {
		t.Fatal(v.Game)
	}
	f.send(c, v, v.Me, "replay")
	next := f.read(c)
	g := next.Game
	if next.Mode != v.Mode || g.ID == v.Game.ID || g.Result != nil || g.Scores != [2]int{} ||
		g.Board != [6][7]int{} || len(g.Moves) != 0 || g.Turn < 1 || g.Turn > 2 {
		t.Fatal(g)
	}
}

func TestIdentityAndRestart(t *testing.T) {
	f := setup(t)
	f.post("  ", "create", Action{}, 401)
	f.dial("  ", "/play", 401)
	f.dial("", "/presence", 401)
	code := f.post("A", "create", Action{Mode: "four"}, 200)
	fresh := setup(t)
	check := func(server fixture, user string, want int) {
		t.Helper()
		req, err := http.NewRequest("GET", server.url+"/api/membership?code="+code, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Forwarded-User", user)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("membership: got %d, want %d", res.StatusCode, want)
		}
	}
	check(f, "", 401)
	check(f, "A", 204)
	check(f, "B", 404)
	f.post("C", "join", Action{Code: code}, 200) // Checking did not take the open seat.
	check(fresh, "A", 404)
	fresh.post("A", "join", Action{Code: code}, 409)
	fresh.dial("A", "/play?code="+code, 403)
}
