package main

import (
	"archive/zip"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type AsshurtService struct{}

func (a *AsshurtService) GetSirhurtDatPath() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", os.ErrNotExist
	}
	return filepath.Join(appData, "sirhurt", "sirhui", "sirhurt.dat"), nil
}

func (a *AsshurtService) ExecuteCommand(input string) (string, error) {
	input = strings.TrimSpace(input)

	switch input {
	case "!INJECT":
		return a.Inject()
	case "!KILL":
		return a.KillRoblox()
	case "!EXIT":
		return "EXIT", nil
	default:
		return a.WriteToDat(input)
	}
}

func (a *AsshurtService) Inject() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "Error: Could not determine dllpath.dat path (APPDATA not set)", nil
	}

	dllPathFile := filepath.Join(appData, "sirhurt", "sirhui", "dllpath.dat")
	data, err := os.ReadFile(dllPathFile)
	if err != nil {
		return "Error reading " + dllPathFile + ": " + err.Error(), nil
	}

	target := strings.Trim(strings.TrimSpace(string(data)), `"'`)
	if target == "" {
		return "Error: " + dllPathFile + " is empty", nil
	}

	dir := filepath.Dir(target)
	exePath := target
	if !strings.EqualFold(filepath.Ext(target), ".exe") {
		if info, err := os.Stat(target); err == nil && info.IsDir() {
			dir = target
		}
		exePath = filepath.Join(dir, "sirhurt.exe")
	}

	if _, err := os.Stat(exePath); os.IsNotExist(err) {
		if err := downloadSirhurtCore(dir); err != nil {
			return "Error downloading Sirhurt core: " + err.Error(), nil
		}
	}

	cmd := exec.Command(exePath)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "Error injecting (" + exePath + "): " + err.Error() + "\nOutput: " + string(output), nil
	}
	return "Injecting " + exePath + "...\n" + string(output), nil
}

func (a *AsshurtService) KillRoblox() (string, error) {
	cmd := exec.Command("taskkill", "/f", "/t", "/im", "RobloxPlayerBeta.exe")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "Error killing Roblox: " + err.Error() + "\nOutput: " + string(output), nil
	}
	return "Killing Roblox processes...\n" + string(output), nil
}

func (a *AsshurtService) WriteToDat(script string) (string, error) {
	datPath, err := a.GetSirhurtDatPath()
	if err != nil {
		return "Error: Could not determine sirhurt.dat path (APPDATA not set)", nil
	}

	// Ensure directory exists
	dir := filepath.Dir(datPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "Error creating directory: " + err.Error(), nil
	}

	// Write the script to the file
	if err := os.WriteFile(datPath, []byte(script), 0644); err != nil {
		return "Error writing to sirhurt.dat: " + err.Error(), nil
	}

	return "Written to " + datPath, nil
}

func downloadSirhurtCore(destDir string) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	const archiveURL = "https://sirhurt.net/asshurt/update/v5/ProtectFile.php?customversion=LIVE&file=sirhurt.zip"
	resp, err := http.Get(archiveURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var zipBytes []byte
	if bytes.HasPrefix(body, []byte("PK\x03\x04")) {
		zipBytes = body
	} else {
		hexStr := strings.TrimSpace(string(body))
		b := []byte(hexStr)
		for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
		zipBytes, err = hex.DecodeString(string(b))
		if err != nil {
			return fmt.Errorf("failed to decode archive: %w", err)
		}
	}

	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		headLen := len(zipBytes)
		if headLen > 16 {
			headLen = 16
		}
		return fmt.Errorf("failed to open zip (len=%d, head=%x): %w", len(zipBytes), zipBytes[:headLen], err)
	}

	cleanDest := filepath.Clean(destDir) + string(os.PathSeparator)
	for _, f := range zr.File {
		targetPath := filepath.Join(destDir, f.Name)
		if !strings.HasPrefix(filepath.Clean(targetPath), cleanDest) {
			return fmt.Errorf("illegal file path in zip: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
		if err != nil {
			rc.Close()
			return err
		}

		_, copyErr := io.Copy(out, rc)
		rc.Close()
		out.Close()
		if copyErr != nil {
			return copyErr
		}
	}

	return downloadSirhurtDLL(destDir)
}

func downloadSirhurtDLL(destDir string) error {
	const dllMetaURL = "https://sirhurt.net/asshurt/update/v5/fetch_version.php?customversion=LIVE"
	resp, err := http.Get(dllMetaURL)
	if err != nil {
		return fmt.Errorf("failed to fetch DLL URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("DLL URL HTTP status: %s", resp.Status)
	}

	urlBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	dllURL := strings.TrimSpace(string(urlBytes))
	if dllURL == "" {
		return fmt.Errorf("DLL URL is empty")
	}

	dllResp, err := http.Get(dllURL)
	if err != nil {
		return fmt.Errorf("failed to download sirhurt.dll: %w", err)
	}
	defer dllResp.Body.Close()

	if dllResp.StatusCode != http.StatusOK {
		return fmt.Errorf("sirhurt.dll HTTP status: %s", dllResp.Status)
	}

	dllBytes, err := io.ReadAll(dllResp.Body)
	if err != nil {
		return err
	}
	if len(dllBytes) < 1024 {
		return fmt.Errorf("downloaded sirhurt.dll too small (%d bytes)", len(dllBytes))
	}

	return os.WriteFile(filepath.Join(destDir, "sirhurt.dll"), dllBytes, 0644)
}