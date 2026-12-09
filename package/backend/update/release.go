// Package update checks and installs published application releases.
package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const releasesAPI = "https://api.github.com/repos/lizzary/maple-mewmew-damage-calculator/releases"

// Release keeps GitHub asset IDs and digests private to the backend.
type Release struct {
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	UpdateAvailable bool   `json:"updateAvailable"`
	assets          []releaseAsset
}

type releaseAsset struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	State  string `json:"state"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
}

func Check(ctx context.Context, currentVersion string) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return checkRelease(ctx, http.DefaultClient, currentVersion)
}

func checkRelease(ctx context.Context, client *http.Client, currentVersion string) (Release, error) {
	current := "v" + strings.TrimPrefix(currentVersion, "v")
	if !semver.IsValid(current) {
		return Release{}, fmt.Errorf("无效的当前版本号 %q", currentVersion)
	}
	body, err := githubGet(ctx, client, releasesAPI+"/latest", "application/vnd.github+json")
	if err != nil {
		return Release{}, err
	}
	defer body.Close()
	var metadata struct {
		Tag        string         `json:"tag_name"`
		Draft      bool           `json:"draft"`
		Prerelease bool           `json:"prerelease"`
		Assets     []releaseAsset `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(body, 4<<20)).Decode(&metadata); err != nil {
		return Release{}, fmt.Errorf("解析 GitHub Release 失败: %w", err)
	}
	latest := "v" + strings.TrimPrefix(metadata.Tag, "v")
	if !semver.IsValid(latest) || metadata.Draft || metadata.Prerelease {
		return Release{}, fmt.Errorf("无效的 GitHub Release 版本 %q", metadata.Tag)
	}
	return Release{
		CurrentVersion: currentVersion, LatestVersion: metadata.Tag,
		UpdateAvailable: semver.Compare(latest, current) > 0, assets: metadata.Assets,
	}, nil
}

func githubGet(ctx context.Context, client *http.Client, url, accept string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "maple-mewmew-damage-calculator")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub 返回 HTTP %d", resp.StatusCode)
	}
	return resp.Body, nil
}

// Download creates a verified ZIP in dir, removing the partial file on error.
func (r Release) Download(ctx context.Context, dir string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	return r.download(ctx, http.DefaultClient, dir)
}

func (r Release) download(ctx context.Context, client *http.Client, dir string) (string, error) {
	if !r.UpdateAvailable {
		return "", errors.New("当前没有可用更新")
	}
	asset, err := selectArchive(r.assets, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return "", err
	}
	value, ok := strings.CutPrefix(asset.Digest, "sha256:")
	want, err := hex.DecodeString(value)
	if !ok || err != nil || len(want) != sha256.Size {
		return "", errors.New("更新包缺少有效的 SHA-256 摘要")
	}
	if asset.ID <= 0 || asset.Size <= 0 || asset.Size > 2<<30 {
		return "", errors.New("更新包的 GitHub 附件信息无效")
	}
	body, err := githubGet(ctx, client, releasesAPI+"/assets/"+strconv.FormatInt(asset.ID, 10), "application/octet-stream")
	if err != nil {
		return "", err
	}
	defer body.Close()
	f, err := os.CreateTemp(dir, "release-*.zip")
	if err != nil {
		return "", err
	}
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, h), io.LimitReader(body, asset.Size+1))
	closeErr := f.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	if n != asset.Size || !bytes.Equal(h.Sum(nil), want) {
		os.Remove(f.Name())
		return "", errors.New("更新包大小或 SHA-256 校验失败")
	}
	return f.Name(), nil
}

// Prefer explicitly targeted archives. A single platform-neutral ZIP also
// works for releases that ship one package. Never break ties arbitrarily.
func selectArchive(assets []releaseAsset, goos, arch string) (releaseAsset, error) {
	bestScore, matches := -1, 0
	var chosen releaseAsset
	for _, a := range assets {
		name := strings.ToLower(a.Name)
		if a.State != "uploaded" || !strings.HasSuffix(name, ".zip") {
			continue
		}
		score := archiveScore(name, goos, arch)
		if score < 0 || score < bestScore {
			continue
		}
		if score > bestScore {
			bestScore, matches, chosen = score, 0, a
		}
		matches++
	}
	if matches != 1 {
		return releaseAsset{}, fmt.Errorf("无法为 %s/%s 选出唯一的 ZIP 更新包（匹配 %d 个）", goos, arch, matches)
	}
	return chosen, nil
}

func archiveScore(name, goos, arch string) int {
	name = strings.ReplaceAll(name, "x86_64", "amd64")
	platform, cpu := "", ""
	for _, token := range strings.FieldsFunc(name, func(c rune) bool {
		return c == '-' || c == '_' || c == '.' || c == ' '
	}) {
		switch token {
		case "windows", "linux", "darwin", "freebsd", "openbsd", "netbsd", "android", "ios":
			platform = token
		case "win":
			platform = "windows"
		case "win32":
			platform, cpu = "windows", "386"
		case "win64":
			platform, cpu = "windows", "amd64"
		case "mac", "macos", "osx":
			platform = "darwin"
		case "amd64", "arm64", "386", "arm", "riscv64", "ppc64le", "s390x":
			cpu = token
		case "x64":
			cpu = "amd64"
		case "aarch64":
			cpu = "arm64"
		case "x86", "i386":
			cpu = "386"
		}
	}
	if (platform != "" && platform != goos) || (cpu != "" && cpu != arch) {
		return -1
	}
	score := 0
	if platform != "" {
		score++
	}
	if cpu != "" {
		score++
	}
	return score
}
