package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/DIYgod/pinky/internal/api"
	"github.com/DIYgod/pinky/internal/awake"
	"github.com/DIYgod/pinky/internal/demo"
	"github.com/DIYgod/pinky/internal/driver"
	"github.com/DIYgod/pinky/internal/gateway"
	"github.com/DIYgod/pinky/internal/mcp"
	"github.com/DIYgod/pinky/internal/policy"
	"github.com/DIYgod/pinky/internal/secret"
	"github.com/DIYgod/pinky/internal/tailnet"
	"github.com/DIYgod/pinky/internal/telemetry"
	"github.com/DIYgod/pinky/internal/update"
	"github.com/DIYgod/pinky/internal/webmirror"
	"github.com/DIYgod/pinky/ui"
)

func runDaemon(args []string) error {
	fs := flag.NewFlagSet("pinky daemon", flag.ContinueOnError)
	var c gatewayConfig
	c.flags(fs)
	verbose := fs.Bool("v", false, "log debug messages")
	noUpdates := fs.Bool("no-update-check", false, "do not look for new versions of Pinky")
	httpAddr := fs.String("http", "", `also serve MCP over Streamable HTTP at this address, such as "`+ui.DefaultRemoteAddr+`"; each request needs the agent token (`+"`pinky token`"+`)`)
	mirror := fs.Bool("mirror", false, "also show the phones in a web browser at "+webmirror.URL()+"; its secret link is printed to a terminal only")
	mirrorControl := fs.Bool("mirror-control", false, "with --mirror, also let the browser use the phones; the control link is printed to a terminal only")
	if err := fs.Parse(args); err != nil {
		return flagError(err)
	}
	c.Log = newLogger(os.Stderr, *verbose)
	if dirs, err := api.DefaultDirs(); err == nil && dirs.Ensure() == nil {
		crashes := captureCrashes(dirs, "daemon", c.Log)
		// Not a plain Stop: a panic runs deferred calls, and a Stop removed the
		// crash file before the runtime wrote the panic to it.
		defer func() { crashes.Exit(recover()) }()
		c.Crashes = crashes
	}

	rg, err := startGateway(c)
	if err != nil {
		return err
	}
	// Once the gateway has closed, as the app's settings say then.
	var restarting bool
	defer func() {
		s := loadSettings(filepath.Join(rg.Dirs.Config, "settings.json"), c.Log)
		stopADBAtQuit(s.StopADBOnQuit, c.Fake, restarting, c.Log)
	}()
	defer rg.Close()
	// Agents' copies of Pinky's skill follow this version.
	go refreshSkills(c.Log)
	// Recording and its folder, retention, iPhones over Wi-Fi and usage statistics follow
	// the app's settings, when there are any.
	s := loadSettings(filepath.Join(rg.Dirs.Config, "settings.json"), c.Log)
	if err := rg.G.SetRecordingsDir(s.RecordingsDir); err != nil {
		c.Log.Warn("settings: recordings folder", "err", err)
	}
	rg.G.SetRecording(s.Record)
	rg.G.SetSmallerRecordings(s.SmallerRecordings)
	rg.G.SetRetention(s.KeepDays)
	rg.G.SetWiFi(s.IOSWiFi)
	tctx, tstop := context.WithCancel(context.Background())
	defer tstop()
	tel := startTelemetry(tctx, rg, c.Crashes, s, "daemon", c.Fake, c.Log)
	defer tel.Close()
	if !c.Fake {
		// The computer stays awake as for the app (awake.go); fake phones
		// need none of that.
		actx, astop := context.WithCancel(context.Background())
		adone := make(chan struct{})
		go func() {
			defer close(adone)
			keepDaemonAwake(actx, rg.G, s.KeepAwakeAway, awake.Hold, c.Log)
		}()
		defer func() { astop(); <-adone }()
	}
	if *httpAddr != "" {
		if err := rg.Remote.Set(true, *httpAddr); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "MCP over HTTP at %s\n", rg.Remote.URL())
	}
	if *mirror {
		if err := rg.Mirror.Set(true); err != nil {
			return err
		}
		rg.Mirror.SetControl(*mirrorControl)
		printMirrorLinks(os.Stderr, rg.Mirror.Server)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	rg.srv.Quit = stop
	// The app takes over from a daemon when the person opens it.
	rg.srv.Kind = api.KindDaemon
	upd := newUpdater(rg.Dirs, c.Log)
	if err := startedUpdate(upd, c.Log).Confirm(); err != nil {
		c.Log.Warn("update: confirm", "err", err)
	}
	if !*noUpdates {
		go daemonUpdates(ctx, upd, c.Log)
	}
	err = rg.Serve(ctx)
	restarting = update.Restarting(rg.Dirs.Config)
	c.Log.Info("gateway stopping")
	return err
}

// gatewayConfig is what the daemon and the app share.
type gatewayConfig struct {
	Fake            bool
	ApprovalTimeout time.Duration
	IdleTimeout     time.Duration
	NoScreenshots   bool
	Log             *slog.Logger
	// PIN hands out a phone's saved PIN for unlocking from the computer;
	// nil turns that off (the daemon has no one to confirm it).
	PIN func(ctx context.Context, deviceID string) (string, error)
	// Crashes is the process's crash capture, for usage statistics.
	Crashes *telemetry.Crashes
}

