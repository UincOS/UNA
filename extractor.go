// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (c) 2026 Altha36. All rights reserved.

package main

import (
    "os"
    "io"
    "fmt"
    "strings"
    "syscall"
    "archive/tar"
    "compress/gzip"
    "encoding/json"
    "path/filepath"
    "github.com/pterm/pterm"
    "golang.org/x/text/cases"
    "golang.org/x/text/language"
)

func safeJoin(baseDir, archivePath string) (string, error) {
    if filepath.IsAbs(archivePath) {
        return "", fmt.Errorf("absolute path not allowed in package: %s", archivePath)
    }

    targetPath := filepath.Join(baseDir, archivePath)

    current := targetPath
    for {
        resolved, err := filepath.EvalSymlinks(current)
        if err == nil {
            relFromBase, err := filepath.Rel(baseDir, resolved)
            if err != nil || strings.HasPrefix(relFromBase, "..") {
                return "", fmt.Errorf("path traversal attack detected via symbolic link: %s", archivePath)
            }
            break
        }

        if !os.IsNotExist(err) {
            return "", err
        }

        parent := filepath.Dir(current)
        if parent == current || parent == "." || parent == "/" {
            break
        }
        current = parent
    }

    rel, err := filepath.Rel(baseDir, targetPath)
    if err != nil || strings.HasPrefix(rel, "..") {
        return "", fmt.Errorf("path traversal attack detected syntactically: %s", archivePath)
    }

    return targetPath, nil
}

func installPackage(unaFile string, isUpdate bool, force bool, globalBar *pterm.ProgressbarPrinter) {
    if os.Geteuid() != 0 {
        logger.Error("- Root privileges required.")
        return
    }
    
    absPath, _ := filepath.Abs(unaFile)

    info, err := os.Stat(absPath)
    if err == nil && info.Size() < 500 {
        if globalBar != nil {
            globalBar.Stop()
        }
        logger.Error("- The file is too small (< 500 bytes). It might be a Git LFS pointer or a corrupted package.")
        return
    }

    var stat syscall.Statfs_t
    syscall.Statfs("/", &stat)
    storageBytes := stat.Bavail * uint64(stat.Bsize)
    unaFileSize, err := os.Stat(absPath)
    packageBytes := unaFileSize.Size()

    if verifyStorage(packageBytes, storageBytes) {
        if globalBar != nil {
            globalBar.UpdateTitle(fmt.Sprintf("%-12s", "Aborted"))
            logger.Error(fmt.Sprintf("- Not enough storage for %s. %v < %v", getActionVerb(isUpdate, force), toXByte(uint64(storageBytes)), toXByte(uint64(packageBytes))))
            globalBar.Increment()
            globalBar.Stop()
            return
        }
    } else {
        if debugMode == true {
            pterm.Debug.Println()
        }
    }

    f, err := os.Open(absPath)
    if err != nil {
        if globalBar != nil {
            globalBar.Stop()
        }
        logger.Error(fmt.Sprintf("- Failed to open package: %v\n", err))
        return
    }
    defer f.Close()

    gz, err := gzip.NewReader(f)
    if err != nil {
        if globalBar != nil {
            globalBar.Stop()
        }
        logger.Error(fmt.Sprintf("- Invalid gzip format: %v\n", err))

        sniff := make([]byte, 512)
        _, _ = f.ReadAt(sniff, 0)
        if strings.Contains(string(sniff), "<!DOCTYPE html") || strings.Contains(string(sniff), "<html>") {
            logger.Warn("/ The file is an HTML page, not a package. Please check repository URL in sources.")
        }
        return
    }
    tr := tar.NewReader(gz)

    var meta Metadata
    totalFiles := 0
    for {
        header, err := tr.Next()
        if err == io.EOF {
            break
        }
        if err != nil {
            break
        }
        totalFiles++
        if filepath.Base(header.Name) == "metadata.json" {
            content, _ := io.ReadAll(tr)
            _ = json.Unmarshal(content, &meta)
        }
    }
    gz.Close()

    isLocal := false
    if globalBar == nil {
        isLocal = true
        globalBar, _ = unaBarStyle.
            WithTotal(totalFiles + 3).
            WithTitle(fmt.Sprintf("%-12s", "Installing")).
            Start()

        logger.Info(fmt.Sprintf(": Founded local metadata for: %s\n", meta.Name))
        globalBar.Increment()
    } else {
        globalBar.Total = totalFiles + 3
    }

    _, _ = f.Seek(0, 0)
    gz, err = gzip.NewReader(f)
    if err != nil {
        if globalBar != nil {
            globalBar.Stop()
        }
        logger.Error(fmt.Sprintf("- Failed to reset gzip reader: %v\n", err))
        return
    }
    defer gz.Close()
    tr = tar.NewReader(gz)

    appPath := filepath.Join(StoreBase, meta.Name)
    if isUpdate || force {
        _ = os.RemoveAll(appPath)
    }
    _ = os.MkdirAll(appPath, 0755)

    ioBuffer := make([]byte, 1024*1024)

    for {
        header, err := tr.Next()
        if err == io.EOF {
            break
        }
        if err != nil {
            break
        }

        target, err := safeJoin(appPath, header.Name)
        if err != nil {
            logger.Error(fmt.Sprintf("- Dangerous file rejected: %v", err))
            if globalBar != nil {
                globalBar.Increment()
            }
            continue
        }

        if globalBar != nil {
            globalBar.UpdateTitle(fmt.Sprintf("Extracting: %s", filepath.Base(header.Name)))
        }

        switch header.Typeflag {
        case tar.TypeDir:
            _ = os.MkdirAll(target, 0755)

        case tar.TypeSymlink:
            _ = os.Remove(target)
            err := os.Symlink(header.Linkname, target)
            if err != nil {
                logger.Warn(fmt.Sprintf("/ Error creating link %s: %v\n", target, err))
            }

        case tar.TypeReg:
            if force && isFileOk(target, header.Size) {
                if globalBar != nil {
                    globalBar.Increment()
                }
                _, _ = io.Copy(io.Discard, tr)
                continue
            }
            _ = os.MkdirAll(filepath.Dir(target), 0755)

            out, err := os.Create(target)
            if err == nil {
                _, _ = io.CopyBuffer(out, tr, ioBuffer)
                out.Close()

                if strings.Contains(header.Name, "bin/") ||
                    strings.Contains(header.Name, "lib/") ||
                    strings.HasSuffix(header.Name, ".sh") ||
                    strings.HasSuffix(header.Name, ".run") {
                    _ = os.Chmod(target, 0755)
                }
            }
        default:
            logger.Debug(fmt.Sprintf("> Unsupported file type: %v in %s", header.Typeflag, header.Name))
        }

        if globalBar != nil {
            globalBar.Increment()
        }
    }

    if isLocal {
        logger.Info(fmt.Sprintf(": Extracted files for: %s", meta.Name))
        globalBar.Increment()
    }

    scriptPath := filepath.Join(appPath, "bin", "install.json")
    if _, err := os.Stat(scriptPath); err == nil {
        if err := runCustomInstall(scriptPath, appPath); err != nil {
            _ = os.RemoveAll(appPath)
            globalBar.UpdateTitle(fmt.Sprintf("%-12s", "Aborted"))
            logger.Warn("/ Custom installation failed. Rolling back...")
            globalBar.Increment()
            globalBar.Stop()
            return
        }
    }

    LinkApp(meta, appPath)

    actionState := getActionState(isUpdate, force)
    caser := cases.Title(language.English)

    globalBar.UpdateTitle(fmt.Sprintf("%-12s", caser.String(actionState)))
    logger.Info(fmt.Sprintf(": Created desktop entry for: %s", meta.Name))
    logger.Info(fmt.Sprintf("+ Package was successfully %s: %s", meta.Name, actionState))
    pterm.Println()
    globalBar.Increment()
    globalBar.Stop()
}

