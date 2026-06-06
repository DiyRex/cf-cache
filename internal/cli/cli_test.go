package cli

import "testing"

func TestNormalizeURLs(t *testing.T) {
	tests := []struct {
		name     string
		in       []string
		wantHost string
		wantURLs []string
		wantErr  bool
	}{
		{
			name:     "single url with scheme",
			in:       []string{"https://zeus.zuselab.dev"},
			wantHost: "zeus.zuselab.dev",
			wantURLs: []string{"https://zeus.zuselab.dev"},
		},
		{
			name:     "bare host gets https",
			in:       []string{"zeus.zuselab.dev"},
			wantHost: "zeus.zuselab.dev",
			wantURLs: []string{"https://zeus.zuselab.dev"},
		},
		{
			name:     "multiple same-host paths",
			in:       []string{"https://a.example.com/x.css", "https://a.example.com/y.js"},
			wantHost: "a.example.com",
			wantURLs: []string{"https://a.example.com/x.css", "https://a.example.com/y.js"},
		},
		{
			name:    "mixed hosts rejected",
			in:      []string{"https://a.example.com", "https://b.example.com"},
			wantErr: true,
		},
		{
			name:    "control char rejected",
			in:      []string{"https://exa\x7fmple.com"},
			wantErr: true,
		},
		{
			name:    "empty host rejected",
			in:      []string{"https:///just/a/path"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			urls, host, err := normalizeURLs(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got host=%q urls=%v", host, urls)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if host != tt.wantHost {
				t.Errorf("host = %q, want %q", host, tt.wantHost)
			}
			if len(urls) != len(tt.wantURLs) {
				t.Fatalf("urls = %v, want %v", urls, tt.wantURLs)
			}
			for i := range urls {
				if urls[i] != tt.wantURLs[i] {
					t.Errorf("urls[%d] = %q, want %q", i, urls[i], tt.wantURLs[i])
				}
			}
		})
	}
}
