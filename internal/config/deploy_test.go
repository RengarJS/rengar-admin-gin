package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDeployConfig(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module tmp\n"), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	configsDir := filepath.Join(tmpDir, "configs")
	if err := os.MkdirAll(configsDir, 0o755); err != nil {
		t.Fatalf("mkdir configs: %v", err)
	}
	write := func(name, body string) string {
		t.Helper()
		p := filepath.Join(configsDir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return p
	}

	t.Chdir(tmpDir)
	t.Setenv("CONFIG_FILE", "")

	// 1. 缺失配置文件
	if _, err := LoadDeployConfig(""); err == nil {
		t.Fatalf("expected error when configs/config.prod.yaml is missing")
	}

	// 2. 缺失 deploy 段
	write("config.prod.yaml", `
server:
  host: "0.0.0.0"
  port: 8000
`)
	if _, err := LoadDeployConfig(""); err == nil {
		t.Fatalf("expected error when deploy section is missing")
	}

	// 3. 占位值拒绝通过
	for name, body := range map[string]string{
		"placeholder host": `
deploy:
  ssh_host: "replace_with_server_host"
  ssh_user: "root"
  ssh_port: 22
  image_tag: "1.0.0"
`,
		"placeholder password": `
deploy:
  ssh_host: "203.0.113.10"
  ssh_user: "root"
  ssh_port: 22
  ssh_password: "replace_with_ssh_password"
  image_tag: "1.0.0"
`,
		"placeholder image_tag": `
deploy:
  ssh_host: "203.0.113.10"
  ssh_user: "root"
  ssh_port: 22
  image_tag: "replace_with_image_tag"
`,
		"invalid port zero": `
deploy:
  ssh_host: "203.0.113.10"
  ssh_user: "root"
  ssh_port: 0
  image_tag: "1.0.0"
`,
		"invalid port high": `
deploy:
  ssh_host: "203.0.113.10"
  ssh_user: "root"
  ssh_port: 70000
  image_tag: "1.0.0"
`,
	} {
		p := write("invalid.yaml", body)
		if _, err := LoadDeployConfig(p); err == nil {
			t.Fatalf("expected error for %s", name)
		}
	}

	// 4. 完整合法配置（不依赖 server/database/redis/jwt 校验）
	write("config.prod.yaml", `
deploy:
  ssh_host: "203.0.113.10"
  ssh_user: "root"
  ssh_port: 2222
  ssh_password: "example-secret-password"
  image_tag: "664a84d"
`)
	cfg, err := LoadDeployConfig("")
	if err != nil {
		t.Fatalf("LoadDeployConfig failed: %v", err)
	}
	if cfg.SSHHost != "203.0.113.10" || cfg.SSHUser != "root" || cfg.SSHPort != 2222 || cfg.SSHPassword != "example-secret-password" || cfg.ImageTag != "664a84d" {
		t.Fatalf("unexpected deploy config: %+v", cfg)
	}

	// 5. 省略 ssh_port 时默认 22，省略 ssh_password 允许走 SSH 密钥认证
	custom := write("key-auth.yaml", `
deploy:
  ssh_host: "example.com"
  ssh_user: "deployer"
  image_tag: "1.0.0"
`)
	t.Setenv("CONFIG_FILE", custom)
	cfg, err = LoadDeployConfig("")
	if err != nil {
		t.Fatalf("LoadDeployConfig via CONFIG_FILE failed: %v", err)
	}
	if cfg.SSHPort != 22 || cfg.SSHPassword != "" || cfg.SSHUser != "deployer" {
		t.Fatalf("unexpected key-auth deploy config: %+v", cfg)
	}
}
