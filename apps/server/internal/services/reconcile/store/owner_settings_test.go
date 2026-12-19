package store_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/db/cctest"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/option"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/kernel/workflow"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/settings"
	"github.com/O-Marsters-1997/command-center/apps/server/internal/spend"
)

var exportOption = cmp.Exporter(func(reflect.Type) bool { return true })

func TestStore_OwnerSettings(t *testing.T) {
	t.Parallel()
	dsn := cctest.DSN(t)
	store := openStoreAt(t, dsn)
	db := openRawDB(t, dsn)
	now := time.Date(2026, 10, 13, 12, 0, 0, 0, time.UTC)

	got, err := store.OwnerSettings(t.Context())
	if err != nil {
		t.Fatalf("OwnerSettings: %v", err)
	}
	if diff := cmp.Diff(settings.Owner{}, got, exportOption); diff != "" {
		t.Errorf("OwnerSettings() with no row mismatch (-want +got):\n%s", diff)
	}

	want := settings.Owner{MaxAgents: option.Some(4)}
	if err := store.SaveOwnerSettings(t.Context(), want, now); err != nil {
		t.Fatalf("SaveOwnerSettings: %v", err)
	}
	if got, err = store.OwnerSettings(t.Context()); err != nil {
		t.Fatalf("OwnerSettings: %v", err)
	}
	if diff := cmp.Diff(want, got, exportOption); diff != "" {
		t.Errorf("OwnerSettings() after save mismatch (-want +got):\n%s", diff)
	}

	want = settings.Owner{SpendLimit5h: option.Some(80)}
	if err := store.SaveOwnerSettings(t.Context(), want, now); err != nil {
		t.Fatalf("SaveOwnerSettings: %v", err)
	}
	if got, err = store.OwnerSettings(t.Context()); err != nil {
		t.Fatalf("OwnerSettings: %v", err)
	}
	if diff := cmp.Diff(want, got, exportOption); diff != "" {
		t.Errorf("OwnerSettings() spend limit mismatch (-want +got):\n%s", diff)
	}

	want = settings.Owner{FollowUpModel: option.Some("opus"), FollowUpEffort: option.Some(workflow.EffortMedium)}
	if err := store.SaveOwnerSettings(t.Context(), want, now); err != nil {
		t.Fatalf("SaveOwnerSettings: %v", err)
	}
	if got, err = store.OwnerSettings(t.Context()); err != nil {
		t.Fatalf("OwnerSettings: %v", err)
	}
	if diff := cmp.Diff(want, got, exportOption); diff != "" {
		t.Errorf("OwnerSettings() follow-up defaults mismatch (-want +got):\n%s", diff)
	}

	want = settings.Owner{Plan: option.Some(spend.Max5x)}
	if err := store.SaveOwnerSettings(t.Context(), want, now); err != nil {
		t.Fatalf("SaveOwnerSettings: %v", err)
	}
	if got, err = store.OwnerSettings(t.Context()); err != nil {
		t.Fatalf("OwnerSettings: %v", err)
	}
	if diff := cmp.Diff(want, got, exportOption); diff != "" {
		t.Errorf("OwnerSettings() plan mismatch (-want +got):\n%s", diff)
	}

	want = settings.Owner{MaxCommands: option.Some(2)}
	if err := store.SaveOwnerSettings(t.Context(), want, now); err != nil {
		t.Fatalf("SaveOwnerSettings: %v", err)
	}
	if got, err = store.OwnerSettings(t.Context()); err != nil {
		t.Fatalf("OwnerSettings: %v", err)
	}
	if diff := cmp.Diff(want, got, exportOption); diff != "" {
		t.Errorf("OwnerSettings() after replacing the row mismatch (-want +got):\n%s", diff)
	}

	tests := []struct {
		name, stmt, constraint string
	}{
		{"max_agents above 12", "UPDATE owner_settings SET max_agents = 13", "owner_settings_max_agents_check"},
		{"max_commands above 6", "UPDATE owner_settings SET max_commands = 7", "owner_settings_max_commands_check"},
		{
			"spend_limit_5h above 100",
			"UPDATE owner_settings SET spend_limit_5h = 101",
			"owner_settings_spend_limit_5h_check",
		},
		{
			"followup_effort outside the four",
			"UPDATE owner_settings SET followup_effort = 'extreme'",
			"owner_settings_followup_effort_check",
		},
		{
			"subscription_plan outside the three",
			"UPDATE owner_settings SET subscription_plan = 'Team'",
			"owner_settings_subscription_plan_check",
		},
		{"max_agents below 1", "UPDATE owner_settings SET max_agents = 0", "owner_settings_max_agents_check"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := db.ExecContext(t.Context(), tt.stmt)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.ConstraintName != tt.constraint {
				t.Errorf("%s: err = %v, want check %s", tt.stmt, err, tt.constraint)
			}
		})
	}
}
