//go:build ignore

package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

func main() {
	if err := ensureLSUIElement("darwin/Info.plist"); err != nil {
		fatalf("Info.plist: %v", err)
	}
	if ver, err := readConfigVersion("config.yml"); err == nil && ver != "" {
		if err := syncAppVersion("../app.go", ver); err != nil {
			fatalf("app.go: %v", err)
		}
		if err := syncPackageVersion("../frontend/package.json", ver); err != nil {
			fatalf("package.json: %v", err)
		}
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func ensureLSUIElement(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(raw)
	if strings.Contains(content, "<key>LSUIElement</key>") {
		return nil
	}
	const target = "\t</dict>"
	const insert = "\t\t<key>LSUIElement</key>\n\t\t<true/>\n\t</dict>"
	if !strings.Contains(content, target) {
		return fmt.Errorf("closing </dict> not found in %s", path)
	}
	updated := strings.Replace(content, target, insert, 1)
	return os.WriteFile(path, []byte(updated), 0o644)
}

func readConfigVersion(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	re := regexp.MustCompile(`(?m)^[ \t]+version:\s*'([^']+)'`)
	m := re.FindSubmatch(raw)
	if len(m) < 2 {
		return "", nil
	}
	return string(m[1]), nil
}

func syncAppVersion(path, version string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	re := regexp.MustCompile(`(?m)^var AppVersion = "[^"]*"`)
	updated := re.ReplaceAllString(string(raw), fmt.Sprintf(`var AppVersion = "%s"`, version))
	return os.WriteFile(path, []byte(updated), 0o644)
}

func syncPackageVersion(path, version string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	re := regexp.MustCompile(`(?m)^(\s*"version":\s*)"[^"]*"`)
	updated := re.ReplaceAllString(string(raw), fmt.Sprintf(`${1}"%s"`, version))
	return os.WriteFile(path, []byte(updated), 0o644)
}
