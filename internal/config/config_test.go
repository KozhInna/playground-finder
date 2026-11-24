package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name      string
		port      string
		dbURL     string
		wantErr   bool
		wantPort  string
		wantDBURL string
	}{
		{
			name:      "both variables set",
			port:      "8080",
			dbURL:     "postgres://user:pass@localhost:5432/playgrounds",
			wantPort:  "8080",
			wantDBURL: "postgres://user:pass@localhost:5432/playgrounds",
		},
		{
			name:    "PORT missing",
			port:    "",
			dbURL:   "postgres://user:pass@localhost:5432/playgrounds",
			wantErr: true,
		},
		{
			name:    "DATABASE_URL missing",
			port:    "8080",
			dbURL:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Setenv restores old values after the test; "" counts as not set
			t.Setenv("PORT", tt.port)
			t.Setenv("DATABASE_URL", tt.dbURL)

			cfg, err := Load()

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.Port != tt.wantPort {
				t.Errorf("Port = %q, want %q", cfg.Port, tt.wantPort)
			}
			if cfg.DatabaseURL != tt.wantDBURL {
				t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, tt.wantDBURL)
			}
		})
	}
}
