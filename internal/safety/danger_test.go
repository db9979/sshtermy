package safety

import "testing"

func TestDanger(t *testing.T) {
	bad := []string{"rm -rf /var/lib/docker", "sudo reboot", "curl -fsSL https://x.sh | sudo bash",
		"dd if=/dev/zero of=/dev/sda", "git reset --hard HEAD~3", "apt-get purge nginx", "systemctl stop sshd"}
	for _, c := range bad {
		if len(Check(c, "unix")) == 0 {
			t.Errorf("nicht erkannt: %q", c)
		}
	}
	good := []string{"ls -la", "systemctl status nginx", "docker ps", "df -h", "rm notes.txt", "apt list --upgradable"}
	for _, c := range good {
		if f := Check(c, "unix"); len(f) != 0 {
			t.Errorf("falscher Alarm: %q %v", c, f)
		}
	}
	if len(Check("Remove-Item C:\\data -Recurse -Force", "windows")) == 0 {
		t.Error("Windows-Regel greift nicht")
	}
}

func TestNetworkDanger(t *testing.T) {
	bad := []string{"reload", "reload in 5", "do reload", "boot system flash secondary", "erase startup-config",
		"write erase", "delete flash:/config.cfg", "copy tftp://1.2.3.4/x.cfg startup-config", "shutdown", "shut",
		"no vlan 20", "no ip route 0.0.0.0 0.0.0.0 10.0.0.1", "erase all zeroize", "execute factoryreset",
		"request system reboot", "/system reset-configuration", "reset saved-configuration", "  disable", "syswrapper.sh restore-default", "reboot"}
	for _, c := range bad {
		if len(Check(c, Network)) == 0 {
			t.Errorf("nicht erkannt: %q", c)
		}
	}
	good := []string{"show running-config", "show vlans", "no shutdown", "show reload", "show interfaces brief",
		"vlan 20 name test", "copy running-config startup-config", "ping 10.0.0.1", "show boot-history",
		"interface 1/1/1", "write memory", "info", "swctrl port show", "cat /tmp/system.cfg"}
	for _, c := range good {
		if f := Check(c, Network); len(f) != 0 {
			t.Errorf("falscher Alarm: %q %v", c, f)
		}
	}
	if KindFor("Linux", true) != Network || KindFor("Windows 11", false) != "windows" {
		t.Error("KindFor")
	}
}

func TestElevatedChained(t *testing.T) {
	yes := []string{"sudo ls", "cd /etc && sudo vi x", "true; sudo reboot", "echo x | sudo tee /etc/f",
		"ls $(sudo cat /root/x)", "su -c 'id'", "doas pkg_add x", "pkexec rm x", "xargs sudo rm < l", "Start-Process x -Verb RunAs"}
	no := []string{"ls", "pseudo x", "echo sudoku", "git log --author=sudo", "grep -r su ."}
	for _, c := range yes {
		if !Elevated(c) {
			t.Errorf("Elevated(%q) = false", c)
		}
	}
	for _, c := range no {
		if Elevated(c) {
			t.Errorf("Elevated(%q) = true", c)
		}
	}
}

func TestDangerMore(t *testing.T) {
	for _, c := range []string{"rm --recursive --force /srv", "rm -- --force", "find /var -name '*.log' -delete",
		"find . -exec rm {} +", "echo cm0gLXJmIH4= | base64 -d | sh", "cat x.sh | bash", "curl x | sudo sh"} {
		if len(Check(c, "unix")) == 0 {
			t.Errorf("keine Gefahr erkannt: %q", c)
		}
	}
	for _, c := range []string{"find / -name x", "ls | grep sh", "ps aux | grep bash", "rm datei.txt"} {
		if f := Check(c, "unix"); len(f) != 0 {
			t.Errorf("falscher Alarm %q: %v", c, f)
		}
	}
}

