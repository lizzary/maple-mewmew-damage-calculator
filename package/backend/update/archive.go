package update

import (
	"archive/zip"
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const (
	maxArchiveEntries = 20000
	maxExpandedBytes  = 1 << 30
)

var windowsAlias = regexp.MustCompile(`(?i)^(CON|PRN|AUX|NUL|CONIN\$|CONOUT\$|(?:COM|LPT)[0-9¹²³])$|~[0-9]+$`)

// StageArchive extracts a verified release into a fresh directory under workDir.
// The returned directory contains the installed executable's basename and frontend/.
func StageArchive(ctx context.Context, archivePath, workDir, executableName string) (payloadDir string, err error) {
	if !validArchivePath(executableName) || strings.ContainsAny(executableName, "/\\") {
		return "", errors.New("无效的程序文件名")
	}
	z, err := zip.OpenReader(archivePath)
	if err != nil && !(errors.Is(err, zip.ErrInsecurePath) && z != nil) {
		return "", fmt.Errorf("读取 ZIP 失败: %w", err)
	}
	defer z.Close()
	if len(z.File) > maxArchiveEntries {
		return "", errors.New("发布包文件数量过多")
	}
	stage := filepath.Join(workDir, "payload")
	if err := os.Mkdir(stage, 0700); err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(stage)
		}
	}()

	paths := make(map[string]string)
	var expanded uint64
	for _, file := range z.File {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		name := strings.ReplaceAll(file.Name, "\\", "/")
		isDir := file.Mode().IsDir() || strings.HasSuffix(name, "/")
		name = strings.TrimSuffix(name, "/")
		if !validArchivePath(name) || (!file.Mode().IsRegular() && !file.Mode().IsDir()) {
			return "", fmt.Errorf("发布包包含不支持的路径或文件类型: %q", file.Name)
		}
		// Check implicit parents too, so an archive cannot merge two distinct trees
		// on case-insensitive filesystems (e.g. frontend/ and Frontend/).
		for prefix := name; prefix != ""; {
			key := strings.ToLower(prefix)
			if previous, exists := paths[key]; exists {
				if previous != prefix {
					return "", fmt.Errorf("发布包路径大小写冲突: %q 与 %q", previous, prefix)
				}
				break
			}
			paths[key] = prefix
			pos := strings.LastIndexByte(prefix, '/')
			if pos < 0 {
				break
			}
			prefix = prefix[:pos]
		}
		if file.UncompressedSize64 > maxExpandedBytes-expanded {
			return "", errors.New("发布包解压后超过 1 GiB")
		}
		expanded += file.UncompressedSize64
		target := filepath.Join(stage, filepath.FromSlash(name))
		if isDir {
			if file.UncompressedSize64 != 0 {
				return "", fmt.Errorf("ZIP 目录含文件数据: %q", name)
			}
			if err := os.MkdirAll(target, 0755); err != nil {
				return "", err
			}
			continue
		}
		if err := extractArchiveFile(ctx, file, target); err != nil {
			return "", fmt.Errorf("解压 %q 失败: %w", name, err)
		}
	}
	root := stage
	entries, err := os.ReadDir(stage)
	if err != nil {
		return "", err
	}
	if len(entries) == 1 && entries[0].IsDir() {
		root = filepath.Join(stage, entries[0].Name())
	}
	index, err := os.Stat(filepath.Join(root, "frontend", "index.html"))
	if err != nil || !index.Mode().IsRegular() || index.Size() == 0 {
		return "", errors.New("发布包缺少有效的 frontend/index.html")
	}
	exe := filepath.Join(root, executableName)
	info, err := buildinfo.ReadFile(exe)
	if err != nil {
		return "", fmt.Errorf("发布包程序 %q 无效: %w", executableName, err)
	}
	var goos, goarch string
	for _, setting := range info.Settings {
		switch setting.Key {
		case "GOOS":
			goos = setting.Value
		case "GOARCH":
			goarch = setting.Value
		}
	}
	if goos != runtime.GOOS || goarch != runtime.GOARCH {
		return "", fmt.Errorf("发布包程序平台 %s/%s 与当前平台 %s/%s 不符", goos, goarch, runtime.GOOS, runtime.GOARCH)
	}
	if err := os.Chmod(exe, 0755); err != nil {
		return "", err
	}
	return root, nil
}

func validArchivePath(name string) bool {
	if !fs.ValidPath(name) || name == "." || len(name) > 4096 || strings.Count(name, "/") > 64 {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		stem, _, _ := strings.Cut(part, ".")
		if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") ||
			strings.ContainsAny(part, `<>:"\|?*`) || windowsAlias.MatchString(strings.TrimRight(stem, " ")) ||
			strings.IndexFunc(part, func(r rune) bool { return r < 32 || r == 127 }) >= 0 {
			return false
		}
	}
	return true
}

func extractArchiveFile(ctx context.Context, file *zip.File, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	mode := os.FileMode(0644)
	if file.Mode().Perm()&0111 != 0 {
		mode = 0755
	}
	dst, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	size := int64(file.UncompressedSize64)
	n, copyErr := io.Copy(dst, io.LimitReader(archiveReader{ctx, src}, size+1))
	closeErr := dst.Close()
	if copyErr != nil {
		return copyErr
	}
	if n != size {
		return errors.New("ZIP 文件大小不符")
	}
	return closeErr
}

type archiveReader struct {
	ctx context.Context
	src io.Reader
}

func (r archiveReader) Read(buf []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.src.Read(buf)
}
