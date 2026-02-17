package destination

import (
	"testing"

	"github.com/magnus/granit/internal/config"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		cfg      config.Destination
		wantType string
		wantErr  bool
	}{
		{
			name: "local destination",
			cfg: config.Destination{
				Type: "local",
				Path: "/backup/path",
			},
			wantType: "*destination.LocalDestination",
			wantErr:  false,
		},
		{
			name: "ssh destination",
			cfg: config.Destination{
				Type: "ssh",
				User: "backup",
				Host: "nas.local",
				Path: "/volume1/backups",
			},
			wantType: "*destination.SSHDestination",
			wantErr:  false,
		},
		{
			name: "invalid type",
			cfg: config.Destination{
				Type: "ftp",
				Path: "/backup/path",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dest, err := New(tt.cfg)

			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err == nil {
				// Verify it implements the interface
				var _ Destination = dest

				// Verify type
				switch tt.cfg.Type {
				case "local":
					if _, ok := dest.(*LocalDestination); !ok {
						t.Errorf("New() returned wrong type, want *LocalDestination")
					}
				case "ssh":
					if _, ok := dest.(*SSHDestination); !ok {
						t.Errorf("New() returned wrong type, want *SSHDestination")
					}
				}
			}
		})
	}
}

func TestNew_InvalidType(t *testing.T) {
	cfg := config.Destination{
		Type: "ftp",
		Path: "/backup/path",
	}

	dest, err := New(cfg)

	if err == nil {
		t.Error("New() with invalid type should return error")
	}

	if dest != nil {
		t.Error("New() with invalid type should return nil destination")
	}
}
