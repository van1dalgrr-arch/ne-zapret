package cli

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// defaultHostsURL — источник списка доменов (замените/переопределите по необходимости).
const defaultHostsURL = "https://raw.githubusercontent.com/van1dalgrr-arch/ne-zapret/main/configs/hosts.txt"

// Update обновляет configs/hosts.txt по умолчанию (или по указанному пути).
func Update(url, path string) error {
	if url == "" {
		url = defaultHostsURL
	}
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		path = filepath.Join(dir, "ne-zapret", "hosts.txt")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
	}
	if err := downloadHosts(url, path); err != nil {
		return fmt.Errorf("update hosts: %w", err)
	}
	fmt.Printf("updated hosts: %s\n", path)
	return nil
}

func downloadHosts(url string, path string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return os.ErrNotExist
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	return err
}
