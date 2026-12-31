package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/viper"
)

const (
	placeholderSSHHost     = "replace_with_server_host"
	placeholderSSHPassword = "replace_with_ssh_password"
	placeholderImageTag    = "replace_with_image_tag"
)

var (
	sshHostPattern  = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	sshUserPattern  = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)
	imageTagPattern = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`)
)

// DeployConfig 本机部署脚本读取的服务器配置（生产服务运行时不使用）
type DeployConfig struct {
	SSHHost     string `mapstructure:"ssh_host"`
	SSHUser     string `mapstructure:"ssh_user"`
	SSHPort     int    `mapstructure:"ssh_port"`
	SSHPassword string `mapstructure:"ssh_password"`
	ImageTag    string `mapstructure:"image_tag"`
}

// LoadDeployConfig 从指定路径（或 CONFIG_FILE，默认 configs/config.prod.yaml）加载 deploy 段配置。
func LoadDeployConfig(cfgPath string) (*DeployConfig, error) {
	cfgPath = strings.TrimSpace(cfgPath)
	if cfgPath == "" {
		cfgPath = strings.TrimSpace(os.Getenv("CONFIG_FILE"))
	}
	if cfgPath == "" {
		cfgPath = filepath.Join(findProjectRoot(), "configs", "config.prod.yaml")
	}

	v := viper.New()
	v.SetConfigType("yaml")
	v.SetConfigFile(cfgPath)
	if err := v.ReadInConfig(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf(
				"config file not found: %s (hint: copy configs/config.example.yaml to configs/config.prod.yaml and fill in deploy)",
				cfgPath,
			)
		}
		return nil, fmt.Errorf("read %s: %w", cfgPath, err)
	}

	if !v.IsSet("deploy") {
		return nil, fmt.Errorf("missing deploy section in %s", cfgPath)
	}

	var cfg DeployConfig
	if err := v.UnmarshalKey("deploy", &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal deploy config: %w", err)
	}
	if !v.IsSet("deploy.ssh_port") {
		cfg.SSHPort = 22
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid deploy config in %s: %w", cfgPath, err)
	}
	return &cfg, nil
}

func (d *DeployConfig) Validate() error {
	d.SSHHost = strings.TrimSpace(d.SSHHost)
	d.SSHUser = strings.TrimSpace(d.SSHUser)
	d.ImageTag = strings.TrimSpace(d.ImageTag)

	if d.SSHHost == "" || d.SSHHost == placeholderSSHHost || !sshHostPattern.MatchString(d.SSHHost) {
		return fmt.Errorf("invalid deploy.ssh_host: %q", d.SSHHost)
	}
	if d.SSHUser == "" || !sshUserPattern.MatchString(d.SSHUser) {
		return fmt.Errorf("invalid deploy.ssh_user: %q", d.SSHUser)
	}
	if d.SSHPort < 1 || d.SSHPort > 65535 {
		return fmt.Errorf("invalid deploy.ssh_port: %d (must be 1-65535)", d.SSHPort)
	}
	if d.SSHPassword == placeholderSSHPassword {
		return errors.New("deploy.ssh_password must not use placeholder value")
	}
	if d.ImageTag == "" || d.ImageTag == placeholderImageTag || !imageTagPattern.MatchString(d.ImageTag) {
		return fmt.Errorf("invalid deploy.image_tag: %q", d.ImageTag)
	}
	return nil
}
