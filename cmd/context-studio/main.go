package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/seyalco/ConTeXt-Studio/internal/app"
	"github.com/seyalco/ConTeXt-Studio/internal/build"
	"github.com/seyalco/ConTeXt-Studio/internal/cli"
	"github.com/seyalco/ConTeXt-Studio/internal/server"
	"github.com/seyalco/ConTeXt-Studio/web"
)

func isLoopback(bind string) bool {
	if strings.EqualFold(bind, "localhost") {
		return true
	}
	ip := net.ParseIP(bind)
	return ip != nil && ip.IsLoopback()
}

func browseURL(bind string, port int) string {
	host := bind
	if ip := net.ParseIP(bind); bind == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, strconv.Itoa(port))
}

func startBrowserCommand(target string) (*exec.Cmd, error) {
	switch runtime.GOOS {
	case "darwin":
		cmd := exec.Command("open", target)
		return cmd, cmd.Start()
	case "windows":
		cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
		return cmd, cmd.Start()
	default:
		candidates := [][]string{
			{"xdg-open", target},
			{"kde-open", target},
			{"gio", "open", target},
		}
		var lastErr error
		for _, argv := range candidates {
			bin, err := exec.LookPath(argv[0])
			if err != nil {
				lastErr = err
				continue
			}
			cmd := exec.Command(bin, argv[1:]...)
			if err := cmd.Start(); err == nil {
				return cmd, nil
			} else {
				lastErr = err
			}
		}
		if lastErr == nil {
			lastErr = errors.New("no desktop URL opener found (xdg-open, kde-open, gio)")
		}
		return nil, lastErr
	}
}

func openURL(target string) error {
	_, err := startBrowserCommand(target)
	return err
}

// openURLAndWait starts the browser opener and waits briefly so desktop helpers
// like xdg-open / kde-open finish handing off the URL before this process exits.
func openURLAndWait(target string) error {
	cmd, err := startBrowserCommand(target)
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(2 * time.Second):
		// Opener stayed alive (e.g. launched a fresh browser directly); detach cleanly.
		return nil
	}
}

