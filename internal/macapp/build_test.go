package macapp

import (
	"os"
	"os/exec"
)

func goBuild(src, out, arch string) error {
	cmd := exec.Command("go", "build", "-o", out, src)
	cmd.Env = append(os.Environ(), "GOOS=darwin", "GOARCH="+arch, "CGO_ENABLED=0")
	return cmd.Run()
}
