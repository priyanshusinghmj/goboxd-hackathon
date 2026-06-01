package handler

import (
	"bytes"
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Job struct {
	Request RunRequest
	Result  chan interface{}
}

var JobQueue chan Job

func InitWorkerPool(maxWorkers int, queueSize int) {
	JobQueue = make(chan Job, queueSize)
	for i := 1; i <= maxWorkers; i++ {
		go func(id int) {
			for job := range JobQueue {
				res := executeJob(job.Request)
				job.Result <- res
			}
		}(i)
	}
}

func executeJob(req RunRequest) map[string]interface{} {
	var targetLang config.LanguageConfig
	for _, lang := range AppConfig.Languages {
		if lang.ID == req.Language {
			targetLang = lang
			break
		}
	}

	tmpDir, _ := os.MkdirTemp("", "goboxd-*")
	defer os.RemoveAll(tmpDir)

	srcPath := filepath.Join(tmpDir, targetLang.SourceFilename)
	os.WriteFile(srcPath, []byte(req.Source), 0644)

	args := make([]string, len(targetLang.Run.Args))
	for i, arg := range targetLang.Run.Args {
		args[i] = strings.ReplaceAll(arg, "{{source}}", targetLang.SourceFilename)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(targetLang.Run.Limits.WallTimeS)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, targetLang.Run.Cmd, args...)
	cmd.Dir = tmpDir

	var outB, errB bytes.Buffer
	cmd.Stdout = &outB
	cmd.Stderr = &errB

	cmd.Run()

	return map[string]interface{}{
		"status": "completed",
		"stdout": outB.String(),
		"stderr": errB.String(),
	}
}