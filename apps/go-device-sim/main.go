package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Name    string         `json:"name"`
	Board   BoardConfig    `json:"board"`
	Screen  ScreenConfig   `json:"screen"`
	Buttons []ButtonConfig `json:"buttons"`
	Program ProgramConfig  `json:"program"`
}

type BoardConfig struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Color  string `json:"color"`
}

type ScreenConfig struct {
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Color  string `json:"color"`
}

type ButtonConfig struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Key   string `json:"key"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	R     int    `json:"r"`
}

type ProgramConfig struct {
	Cmd string `json:"cmd"`
	Cwd string `json:"cwd"`
}

type Event struct {
	Action string `json:"action"`
	Button string `json:"button"`
	Key    string `json:"key"`
}

type State struct {
	Pressed   map[string]bool `json:"pressed"`
	LastEvent string          `json:"lastEvent"`
	Logs      []string        `json:"logs"`
}

type App struct {
	config     Config
	configDir  string
	child      *exec.Cmd
	childStdin io.WriteCloser
	mu         sync.Mutex
	state      State
}

func main() {
	configPath := flag.String("config", "configs/feather-pager.json", "device config JSON file")
	addr := flag.String("addr", ":8790", "listen address")
	flag.Parse()

	app, err := NewApp(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := app.StartProgram(ctx); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", app.handleIndex)
	mux.HandleFunc("/config", app.handleConfig)
	mux.HandleFunc("/event", app.handleEvent)
	mux.HandleFunc("/state", app.handleState)

	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Printf("device: %s\n", app.config.Name)
	fmt.Printf("open:   http://localhost%s\n", *addr)
	if app.config.Program.Cmd == "" {
		fmt.Println("program: none")
	} else {
		fmt.Printf("program: %s\n", app.config.Program.Cmd)
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func NewApp(configPath string) (*App, error) {
	absConfigPath, err := filepath.Abs(configPath)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(absConfigPath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	if config.Name == "" {
		config.Name = "Pager Device"
	}
	if config.Board.Width == 0 {
		config.Board.Width = 420
	}
	if config.Board.Height == 0 {
		config.Board.Height = 700
	}
	if config.Board.Color == "" {
		config.Board.Color = "#24515f"
	}
	if config.Screen.Width == 0 {
		config.Screen.Width = 320
	}
	if config.Screen.Height == 0 {
		config.Screen.Height = 240
	}
	if config.Screen.Color == "" {
		config.Screen.Color = "#071014"
	}

	return &App{
		config:    config,
		configDir: filepath.Dir(absConfigPath),
		state: State{
			Pressed: make(map[string]bool),
			Logs:    []string{"ready"},
		},
	}, nil
}

func (a *App) StartProgram(ctx context.Context) error {
	if strings.TrimSpace(a.config.Program.Cmd) == "" {
		return nil
	}

	cwd := a.config.Program.Cwd
	if cwd == "" {
		cwd = "."
	}
	if !filepath.IsAbs(cwd) {
		cwd = filepath.Join(a.configDir, cwd)
	}

	cmd := exec.CommandContext(ctx, shellName(), shellArg(), a.config.Program.Cmd)
	cmd.Dir = cwd

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	a.child = cmd
	a.childStdin = stdin
	a.appendLog("program started")
	go a.capture("stdout", stdout)
	go a.capture("stderr", stderr)
	go func() {
		err := cmd.Wait()
		if err != nil {
			a.appendLog("program exited: " + err.Error())
			return
		}
		a.appendLog("program exited")
	}()

	return nil
}

func (a *App) capture(prefix string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		a.appendLog(prefix + ": " + scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		a.appendLog(prefix + " read error: " + err.Error())
	}
}

func (a *App) appendLog(line string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	const maxLogs = 100
	a.state.Logs = append(a.state.Logs, time.Now().Format("15:04:05")+" "+line)
	if len(a.state.Logs) > maxLogs {
		a.state.Logs = a.state.Logs[len(a.state.Logs)-maxLogs:]
	}
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("content-type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, pageHTML(a.config.Name))
}

func (a *App) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.config)
}

func (a *App) handleState(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	writeJSON(w, a.state)
}

func (a *App) handleEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	var event Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if event.Action != "down" && event.Action != "up" {
		http.Error(w, "action must be down or up", http.StatusBadRequest)
		return
	}
	if !a.validButton(event.Button) {
		http.Error(w, "unknown button", http.StatusBadRequest)
		return
	}

	line := fmt.Sprintf("button %s %s", event.Action, event.Button)

	a.mu.Lock()
	a.state.Pressed[event.Button] = event.Action == "down"
	if event.Action == "up" {
		delete(a.state.Pressed, event.Button)
	}
	a.state.LastEvent = line
	a.mu.Unlock()

	a.appendLog(line)

	if a.childStdin != nil {
		_, _ = io.WriteString(a.childStdin, line+"\n")
	}

	writeJSON(w, map[string]string{"ok": "true"})
}

func (a *App) validButton(name string) bool {
	for _, button := range a.config.Buttons {
		if button.Name == name {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("content-type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func shellName() string {
	if runtime.GOOS == "windows" {
		return "cmd"
	}
	return "sh"
}

func shellArg() string {
	if runtime.GOOS == "windows" {
		return "/C"
	}
	return "-lc"
}

func pageHTML(title string) string {
	return `<!doctype html>