// probeRunningStudio checks whether a ConTeXt Studio instance is already
// listening at baseURL by querying GET /api/health.
func probeRunningStudio(baseURL string) bool {
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get(strings.TrimRight(baseURL, "/") + "/api/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var payload struct {
		Status string `json:"status"`
		App    string `json:"app"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false
	}
	return payload.Status == "ok" && (payload.App == "" || payload.App == "context-studio")
}

// listenForServe binds bind:port, or when openBrowser is enabled on loopback:
//   - detects an already-running ConTeXt Studio instance (returning alreadyRunning=true),
//   - or falls back to an ephemeral loopback port if an unrelated app holds the default port.
func listenForServe(bind string, port int, openBrowser, customPort bool) (listener net.Listener, actualAuthority string, actualPort int, alreadyRunning bool, err error) {
	authority := net.JoinHostPort(bind, strconv.Itoa(port))
	ln, listenErr := net.Listen("tcp", authority)
	if listenErr == nil {
		return ln, authority, port, false, nil
	}
	if !openBrowser || !isLoopback(bind) {
		return nil, "", 0, false, listenErr
	}
	if probeRunningStudio(browseURL(bind, port)) {
		return nil, authority, port, true, nil
	}
	if customPort {
		return nil, "", 0, false, listenErr
	}
	fallback, fbErr := net.Listen("tcp", net.JoinHostPort(bind, "0"))
	if fbErr != nil {
		return nil, "", 0, false, listenErr
	}
	tcpAddr, ok := fallback.Addr().(*net.TCPAddr)
	if !ok {
		_ = fallback.Close()
		return nil, "", 0, false, listenErr
	}
	return fallback, net.JoinHostPort(bind, strconv.Itoa(tcpAddr.Port)), tcpAddr.Port, false, nil
}

// openAppWindow opens the graphical installer/uninstaller in a dedicated
// frameless browser app window when a Chromium-family browser is available,
// falling back gracefully to the system's default browser.
func openAppWindow(target string) error {
	if runtime.GOOS == "linux" {
		for _, candidate := range []string{"chromium-browser", "chromium", "google-chrome", "google-chrome-stable", "brave-browser", "microsoft-edge"} {
			if path, err := exec.LookPath(candidate); err == nil {
				cmd := exec.Command(path, "--app="+target, "--window-size=940,780", "--class=context-studio-installer")
				if cmd.Start() == nil {
					return nil
				}
			}
		}
	}
	return openURL(target)
}

func isTTY() bool {
	info, err := os.Stdin.Stat()
	return err == nil && (info.Mode()&os.ModeCharDevice) != 0
}

func resolveAuthPath(projectsDir, primary, legacy string) string {
	primaryPath := filepath.Join(projectsDir, primary)
	if _, err := os.Stat(primaryPath); err == nil {
		return primaryPath
	}
	legacyPath := filepath.Join(projectsDir, legacy)
	if _, err := os.Stat(legacyPath); err == nil {
		return legacyPath
	}
	return primaryPath
}

func runServe(args []string) error {
	defaultRoot, legacy, err := cli.DefaultProjectsRoot()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	projectsDir := fs.String("projects-dir", cli.Env("CONTEXT_STUDIO_PROJECTS", "CONTEXT_LAB_PROJECTS", defaultRoot), "Folder containing independent ConTeXt Studio projects")
	openFlag := fs.Bool("open", false, "Open the studio in the default browser once the server is listening")
	if err := fs.Parse(args); err != nil {
		return err
	}
	openBrowser := *openFlag
	customPort := strings.TrimSpace(os.Getenv("CONTEXT_STUDIO_PORT")) != "" || strings.TrimSpace(os.Getenv("CONTEXT_LAB_PORT")) != ""
	portStr := cli.Env("CONTEXT_STUDIO_PORT", "CONTEXT_LAB_PORT", "3321")
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return errors.New("CONTEXT_STUDIO_PORT must be between 1 and 65535")
	}
	bind := cli.Env("CONTEXT_STUDIO_BIND", "CONTEXT_LAB_BIND", "127.0.0.1")
	if bind == "" {
		bind = "127.0.0.1"
	}
	exposed := !isLoopback(bind)
	authEnv := cli.Env("CONTEXT_STUDIO_AUTH", "CONTEXT_LAB_AUTH", "")
	authRequired := exposed || authEnv == "1"
	listener, authority, actualPort, alreadyRunning, err := listenForServe(bind, port, openBrowser, customPort)
	if err != nil {
		return err
	}
	if alreadyRunning {
		page := browseURL(bind, actualPort)
		log.Printf("ConTeXt Studio is already running at %s; opening browser", page)
		if err := openURLAndWait(page); err != nil {
			return fmt.Errorf("ConTeXt Studio is already running at %s, but cannot open browser: %w", page, err)
		}
		return nil
	}
	port = actualPort
	defer listener.Close()

	image := cli.Env("CONTEXT_STUDIO_IMAGE", "CONTEXT_LAB_IMAGE", "")
	runner := build.NewCompiler(*projectsDir, image)
	projects, err := app.OpenProjects(*projectsDir, legacy, runner)
	if err != nil {
		return err
	}
	origin := cli.Env("CONTEXT_STUDIO_DEV_ORIGIN", "CONTEXT_LAB_DEV_ORIGIN", "")
	if origin != "" && origin != "http://127.0.0.1:5173" {
		return errors.New("CONTEXT_STUDIO_DEV_ORIGIN must be http://127.0.0.1:5173")
	}

	var opts []server.Option
	opts = append(opts, server.WithProjectsRoot(*projectsDir))
	if authRequired {
		tlsOn := cli.Env("CONTEXT_STUDIO_TLS", "CONTEXT_LAB_TLS", "") == "1"
		layer, err := server.NewAuth(
			resolveAuthPath(*projectsDir, ".context-studio-auth.json", ".context-lab-auth.json"),
			resolveAuthPath(*projectsDir, ".context-studio-audit.log", ".context-lab-audit.log"),
			true,
			tlsOn,
		)
		if err != nil {
			return fmt.Errorf("cannot start with authentication: %w", err)
		}
		opts = append(opts, server.WithAuth(layer))
		if host := cli.Env("CONTEXT_STUDIO_HOST", "CONTEXT_LAB_HOST", ""); host != "" {
			opts = append(opts, server.WithPublicNames(host))
		} else {
			opts = append(opts, server.WithPublicNames())
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	httpServer := &http.Server{
		Handler:           server.NewProjects(projects, web.Files(), authority, origin, opts...),
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	done := make(chan error, 1)
	go func() { done <- httpServer.Serve(listener) }()
	log.Printf("ConTeXt Studio: http://%s", authority)
	if authRequired {
		log.Printf("Sign-in is required (first run opens administrator setup)")
	}
	if openBrowser {
		page := browseURL(bind, port)
		go func() {
			time.Sleep(300 * time.Millisecond)
			if err := openURL(page); err != nil {
				log.Printf("Cannot open a browser (%v); open %s yourself", err, page)
			}
		}()
	}
	listing, _ := projects.List()
	log.Printf("Projects folder: %s", listing.Root)
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		if err = httpServer.Shutdown(shutdown); err != nil {
			_ = httpServer.Close()
		}
	}
	return nil
}

func runInstaller(args []string) error {
	defaultRoot, legacy, err := cli.DefaultProjectsRoot()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("installer", flag.ContinueOnError)
	projectsDir := fs.String("projects-dir", cli.Env("CONTEXT_STUDIO_PROJECTS", "CONTEXT_LAB_PROJECTS", defaultRoot), "Folder containing independent ConTeXt Studio projects")
	uninstallTab := fs.Bool("uninstall", false, "Open directly on the Uninstall tab")
	noOpen := fs.Bool("no-open", false, "Print the graphical installer URL without opening a window")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// Try the standard port first so clicking "Launch ConTeXt Studio" works smoothly;
	// fall back to an ephemeral loopback port if Studio is already running.
	listener, err := net.Listen("tcp", "127.0.0.1:3321")
	if err != nil {
		listener, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}
	defer listener.Close()
	authority := listener.Addr().String()
	image := cli.Env("CONTEXT_STUDIO_IMAGE", "CONTEXT_LAB_IMAGE", "")
	runner := build.NewCompiler(*projectsDir, image)
	projects, err := app.OpenProjects(*projectsDir, legacy, runner)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	opts := []server.Option{
		server.WithProjectsRoot(*projectsDir),
		server.WithShutdown(func() {
			time.Sleep(250 * time.Millisecond)
			stop()
		}),
	}
	httpServer := &http.Server{
		Handler:           server.NewProjects(projects, web.Files(), authority, "", opts...),
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	done := make(chan error, 1)
	go func() { done <- httpServer.Serve(listener) }()

	view := "installer"
	if *uninstallTab {
		view = "uninstall"
	}
	page := "http://" + authority + "/?view=" + view
	log.Printf("ConTeXt Studio Installer: %s", page)
	if !*noOpen {
		go func() {
			time.Sleep(250 * time.Millisecond)
			if err := openAppWindow(page); err != nil {
				log.Printf("Cannot open graphical window (%v); open %s in your browser", err, page)
			}
		}()
	}

	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err = httpServer.Shutdown(shutdown); err != nil {
			_ = httpServer.Close()
		}
	}
	return nil
}

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		args = []string{"help"}
	}
	if len(args) > 0 && args[0] == "installer" {
		if err := runInstaller(args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(args) > 0 && cli.IsSubcommand(args[0]) {
		defaultRoot, legacy, err := cli.DefaultProjectsRoot()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(cli.ExitUserError)
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		code := cli.Run(ctx, cli.Config{
			ProjectsDir: cli.Env("CONTEXT_STUDIO_PROJECTS", "CONTEXT_LAB_PROJECTS", defaultRoot),
			LegacyDir:   legacy,
			Image:       cli.Env("CONTEXT_STUDIO_IMAGE", "CONTEXT_LAB_IMAGE", ""),
			In:          os.Stdin,
			Out:         os.Stdout,
			Err:         os.Stderr,
			IsTTY:       isTTY(),
		}, args)
		stop()
		os.Exit(code)
	}
	if len(args) > 0 && args[0] == "serve" {
		args = args[1:]
	}
	if err := runServe(args); err != nil {
		log.Fatal(err)
	}
}
