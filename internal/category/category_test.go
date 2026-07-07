package category

import "testing"

func TestCategorize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected Category
	}{
		// System processes
		{"systemd", "systemd", System},
		{"journald", "systemd-journald", System},
		{"dbus-daemon", "dbus-daemon", System},
		{"NetworkManager", "NetworkManager", System},
		{"polkitd", "polkitd", System},

		// Docker/containers
		{"dockerd", "dockerd", Docker},
		{"containerd", "containerd", Docker},
		{"docker-proxy", "docker-proxy", Docker},
		{"kubectl", "kubectl", Docker},
		{"kubelet", "kubelet", Docker},

		// Browsers
		{"chrome", "chrome", Browsers},
		{"chromium", "chromium-browser", Browsers},
		{"firefox", "firefox", Browsers},
		{"electron", "electron", Browsers},

		// Development tools
		{"node", "node", Dev},
		{"python3", "python3", Dev},
		{"go", "go", Dev},
		{"goland", "goland", Dev},
		{"code", "code", Dev},
		{"nvim", "nvim", Dev},
		{"git", "git", Dev},

		// Other
		{"random-app", "random-app", Other},
		{"myprocess", "myprocess", Other},
		{"someservice", "someservice", Other},

		// Case insensitivity
		{"CHROME", "CHROME", Browsers},
		{"Docker", "Docker", Docker},
		{"SYSTEMD", "SYSTEMD", System},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Categorize(tt.input)
			if result != tt.expected {
				t.Errorf("Categorize(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestCategoryString(t *testing.T) {
	tests := []struct {
		cat      Category
		expected string
	}{
		{Overview, "Overview"},
		{All, "All"},
		{System, "System"},
		{Docker, "Docker"},
		{Browsers, "Browsers"},
		{Dev, "Dev"},
		{Other, "Other"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.cat.String(); got != tt.expected {
				t.Errorf("Category(%d).String() = %q, want %q", tt.cat, got, tt.expected)
			}
		})
	}
}