func ExtractStream(stream io.Reader, appName string, appPath string, isUpdate bool, force bool, onExtract func(string)) (Metadata, error) {
    var meta Metadata
    meta.Name = appName

    gz, err := gzip.NewReader(stream)
    if err != nil {
        return meta, fmt.Errorf("invalid package format from server")
    }
    defer gz.Close()

    tr := tar.NewReader(gz)

    if isUpdate && !force {
        _ = os.RemoveAll(appPath)
    }
    _ = os.MkdirAll(appPath, 0755)

    ioBuffer := make([]byte, 1024*1024)

    for {
        header, err := tr.Next()
        if err == io.EOF {
            break
        }
        if err != nil {
            break
        }

        target, err := safeJoin(appPath, header.Name)
        if err != nil {
            logger.Error(fmt.Sprintf("- Dangerous file rejected: %v", err))
            continue
        }
        
        if onExtract != nil {
            onExtract(filepath.Base(header.Name))
        }

        switch header.Typeflag {
        case tar.TypeDir:
            _ = os.MkdirAll(target, 0755)
        case tar.TypeSymlink:
            _ = os.Remove(target)
            _ = os.Symlink(header.Linkname, target)
        case tar.TypeReg:
            if force && isFileOk(target, header.Size) {
                _, _ = io.Copy(io.Discard, tr)
                continue
            }

            _ = os.MkdirAll(filepath.Dir(target), 0755)

            if filepath.Base(header.Name) == "metadata.json" {
                content, _ := io.ReadAll(tr)
                _ = json.Unmarshal(content, &meta)
                _ = os.WriteFile(target, content, 0644)
                continue
            }

            out, err := os.Create(target)
            if err == nil {
                _, _ = io.CopyBuffer(out, tr, ioBuffer)
                out.Close()

                if strings.Contains(header.Name, "bin/") ||
                    strings.Contains(header.Name, "lib/") ||
                    strings.HasSuffix(header.Name, ".sh") ||
                    strings.HasSuffix(header.Name, ".run") {
                    _ = os.Chmod(target, 0755)
                }
            }
        }
    }
    return meta, nil
}