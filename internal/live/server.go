package live

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"

	"dot/internal/account"
)

// RoomURL is the short shareable link that opens dot! and joins code.
func RoomURL(code string) string {
	if base := account.BaseURL(); base != "" {
		return base + "/r/" + code
	}
	return "dot://r/" + code
}

// ParseRoomLink extracts a room code (like "K7PQ-3MXA") from a deep link
// (dot://r/K7PQ-3MXA or https://.../r/K7PQ-3MXA).
func ParseRoomLink(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", false
	}
	var seg string
	switch strings.ToLower(u.Scheme) {
	case "dot":
		p := strings.Trim(u.Path, "/")
		switch strings.ToLower(u.Host) {
		case "r", "room":
			seg = p
		case "":
			seg = strings.TrimPrefix(strings.TrimPrefix(p, "r/"), "room/")
		default:
			if p == "" {
				seg = u.Host
			}
		}
	case "http", "https":
		p := strings.Trim(u.Path, "/")
		if rest, ok := strings.CutPrefix(p, "r/"); ok {
			seg = rest
		} else if rest, ok := strings.CutPrefix(p, "room/"); ok {
			seg = rest
		}
	default:
		return "", false
	}
	const letters = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
	var clean []byte
	for _, r := range strings.ToUpper(seg) {
		if strings.ContainsRune(letters, r) {
			clean = append(clean, byte(r))
		}
	}
	if len(clean) != 8 {
		return "", false
	}
	return string(clean[:4]) + "-" + string(clean[4:]), true
}

// Server is dot!'s web server, through the signed-in account. dot! only
// talks to it while in a room: opening or joining one, and while it lasts.
type Server struct{}

func (Server) send(ctx context.Context, to, room, kind, data string) error {
	return account.Call(ctx, http.MethodPost, "/live/signal", map[string]string{"to": to, "room": room, "kind": kind, "data": data}, nil)
}

func signedIn(err error) error {
	if errors.Is(err, account.ErrSignedOut) {
		return errors.New("sign in first (Settings → Account)")
	}
	return err
}

func (Server) open(ctx context.Context, room, title, code string) (string, error) {
	var out struct {
		Room Room `json:"room"`
	}
	err := account.Call(ctx, http.MethodPost, "/live/room", map[string]string{"room": room, "title": title, "code": code}, &out)
	return out.Room.Code, signedIn(err)
}

func (Server) join(ctx context.Context, code string) (Room, error) {
	var out struct {
		Room Room `json:"room"`
	}
	err := account.Call(ctx, http.MethodPost, "/live/join", map[string]string{"code": code}, &out)
	return out.Room, signedIn(err)
}

func (Server) claim(ctx context.Context, room string) error {
	return account.Call(ctx, http.MethodPost, "/live/room/"+url.PathEscape(room)+"/host", nil, nil)
}

func (Server) end(ctx context.Context, room string) {
	account.Call(ctx, http.MethodDelete, "/live/room/"+url.PathEscape(room), nil, nil)
}

// ICE is how computers find each other: the server's list (STUN, and a
// TURN relay if it has one), or public STUN.
func ICE(ctx context.Context) []webrtc.ICEServer {
	var out struct {
		Servers []struct {
			URLs       []string `json:"urls"`
			Username   string   `json:"username"`
			Credential string   `json:"credential"`
		} `json:"ice_servers"`
	}
	if err := account.Call(ctx, http.MethodGet, "/live/ice", nil, &out); err != nil || len(out.Servers) == 0 {
		return []webrtc.ICEServer{{URLs: []string{
			"stun:stun.l.google.com:19302",
			"stun:stun1.l.google.com:19302",
			"stun:stun.cloudflare.com:3478",
		}}}
	}
	var ice []webrtc.ICEServer
	for _, s := range out.Servers {
		ice = append(ice, webrtc.ICEServer{URLs: s.URLs, Username: s.Username, Credential: s.Credential})
	}
	return ice
}

// Me is the signed-in person, if anyone is.
func Me() (Person, bool) {
	s, ok := account.Current()
	if !ok {
		return Person{}, false
	}
	u := s.User
	return Person{ID: u.ID, Name: u.Name, Email: u.Email, Avatar: u.AvatarURL}, true
}

// ---- the inbox: messages for rooms, only while in one ----

var polling struct {
	sync.Mutex
	on bool
}

// startPolling asks the server for this computer's messages while a room
// here needs it (see needsServer); when none does, it stops, and nothing
// more is sent.
func startPolling() {
	polling.Lock()
	defer polling.Unlock()
	if polling.on || !usesServer() {
		return
	}
	polling.on = true
	go poll()
}

// usesServer: some room here needs to hear from dot!'s server now (not a
// test's rooms, which don't use it).
func usesServer() bool {
	rooms.Lock()
	var ss []*Session
	for _, s := range rooms.m {
		if _, ok := s.sig.(Server); ok {
			ss = append(ss, s)
		}
	}
	rooms.Unlock()
	need := false
	for _, s := range ss {
		need = s.needsServer() || need // each is asked: a quiet one starts resting
	}
	return need
}

// poll asks the server, again and again, for messages for the rooms here.
// The server holds each request until one comes, so it's cheap; once no
// room is left, it stops.
func poll() {
	wait := time.Second
	for {
		if !usesServer() {
			polling.Lock()
			polling.on = false
			polling.Unlock()
			if usesServer() { // one opened just now
				startPolling()
			}
			return
		}
		var got struct {
			Signals []Signal `json:"signals"`
		}
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		err := account.CallWait(ctx, http.MethodGet, "/live/inbox?wait=25", nil, &got)
		cancel()
		if err != nil {
			time.Sleep(wait) // offline, or the server is waking up
			wait = min(wait*2, 10*time.Second)
			continue
		}
		wait = time.Second
		for _, sg := range got.Signals {
			route(sg)
		}
	}
}
