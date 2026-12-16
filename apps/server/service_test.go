package server_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/command-center/apps/server"
)

type launchctl struct {
	calls  []string
	loaded bool
}

func (l *launchctl) exec(_ context.Context, _ time.Duration, _, name string, args ...string) ([]byte, error) {
	l.calls = append(l.calls, name+" "+strings.Join(args, " "))
	if args[0] == "print" && !l.loaded {
		return nil, errors.New("not loaded")
	}
	return nil, nil
}

func newService(t *testing.T, l *launchctl) server.Service {
	t.Helper()
	dir := t.TempDir()
	return server.Service{
		Label:     server.ServiceLabel,
		Binary:    "/bin/ccx&",
		PlistPath: filepath.Join(dir, "LaunchAgents", server.ServiceLabel+".plist"),
		LogPath:   filepath.Join(dir, "state", "daemon.log"),
		Exec:      l.exec,
	}
}

func TestService_Install(t *testing.T) {
	t.Parallel()
	l := &launchctl{}
	s := newService(t, l)

	if err := s.Install(t.Context()); err != nil {
		t.Fatal(err)
	}

	plist, err := os.ReadFile(s.PlistPath)
	if err != nil {
		t.Fatal(err)
	}
	wants := []string{"<string>/bin/ccx&amp;</string>", "<string>serve</string>", "<key>KeepAlive</key><true/>", s.LogPath}
	for _, want := range wants {
		if !strings.Contains(string(plist), want) {
			t.Errorf("plist missing %q:\n%s", want, plist)
		}
	}
	domain := "gui/" + strconv.Itoa(os.Getuid())
	want := []string{
		"launchctl print " + domain + "/" + server.ServiceLabel,
		"launchctl bootstrap " + domain + " " + s.PlistPath,
	}
	if diff := cmp.Diff(want, l.calls); diff != "" {
		t.Errorf("launchctl calls (-want +got):\n%s", diff)
	}
}

func TestService_Restart(t *testing.T) {
	t.Parallel()
	l := &launchctl{loaded: true}
	s := newService(t, l)

	if err := s.Restart(t.Context()); err != nil {
		t.Fatal(err)
	}

	var verbs []string
	for _, c := range l.calls {
		verbs = append(verbs, strings.Fields(c)[1])
	}
	if diff := cmp.Diff([]string{"print", "bootout", "bootstrap"}, verbs); diff != "" {
		t.Errorf("launchctl verbs (-want +got):\n%s", diff)
	}
}

func TestService_Stop(t *testing.T) {
	t.Parallel()
	l := &launchctl{}
	s := newService(t, l)

	if err := s.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}

	if len(l.calls) != 1 || !strings.HasPrefix(l.calls[0], "launchctl bootout gui/") {
		t.Errorf("calls = %q", l.calls)
	}
}