<html>
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>` + html.EscapeString(title) + `</title>
    <style>
      * { box-sizing: border-box; }
      body {
        margin: 0;
        min-height: 100vh;
        display: grid;
        grid-template-columns: minmax(360px, max-content) minmax(280px, 1fr);
        gap: 18px;
        align-items: start;
        padding: 18px;
        background: #17181a;
        color: #f3f3f3;
        font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      }
      h1 {
        margin: 0 0 12px;
        font-size: 20px;
        font-weight: 700;
      }
      .device-wrap {
        width: min(96vw, 560px);
      }
      svg {
        width: 100%;
        height: auto;
        display: block;
      }
      .panel {
        display: grid;
        gap: 12px;
        min-width: 0;
      }
      .status, .keys, .logs {
        border: 1px solid #3a3d40;
        border-radius: 8px;
        background: #222528;
        padding: 12px;
      }
      .status {
        min-height: 56px;
        color: #cad2d8;
        font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
        font-size: 13px;
      }
      .keys {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
        gap: 8px;
      }
      .key {
        min-height: 48px;
        display: grid;
        align-content: center;
        gap: 2px;
        border: 1px solid #42474b;
        border-radius: 8px;
        padding: 8px;
        background: #2c3033;
      }
      .key.active {
        border-color: #51d2a8;
        background: #173b33;
      }
      .key strong {
        font-size: 13px;
      }
      .key span {
        color: #aeb7bd;
        font-size: 12px;
      }
      .logs {
        height: 280px;
        overflow: auto;
        white-space: pre-wrap;
        color: #d8dee3;
        font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
        font-size: 12px;
      }
      @media (max-width: 840px) {
        body {
          grid-template-columns: 1fr;
        }
      }
    </style>
  </head>
  <body>
    <main class="device-wrap">
      <h1 id="title"></h1>
      <div id="device"></div>
    </main>
    <aside class="panel">
      <div class="status" id="status">loading</div>
      <div class="keys" id="keys"></div>
      <div class="logs" id="logs"></div>
    </aside>
    <script>
      let config;
      let state = { pressed: {}, lastEvent: "", logs: [] };
      const heldKeys = new Set();
      const keyToButton = new Map();

      function esc(value) {
        return String(value).replace(/[&<>"']/g, ch => ({
          "&": "&amp;", "<": "&lt;", ">": "&gt;", "\"": "&quot;", "'": "&#039;"
        }[ch]));
      }

      async function load() {
        config = await fetch("/config").then(r => r.json());
        document.getElementById("title").textContent = config.name;
        for (const button of config.buttons) {
          keyToButton.set(button.key, button.name);
          keyToButton.set(String(button.key).toLowerCase(), button.name);
        }
        renderKeys();
        renderDevice();
        await pollState();
        setInterval(pollState, 180);
      }

      function renderKeys() {
        const root = document.getElementById("keys");
        root.innerHTML = config.buttons.map(button =>
          '<div class="key" id="key-' + esc(button.name) + '">' +
            '<strong>' + esc(button.label || button.name) + '</strong>' +
            '<span>' + esc(button.key) + '</span>' +
          '</div>'
        ).join("");
      }

      function renderDevice() {
        const board = config.board;
        const screen = config.screen;
        const pressed = state.pressed || {};
        const buttons = config.buttons.map(button => {
          const active = pressed[button.name];
          return '<g class="button-shape" data-button="' + esc(button.name) + '">' +
            '<circle cx="' + button.x + '" cy="' + button.y + '" r="' + button.r + '" fill="' + (active ? "#51d2a8" : "#30363b") + '" stroke="#d9e4e8" stroke-width="3"/>' +
            '<text x="' + button.x + '" y="' + (button.y + 4) + '" text-anchor="middle" fill="' + (active ? "#071014" : "#f3f3f3") + '" font-size="14" font-family="monospace" font-weight="700">' + esc(button.label || button.name) + '</text>' +
          '</g>';
        }).join("");

        document.getElementById("device").innerHTML =
          '<svg viewBox="0 0 ' + board.width + ' ' + board.height + '" role="img" aria-label="' + esc(config.name) + ' board">' +
            '<defs>' +
              '<filter id="shadow" x="-10%" y="-10%" width="120%" height="120%">' +
                '<feDropShadow dx="0" dy="8" stdDeviation="8" flood-color="#000" flood-opacity=".32"/>' +
              '</filter>' +
            '</defs>' +
            '<rect x="8" y="8" width="' + (board.width - 16) + '" height="' + (board.height - 16) + '" rx="28" fill="' + board.color + '" filter="url(#shadow)" stroke="#9ad5dd" stroke-width="3"/>' +
            '<circle cx="38" cy="38" r="9" fill="#172126" stroke="#a8cdd3" stroke-width="2"/>' +
            '<circle cx="' + (board.width - 38) + '" cy="38" r="9" fill="#172126" stroke="#a8cdd3" stroke-width="2"/>' +
            '<circle cx="38" cy="' + (board.height - 38) + '" r="9" fill="#172126" stroke="#a8cdd3" stroke-width="2"/>' +
            '<circle cx="' + (board.width - 38) + '" cy="' + (board.height - 38) + '" r="9" fill="#172126" stroke="#a8cdd3" stroke-width="2"/>' +
            '<rect x="' + (screen.x - 8) + '" y="' + (screen.y - 8) + '" width="' + (screen.width + 16) + '" height="' + (screen.height + 16) + '" rx="12" fill="#101518" stroke="#dce8ec" stroke-width="3"/>' +
            '<rect x="' + screen.x + '" y="' + screen.y + '" width="' + screen.width + '" height="' + screen.height + '" rx="6" fill="' + screen.color + '"/>' +
            '<text x="' + (screen.x + 18) + '" y="' + (screen.y + 42) + '" fill="#f2f6f7" font-size="24" font-family="monospace" font-weight="700">PagerOS</text>' +
            '<text x="' + (screen.x + 18) + '" y="' + (screen.y + 78) + '" fill="#9fd7c2" font-size="14" font-family="monospace">' + esc(state.lastEvent || "waiting for input") + '</text>' +
            '<text x="' + (screen.x + 18) + '" y="' + (screen.y + screen.height - 24) + '" fill="#d9dee2" font-size="13" font-family="monospace">local device simulator</text>' +
            buttons +
          '</svg>';
      }

      async function send(action, button, key) {
        await fetch("/event", {
          method: "POST",
          headers: { "content-type": "application/json" },
          body: JSON.stringify({ action, button, key })
        });
        await pollState();
      }

      async function pollState() {
        state = await fetch("/state").then(r => r.json());
        document.getElementById("status").textContent = state.lastEvent || "ready";
        document.getElementById("logs").textContent = (state.logs || []).join("\n");
        for (const button of config.buttons) {
          const el = document.getElementById("key-" + CSS.escape(button.name));
          if (el) el.classList.toggle("active", !!state.pressed[button.name]);
        }
        renderDevice();
      }

      window.addEventListener("keydown", event => {
        const button = keyToButton.get(event.key) || keyToButton.get(event.key.toLowerCase());
        if (!button || heldKeys.has(event.key)) return;
        event.preventDefault();
        heldKeys.add(event.key);
        send("down", button, event.key);
      });

      window.addEventListener("keyup", event => {
        const button = keyToButton.get(event.key) || keyToButton.get(event.key.toLowerCase());
        if (!button) return;
        event.preventDefault();
        heldKeys.delete(event.key);
        send("up", button, event.key);
      });

      load();
    </script>
  </body>
</html>`
}