func (c *gatewayConfig) flags(fs *flag.FlagSet) {
	fs.BoolVar(&c.Fake, "fake", false, "use scripted fake phones; their history goes to a separate folder")
	fs.DurationVar(&c.ApprovalTimeout, "approval-timeout", 60*time.Second, "how long the person has to answer an approval")
	fs.DurationVar(&c.IdleTimeout, "idle-timeout", 10*time.Minute, "end a lease after this long without calls")
	fs.BoolVar(&c.NoScreenshots, "no-screenshots", false, "do not store before and after screenshots of each step")
}

func newLogger(w *os.File, verbose bool) *slog.Logger {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}

// runningGateway is a gateway with its socket, ready to serve agents and
// clients.
type runningGateway struct {
	Dirs    api.Dirs
	DataDir string
	Policy  *policy.Engine
	G       *gateway.Gateway
	// Remote serves MCP over HTTP while remote agents are on.
	Remote *remoteAgents
	// MCP serves agents, over the socket and HTTP.
	MCP *mcp.Server
	// Mirror shows the phones in a web browser while the web mirror is on.
	Mirror *webMirror

	ln  net.Listener
	srv *api.Server
	log *slog.Logger
}

// startGateway takes the per-user socket, loads the rules and starts the
// gateway with real or fake phones.
func startGateway(c gatewayConfig) (*runningGateway, error) {
	log := c.Log
	dirs, err := api.DefaultDirs()
	if err != nil {
		return nil, err
	}
	ln, err := api.Listen(dirs)
	if err != nil {
		var running *api.RunningError
		if errors.As(err, &running) {
			return nil, err
		}
		return nil, fmt.Errorf("listen on %s: %w", dirs.Socket(), err)
	}
	pol, err := policy.Load(dirs.Rules(), dirs.Apps())
	if err != nil {
		ln.Close()
		return nil, fmt.Errorf("rules: %w", err)
	}
	var providers []driver.Provider
	dataDir := dirs.Data
	if c.Fake {
		providers, _ = demo.World()
		for cat, e := range demo.PolicyApps() {
			pol.AddApps(cat, e)
		}
		dataDir = filepath.Join(dirs.Data, "fake")
	} else {
		providers = realProviders(log)
		if len(providers) == 0 {
			log.Warn("no device provider could start (adb server, usbmuxd); start an iOS Simulator or Android emulator from the app's Add phone, or use --fake to try Pinky with fake phones")
		}
	}

	g, err := gateway.New(gateway.Options{
		Providers: providers, DataDir: dataDir, Policy: pol, Logger: log,
		ApprovalTimeout: c.ApprovalTimeout, IdleTimeout: c.IdleTimeout, NoScreenshots: c.NoScreenshots,
		// Fake phones cannot hurt anything, so agents need no first approval
		// and socket clients may answer approvals (for scripted tests).
		TrustNewAgents: c.Fake,
		PIN:            c.PIN,
		TrafficKeys:    trafficKeys(c.Fake),
		TrafficTailnet: trafficTailnet(c.Fake),
	})
	if err != nil {
		ln.Close()
		return nil, err
	}
	tok, err := api.EnsureToken(dirs.TokenFile())
	if err != nil {
		g.Close()
		ln.Close()
		return nil, fmt.Errorf("agent token: %w", err)
	}
	m := mcp.New(g, version)
	srv := &api.Server{Gateway: g, MCP: m, Token: tok, Trusted: c.Fake, Version: version, Log: log}
	log.Info("gateway ready", "socket", dirs.Socket(), "data", dataDir, "devices", len(g.Devices()), "fake", c.Fake, "pid", os.Getpid())
	// Pinky runs again, however it started (quitmark.go).
	gatewayUp(dirs, c.Fake, log)
	return &runningGateway{Dirs: dirs, DataDir: dataDir, Policy: pol, G: g, Remote: newRemoteAgents(m, tok, log), MCP: m,
		Mirror: newWebMirror(g, log), ln: ln, srv: srv, log: log}, nil
}

// Serve answers agents and clients on the socket until ctx ends.
func (r *runningGateway) Serve(ctx context.Context) error {
	return r.srv.Serve(ctx, r.ln)
}

// Close stops the gateway and releases the socket.
func (r *runningGateway) Close() {
	if r.Remote != nil {
		r.Remote.Close()
	}
	if r.Mirror != nil {
		r.Mirror.Close()
	}
	r.G.Close()
	r.ln.Close()
}

// trafficKeys is where Pinky keeps its traffic certificate's private key:
// the keychain on macOS; elsewhere, and for fake phones, a file in the
// data folder that only this user reads (docs/notes/traffic-capture.md).
// trafficTailnet reads Tailscale on this computer, so the traffic proxy
// takes a phone at a Tailscale address only when it is a peer; fake
// phones have none.
func trafficTailnet(fake bool) func(context.Context) (tailnet.Status, error) {
	if fake {
		return nil
	}
	return tailnet.Read
}

func trafficKeys(fake bool) secret.Store {
	if fake || runtime.GOOS != "darwin" || !secret.Supported(secret.System()) {
		return nil
	}
	return secret.System()
}
