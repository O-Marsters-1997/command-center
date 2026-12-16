package server

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/adapter/command"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/config"
)

const ServiceLabel = "dev.command-centre.daemon"

type Service struct {
	Label     string
	Binary    string // the installed ccx, absolute
	PlistPath string // ~/Library/LaunchAgents/<Label>.plist
	LogPath   string // <data dir>/state/daemon.log
	Exec      command.Executor
}

func NewService(env Env) (Service, error) {
	binary, err := os.Executable()
	if err != nil {
		return Service{}, fmt.Errorf("find ccx binary: %w", err)
	}
	dataDir, err := config.ResolveDataDir(env)
	if err != nil {
		return Service{}, fmt.Errorf("resolve data dir: %w", err)
	}
	return Service{
		Label:     ServiceLabel,
		Binary:    binary,
		PlistPath: filepath.Join(env.Home, "Library", "LaunchAgents", ServiceLabel+".plist"),
		LogPath:   filepath.Join(dataDir, "state", "daemon.log"),
		Exec:      command.OutputWithin,
	}, nil
}

func (s Service) Installed() bool {
	_, err := os.Stat(s.PlistPath)
	return err == nil
}

func (s Service) Install(ctx context.Context) error {
	plist, err := s.plist()
	if err != nil {
		return err
	}
	for _, dir := range []string{filepath.Dir(s.PlistPath), filepath.Dir(s.LogPath)} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}
	if err := os.WriteFile(s.PlistPath, plist, 0o644); err != nil {
		return fmt.Errorf("write plist: %w", err)
	}
	return s.Restart(ctx)
}

func (s Service) Start(ctx context.Context) error {
	return s.launchctl(ctx, "bootstrap", s.domain(), s.PlistPath)
}

func (s Service) Stop(ctx context.Context) error {
	return s.launchctl(ctx, "bootout", s.target())
}

func (s Service) Restart(ctx context.Context) error {
	if s.launchctl(ctx, "print", s.target()) == nil {
		if err := s.Stop(ctx); err != nil {
			return err
		}
	}
	return s.Start(ctx)
}

func (s Service) domain() string { return "gui/" + strconv.Itoa(os.Getuid()) }

func (s Service) target() string { return s.domain() + "/" + s.Label }

func (s Service) launchctl(ctx context.Context, args ...string) error {
	if _, err := s.Exec(ctx, command.DefaultTimeout, "", "launchctl", args...); err != nil {
		return fmt.Errorf("launchctl %s: %w", args[0], err)
	}
	return nil
}

func (s Service) plist() ([]byte, error) {
	var out bytes.Buffer
	if err := plistTemplate.Execute(&out, s); err != nil {
		return nil, fmt.Errorf("render plist: %w", err)
	}
	return out.Bytes(), nil
}

func xmlEscape(v string) (string, error) {
	var b strings.Builder
	err := xml.EscapeText(&b, []byte(v))
	return b.String(), err
}

var plistTemplate = template.Must(template.New("plist").Funcs(template.FuncMap{"esc": xmlEscape}).Parse(plistSource))

const plistSource = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>{{esc .Label}}</string>
<key>ProgramArguments</key><array><string>{{esc .Binary}}</string><string>serve</string></array>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><true/>
<key>StandardOutPath</key><string>{{esc .LogPath}}</string>
<key>StandardErrorPath</key><string>{{esc .LogPath}}</string>
</dict></plist>
`
