package safety

import "testing"

func TestAllowMatch(t *testing.T) {
	cases := []struct {
		p, cmd string
		want   bool
	}{
		{"systemctl status *", "systemctl status nginx", true},
		{"systemctl status *", "systemctl  status   nginx.service", true},
		{"systemctl status *", "systemctl restart nginx", false},
		{"systemctl status *", "systemctl status nginx; rm -rf /", false},
		{"systemctl status *", "systemctl status $(id)", false},
		{"systemctl status *", "systemctl status x | sh", false},
		{"systemctl status *", "systemctl status x > /etc/passwd", false},
		{"apt list *", "apt list --upgradable", true},
		{"df -h", "df -h", true},
		{"df -h", "df -h /", false},
		{"* status", "systemctl status", false}, // muss mit einem festen Wort beginnen
		{"*", "ls", false},
		{"docker logs * --tail *", "docker logs web --tail 50", true},
	}
	for _, c := range cases {
		if got := AllowMatch(c.p, c.cmd); got != c.want {
			t.Errorf("AllowMatch(%q, %q) = %v, want %v", c.p, c.cmd, got, c.want)
		}
	}
}

func TestAllowSuggest(t *testing.T) {
	for cmd, want := range map[string]string{
		"systemctl status nginx":       "systemctl status *",
		"sudo systemctl restart nginx": "sudo systemctl restart *",
		"ls -la /var/log":              "ls *",
		"uptime":                       "uptime",
		"df -h":                        "df -h",
	} {
		if got := AllowSuggest(cmd); got != want {
			t.Errorf("AllowSuggest(%q) = %q, want %q", cmd, got, want)
		}
	}
}
