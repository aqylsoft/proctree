// Package category provides process categorization logic.
package category

import "strings"

// Category represents a process category type.
type Category int

const (
	Overview Category = iota
	All
	System
	Docker
	Browsers
	Dev
	Other
	Count
)

// String returns the human-readable name of the category.
func (c Category) String() string {
	return [...]string{"Overview", "All", "System", "Docker", "Browsers", "Dev", "Other"}[c]
}

// Categorize determines the category of a process based on its name.
func Categorize(name string) Category {
	lower := strings.ToLower(name)

	systemPatterns := []string{
		"systemd", "init", "kthread", "kernel", "udev", "dbus",
		"polkit", "cron", "sshd", "login", "getty", "journal",
		"network", "bluetooth", "pulseaudio", "pipewire", "gdm",
		"lightdm", "xorg", "wayland", "gnome-shell", "kwin",
		"plasmashell", "snapd", "cupsd", "avahi",
	}
	for _, p := range systemPatterns {
		if strings.Contains(lower, p) {
			return System
		}
	}

	dockerPatterns := []string{
		"docker", "containerd", "podman", "runc", "cri-o",
		"buildkit", "kubectl", "kubelet", "kube-proxy",
	}
	for _, p := range dockerPatterns {
		if strings.Contains(lower, p) {
			return Docker
		}
	}

	browserPatterns := []string{
		"chrome", "chromium", "firefox", "safari", "edge",
		"opera", "brave", "vivaldi", "webkit", "electron",
	}
	for _, p := range browserPatterns {
		if strings.Contains(lower, p) {
			return Browsers
		}
	}

	devPatterns := []string{
		"node", "npm", "yarn", "python", "python3", "pip",
		"go", "golang", "rust", "cargo", "java", "javac",
		"code", "vscode", "nvim", "vim", "emacs", "idea",
		"goland", "pycharm", "webstorm", "git", "gh",
		"make", "cmake", "gcc", "clang", "ruby", "rails",
		"php", "composer", "dotnet", "mono", "swift",
	}
	for _, p := range devPatterns {
		if strings.Contains(lower, p) {
			return Dev
		}
	}

	return Other
}
