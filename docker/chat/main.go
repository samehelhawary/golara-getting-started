// Teamchat is a stand-in for the team's chat tool, for episode 43. Like
// Slack's incoming webhooks, it takes a message as JSON on a room's
// address and shows the rooms on a page:
//
//	POST /hooks/{room}  {"text": "...", "color": "danger"}   -> 200 "ok"
//	GET  /              the rooms and their messages
//
// Messages live in memory: a restart empties the rooms. FAIL_NEXT=n in the
// environment answers the next n posts with 503, to watch a retry.
package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"
)

type message struct {
	Text  string    `json:"text"`
	Color string    `json:"color"`
	At    time.Time `json:"-"`
}

var (
	mu       sync.Mutex
	rooms    = map[string][]message{}
	failNext int
	roomName = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
)

func main() {
	failNext, _ = strconv.Atoi(os.Getenv("FAIL_NEXT"))
	http.HandleFunc("POST /hooks/{room}", hook)
	http.HandleFunc("GET /{$}", page)
	http.HandleFunc("GET /up", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	log.Println("teamchat on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// hook takes one message for a room.
func hook(w http.ResponseWriter, r *http.Request) {
	room := r.PathValue("room")
	if !roomName.MatchString(room) {
		http.Error(w, "no such room", http.StatusNotFound)
		return
	}
	mu.Lock()
	if failNext > 0 {
		failNext--
		mu.Unlock()
		log.Printf("%s: 503 on purpose", room)
		http.Error(w, "busy, try again", http.StatusServiceUnavailable)
		return
	}
	mu.Unlock()
	var m message
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&m); err != nil || m.Text == "" {
		http.Error(w, "send JSON with a text", http.StatusBadRequest)
		return
	}
	m.At = time.Now()
	mu.Lock()
	rooms[room] = append(rooms[room], m)
	mu.Unlock()
	log.Printf("%s: %s", room, m.Text)
	_, _ = w.Write([]byte("ok"))
}

type roomView struct {
	Name     string
	Messages []message
}

// page shows every room, newest message last, and reloads itself.
func page(w http.ResponseWriter, _ *http.Request) {
	mu.Lock()
	var list []roomView
	for name, ms := range rooms {
		list = append(list, roomView{name, slices.Clone(ms)})
	}
	mu.Unlock()
	slices.SortFunc(list, func(a, b roomView) int {
		if a.Name < b.Name {
			return -1
		}
		return 1
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, list); err != nil {
		log.Print(err)
	}
}

var tmpl = template.Must(template.New("page").Funcs(template.FuncMap{
	"clock": func(t time.Time) string { return t.Format("15:04:05") },
}).Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="refresh" content="2"><title>Teamchat</title>
<style>
*{box-sizing:border-box}body{margin:0;font:15px/1.45 system-ui,-apple-system,"Segoe UI",sans-serif;color:#1d1c1d;background:#f4f2f7}
header{display:flex;align-items:center;gap:10px;padding:14px 22px;background:#3f0e40;color:#fff}
header b{font-size:18px}header span{opacity:.75;font-size:13px}
main{max-width:760px;margin:0 auto;padding:18px 16px}
section{background:#fff;border:1px solid #e1dde6;border-radius:10px;margin-bottom:16px;overflow:hidden}
h2{margin:0;padding:10px 16px;font-size:15px;border-bottom:1px solid #eee8f0}
.msg{display:flex;gap:12px;padding:10px 16px}.msg+.msg{border-top:1px solid #f4f1f6}
.bar{width:4px;border-radius:2px;background:#d6d0dc;flex:none}.danger{background:#c62a2a}.warning{background:#e0a400}.good{background:#2e8a57}
.who{font-weight:700}.who small{font-weight:400;color:#6c6770;margin-left:6px}.text{white-space:pre-wrap;overflow-wrap:anywhere}
.empty{padding:40px 16px;text-align:center;color:#6c6770}
</style></head><body>
<header><b>Teamchat</b><span>a stand-in for the team's chat tool</span></header>
<main>
{{range .}}<section><h2># {{.Name}}</h2>
{{range .Messages}}<div class="msg"><div class="bar {{.Color}}"></div><div><div class="who">Porter <small>{{clock .At}}</small></div><div class="text">{{.Text}}</div></div></div>
{{end}}</section>
{{else}}<p class="empty">No messages yet. Post to /hooks/&lt;room&gt;.</p>{{end}}
</main></body></html>`))
