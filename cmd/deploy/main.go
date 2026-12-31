package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"rengari-admin-gin/internal/config"
)

func main() {
	cfgFile := flag.String("config", "", "配置文件路径（默认读取 CONFIG_FILE 或 configs/config.prod.yaml）")
	flag.Parse()

	if err := run(*cfgFile); err != nil {
		fmt.Fprintf(os.Stderr, "部署失败: %v\n", err)
		os.Exit(1)
	}
}

func run(cfgFile string) error {
	deployCfg, err := config.LoadDeployConfig(cfgFile)
	if err != nil {
		return err
	}

	root := config.FindProjectRoot()
	script := filepath.Join(root, "deploy", "deploy.sh")
	target := fmt.Sprintf("%s@%s", deployCfg.SSHUser, deployCfg.SSHHost)
	port := strconv.Itoa(deployCfg.SSHPort)

	env := os.Environ()
	if deployCfg.SSHPassword != "" {
		askpassDir, err := os.MkdirTemp("", "rengar-gin-deploy-*")
		if err != nil {
			return fmt.Errorf("create temp dir for ssh askpass: %w", err)
		}
		defer os.RemoveAll(askpassDir)

		secretPath := filepath.Join(askpassDir, "password")
		if err := os.WriteFile(secretPath, []byte(deployCfg.SSHPassword), 0o600); err != nil {
			return fmt.Errorf("write temporary ssh password file: %w", err)
		}

		askpassPath := filepath.Join(askpassDir, "askpass")
		if err := os.WriteFile(askpassPath, []byte("#!/bin/sh\nexec cat \"$RENGAR_PASSWORD_FILE\"\n"), 0o700); err != nil {
			return fmt.Errorf("write temporary ssh askpass script: %w", err)
		}

		display := os.Getenv("DISPLAY")
		if display == "" {
			display = ":0"
		}
		env = append(
			env,
			"SSH_ASKPASS="+askpassPath,
			"SSH_ASKPASS_REQUIRE=force",
			"DISPLAY="+display,
			"RENGAR_PASSWORD_FILE="+secretPath,
		)
	}

	cmd := exec.Command("bash", script, target, port, deployCfg.ImageTag)
	cmd.Dir = root
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
