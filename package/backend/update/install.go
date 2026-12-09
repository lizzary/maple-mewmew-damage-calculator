package update

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

//go:embed install.ps1
var windowsInstaller string

//go:embed install.sh
var unixInstaller string

const installerArgument = "--apply-staged-maple-update"

type installPlan struct {
	Executable string
	Payload    string
	WorkingDir string
	Arguments  []string
}

// StartInstaller transfers ownership of a private update directory to the
// installer only after its script has started waiting for this process.
func StartInstaller(ctx context.Context, workDir, payloadDir, executable string) error {
	if !filepath.IsAbs(workDir) || !filepath.IsAbs(executable) {
		return errors.New("update requires absolute working and executable paths")
	}
	if rel, err := filepath.Rel(workDir, payloadDir); err != nil || !filepath.IsLocal(rel) || rel == "." {
		return errors.New("staged payload is outside the update directory")
	}
	if rel, err := filepath.Rel(workDir, executable); err == nil && filepath.IsLocal(rel) {
		return errors.New("installation overlaps temporary update directory")
	}
	helper := filepath.Join(workDir, "installer")
	extension, scriptText := ".sh", unixInstaller
	if runtime.GOOS == "windows" {
		helper += ".exe"
		extension, scriptText = ".ps1", windowsInstaller
	}
	if err := copyInstallFile(executable, helper, 0700); err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	plan := installPlan{executable, payloadDir, cwd, os.Args[1:]}
	data, err := json.Marshal(plan)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(workDir, "install.json"), data, 0600); err != nil {
		return err
	}
	script, err := os.CreateTemp(filepath.Dir(executable), ".maple-update-*"+extension)
	if err != nil {
		return err
	}
	_, writeErr := io.WriteString(script, scriptText)
	if err := errors.Join(writeErr, script.Close()); err != nil {
		os.Remove(script.Name())
		return err
	}
	pid := strconv.Itoa(os.Getpid())
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		shell := filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`)
		cmd = exec.Command(shell, "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-ExecutionPolicy", "Bypass", "-File", script.Name(), pid, workDir, helper)
	} else {
		cmd = exec.Command("/bin/sh", script.Name(), pid, workDir, helper)
	}
	cmd.Dir = filepath.Dir(executable)
	if err := cmd.Start(); err != nil {
		os.Remove(script.Name())
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	waitCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	for {
		select {
		case <-tick.C:
			if _, err := os.Stat(filepath.Join(workDir, "ready")); err == nil {
				return nil
			}
		case err := <-done:
			os.Remove(script.Name())
			return fmt.Errorf("installer stopped before handoff (%v)", err)
		case <-waitCtx.Done():
			cmd.Process.Kill()
			<-done
			os.Remove(script.Name())
			return waitCtx.Err()
		}
	}
}

// RunInstaller dispatches the private subprocess entry point before starting
// the HTTP server. Only the copy next to the staged plan uses this argument.
func RunInstaller() bool {
	if len(os.Args) != 2 || os.Args[1] != installerArgument {
		return false
	}
	if err := runInstallPlan(); err != nil {
		if exe, pathErr := os.Executable(); pathErr == nil {
			_ = os.WriteFile(filepath.Join(filepath.Dir(exe), "install.log"), []byte(err.Error()+"\n"), 0600)
		}
		log.Print(err)
		os.Exit(1)
	}
	return true
}

func runInstallPlan() error {
	helper, err := os.Executable()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(helper), "install.json"))
	if err != nil {
		return err
	}
	var plan installPlan
	if err := json.Unmarshal(data, &plan); err != nil {
		return err
	}
	restart := func() error {
		cmd := exec.Command(plan.Executable, plan.Arguments...)
		cmd.Dir = plan.WorkingDir
		cmd.SysProcAttr = ownConsole()
		if err := cmd.Start(); err != nil {
			return err
		}
		_ = cmd.Process.Release()
		return nil
	}
	return applyFiles(plan.Payload, filepath.Dir(plan.Executable), restart)
}

type installChange struct {
	path   string
	backup string
}

func applyFiles(payload, target string, restart func() error) error {
	// Backups stay on the installation volume so renames also work when
	// the OS temp directory is on a different drive.
	backup, err := os.MkdirTemp(target, ".maple-backup-*")
	if err != nil {
		return errors.Join(err, restart())
	}
	var changes []installChange
	err = filepath.WalkDir(payload, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || path == payload {
			return walkErr
		}
		rel, err := filepath.Rel(payload, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(target, rel)
		if dst == backup {
			return errors.New("release file collides with backup directory")
		}
		old, err := os.Lstat(dst)
		exists := err == nil
		if !exists && !os.IsNotExist(err) {
			return err
		}
		if entry.IsDir() {
			if exists {
				if !old.IsDir() || old.Mode()&os.ModeSymlink != 0 {
					return fmt.Errorf("cannot merge directory with %s", dst)
				}
				return nil
			}
			if err := os.Mkdir(dst, 0755); err != nil {
				return err
			}
			changes = append(changes, installChange{path: dst})
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || (exists && !old.Mode().IsRegular()) {
			return fmt.Errorf("cannot replace non-regular file %s", dst)
		}
		change := installChange{path: dst}
		if exists {
			change.backup = filepath.Join(backup, strconv.Itoa(len(changes)))
			if err := os.Rename(dst, change.backup); err != nil {
				return err
			}
		}
		// Register the undo before copying: a failed write may be partial.
		changes = append(changes, change)
		return copyInstallFile(path, dst, info.Mode().Perm())
	})
	if err == nil {
		err = restart()
	}
	if err != nil {
		var rollbackErr error
		for i := len(changes) - 1; i >= 0; i-- {
			c := changes[i]
			if removeErr := os.Remove(c.path); removeErr != nil && !os.IsNotExist(removeErr) {
				rollbackErr = errors.Join(rollbackErr, removeErr)
				continue
			}
			if c.backup != "" {
				rollbackErr = errors.Join(rollbackErr, os.Rename(c.backup, c.path))
			}
		}
		if rollbackErr != nil {
			return errors.Join(err, fmt.Errorf("rollback incomplete, backups at %s: %w", backup, rollbackErr))
		}
		err = errors.Join(err, restart())
	}
	return errors.Join(err, os.RemoveAll(backup))
}

func copyInstallFile(src, dst string, mode fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}
