// Copyright VirtualTam 2022, 2026
// SPDX-License-Identifier: MIT

package command

import (
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"

	"github.com/virtualtam/sparklemuffin/internal/repository/postgresql/pgbase"
)

func TestMigrateCommand(t *testing.T) {
	cases := []struct {
		tname       string
		dbVersion   string
		wantVersion uint
	}{
		// nominal cases
		{
			tname: "empty database, latest version",
		},
		{
			tname:       "empty database, specific version",
			dbVersion:   "13",
			wantVersion: 13,
		},
	}

	for _, tc := range cases {
		t.Run(tc.tname, func(t *testing.T) {
			pool, migrater := pgbase.CreateTestDatabaseAndMigrater(t)
			databaseURI = pool.Config().ConnString()

			cmd := NewMigrateCommand()
			if tc.dbVersion != "" {
				if err := cmd.Flags().Set("db-version", tc.dbVersion); err != nil {
					t.Fatalf("failed to set db-version flag: %q", err)
				}
			}

			if err := cmd.RunE(cmd, nil); err != nil {
				t.Fatalf("want no error, got %q", err)
			}

			if tc.wantVersion == 0 {
				if err := migrater.Up(); !errors.Is(err, migrate.ErrNoChange) {
					t.Errorf("want database schema at the latest version, got %q", err)
				}
				return
			}

			version, _, err := migrater.Version()
			if err != nil {
				t.Fatalf("failed to retrieve database schema version: %q", err)
			}
			if version != tc.wantVersion {
				t.Errorf("want database schema version %d, got %d", tc.wantVersion, version)
			}
		})
	}
}