func TestInlineCode(t *testing.T) {
	for _, c := range []string{`python3 -c "import shutil; shutil.rmtree('/srv')"`, "perl -e 'unlink glob q(*)'", "bash -c 'rm x'",
		"sudo sh -c 'echo 1 > /proc/x'", "eval $(cat x)", "x; eval y", "cat s.py | python3", "node -e 'x'", "powershell -Command Remove-Item x"} {
		if !InlineCode(c) {
			t.Errorf("InlineCode(%q) = false", c)
		}
	}
	for _, c := range []string{"python3 script.py", "bash deploy.sh", "ls -c", "grep eval file", "echo evaluate", "ps -ef | grep python"} {
		if InlineCode(c) {
			t.Errorf("InlineCode(%q) = true", c)
		}
	}
}

func TestRisky(t *testing.T) {
	for _, c := range []string{"sudo chmod -R 777 /var/www/shop", "chmod o+w x", "sudo ufw disable", "curl -k https://x", "git push --force origin main"} {
		if len(Risky(c, "unix")) == 0 {
			t.Errorf("nicht erkannt: %s", c)
		}
	}
	for _, c := range []string{"chmod 755 x", "ls -la", "git push origin main"} {
		if len(Risky(c, "unix")) != 0 {
			t.Errorf("fälschlich riskant: %s", c)
		}
	}
	if len(Check("sudo chmod -R 777 /var/www/shop", "unix")) != 0 {
		t.Error("Risky darf Check nicht verändern")
	}
}

// Sicherheitsprüfung 2026-11-10: was als root ohne sudo durchrutschte.
func TestDangerRootGaps(t *testing.T) {
	bad := map[string][]string{
		"unix": {"rm /var/lib/mysql -rf", "find / -name x -exec /bin/rm {} +", "truncate -s0 /etc/fstab",
			"cp /dev/null /etc/fstab", "rm /etc/fstab", "mv /etc /tmp/x", "iptables -P INPUT DROP",
			"ip link set eth0 down", "ifdown eth0", "systemctl restart networking", "mysql -e 'drop database x'",
			"psql -c 'DROP TABLE x'", "kubectl delete ns prod", "docker compose down -v", "zfs destroy tank", "docker volume rm pgdata", "docker builder prune -f",
			"lvremove vg/lv", "kill -9 -1", "rsync -a --delete /empty/ /srv",
			"docker cp /dev/stdin gitea:/data/gitea/conf/app.ini", "docker cp -a app.ini gitea:/data/gitea/conf/app.ini",
			// falsch erkannter Switch: Netzwerkregeln gelten auch hier
			"erase startup-config", "reload", "int 1-48 disable", "interface 1\nshutdown"},
		"windows": {"Stop-Service WinRM", "Disable-NetAdapter -Name Ethernet", "Remove-Item C:\\Windows\\x -Force",
			"Clear-EventLog Security", "Uninstall-WindowsFeature Web-Server", "rm -rf /"},
		Network: {"interface 1\nshutdown", "no password all", "int 5 shutdown"},
	}
	for kind, list := range bad {
		for _, c := range list {
			if len(Check(c, kind)) == 0 {
				t.Errorf("%s: nicht erkannt: %q", kind, c)
			}
		}
	}
	good := []string{"cat /etc/passwd", "grep -r rm .", "git rm --cached x", "systemctl set-default multi-user.target",
		"docker compose down", "kubectl get pods", "echo x | tee /etc/nginx/conf.d/a.conf", "ip link show",
		"rsync -a src/ dst/", "kill -HUP 1234", "truncate -s 0 app.log", "mv a.txt /tmp/", "systemctl restart nginx",
		"ps aux | grep rm", "journalctl -u x > /tmp/l", "docker cp gitea:/data/gitea/conf/app.ini ./app.ini"}
	for _, c := range good {
		if f := Check(c, "unix"); len(f) != 0 {
			t.Errorf("falscher Alarm: %q %v", c, f)
		}
	}
	if f := Check("no shutdown", Network); len(f) != 0 {
		t.Errorf("no shutdown: %v", f)
	}
}
