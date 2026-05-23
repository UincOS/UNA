// SPDX-License-Identifier: ASL-2.0
// Copyright (c) 2026 Altha36. All rights reserved.

package main

import (
	"os"
	"io"
	"fmt"
	"strings"
	"os/exec"
	"archive/tar"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"crypto/sha256"
	"github.com/pterm/pterm"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func LinkApp(meta Metadata, appPath string) {
    unaBin, _ := exec.LookPath("una")
    linkPath := filepath.Join(BinPath, meta.Name)
    _ = os.Remove(linkPath)
    _ = os.Symlink(unaBin, linkPath)
    createDesktopShortcut(meta, appPath)
}

func fetchAndInstall(appName string, isUpdate bool, force bool) {
    if os.Geteuid() != 0 {
        pterm.Error.Println("- Root privileges required.")
        return
    }

    actionVerb := getActionVerb(isUpdate, force)
    globalProgress, _ := unaBarStyle.WithTotal(3).WithTitle(fmt.Sprintf("%-12s", actionVerb)).Start()
    defer globalProgress.Stop()

    targetPkg, selectedSource, err := FetchAllRemotePackages(appName)
    if err != nil {
        pterm.Error.Printf("- %v\n", err)
        return
    }
    pterm.Info.Printf("+ Retrieved Metadata for: %s\n", targetPkg.Name)
    globalProgress.Increment()

    baseURL := strings.TrimSuffix(selectedSource.URL, "/")
    fileURL := fmt.Sprintf("%s/%s/%s", baseURL, selectedSource.Branch, targetPkg.URL)
    
    stream, err := StreamRemotePackage(fileURL)
    if err != nil {
        globalProgress.UpdateTitle(fmt.Sprintf("%-12s", "Aborted"))
        pterm.Error.Printf("- %v\n", err)
        return
    }
    defer stream.Close()

    hasher := sha256.New()
    teeReader := io.TeeReader(stream, hasher)

    pterm.Info.Printfln("+ Established download stream for: %s", targetPkg.Name)
    globalProgress.Increment()
    globalProgress.UpdateTitle(fmt.Sprintf("%-12s", "Extracting"))

    appPath := filepath.Join(StoreBase, targetPkg.Name)

    meta, err := ExtractStream(teeReader, targetPkg.Name, appPath, isUpdate, force, func(filename string) {
        globalProgress.UpdateTitle(fmt.Sprintf("Extracting: %s", filename))
    })
    if err != nil {
        globalProgress.UpdateTitle(fmt.Sprintf("%-12s", "Aborted"))
        pterm.Error.Printf("- %v\n", err)
        return
    }

    downloadedHash := hex.EncodeToString(hasher.Sum(nil))
    if !strings.EqualFold(downloadedHash, targetPkg.Hash) {
        pterm.Error.Printfln("\n- Security Error! Package hash mismatch.\n")
        pterm.Error.Printfln("- Expected : %s\n", targetPkg.Hash)
        pterm.Error.Printfln("- Received : %s\n", downloadedHash)
        
        _ = os.RemoveAll(appPath)
        globalProgress.UpdateTitle(fmt.Sprintf("%-12s", "Aborted"))
        pterm.Error.Println("- Installation aborted and files cleaned up.")
        return
    }
    setAppHash(appPath, downloadedHash)

    scriptPath := filepath.Join(appPath, "bin", "install.json")
    if _, err := os.Stat(scriptPath); err == nil {
        if err := runCustomInstall(scriptPath, appPath); err != nil {
            _ = os.RemoveAll(appPath)
            globalProgress.UpdateTitle(fmt.Sprintf("%-12s", "Aborted"))
            pterm.Warning.Println("/ Custom installation failed. Rolling back...")
            return
        }
    }

    LinkApp(meta, appPath)

    actionState := getActionState(isUpdate, force)
    caser := cases.Title(language.English)
    globalProgress.UpdateTitle(fmt.Sprintf("%-12s", caser.String(actionState)))
    
    pterm.Info.Printfln("+ Created desktop entry for: %s", meta.Name)
    pterm.Success.Printf("+ Package was successfully %s: %s\n", actionState, meta.Name)
    pterm.Println()
    globalProgress.Increment()
}

func getLocalFileInfo(path string) (string, string) {
	f, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	gz, _ := gzip.NewReader(f)
	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if filepath.Base(header.Name) == "metadata.json" {
			var m Metadata
			content, _ := io.ReadAll(tr)
			_ = json.Unmarshal(content, &m)
			return m.Name, m.Version
		}
	}
	return "", ""
}
