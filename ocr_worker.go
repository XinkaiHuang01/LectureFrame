package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
)

type ocrWorker struct {
	cmd    *exec.Cmd
	input  io.WriteCloser
	output *bufio.Reader
}

func startOCRWorker(ctx context.Context, path, data string) (*ocrWorker, error) {
	cmd := mediaCommand(ctx, path, data)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		in.Close()
		out.Close()
		return nil, err
	}
	return &ocrWorker{cmd: cmd, input: in, output: bufio.NewReaderSize(out, 256)}, nil
}

func (w *ocrWorker) read(ctx context.Context, image ocrImage, preset ocrPreset) (string, error) {
	stop := context.AfterFunc(ctx, func() { _ = w.cmd.Process.Kill() })
	defer stop()
	if _, err := fmt.Fprintf(w.input, "%d %d %d\n", image.width, image.height, preset); err != nil {
		return "", err
	}
	if _, err := w.input.Write(image.pixels); err != nil {
		return "", err
	}
	header, err := w.output.ReadSlice('\n')
	if err != nil {
		return "", err
	}
	length, err := strconv.Atoi(string(header[:len(header)-1]))
	if err != nil || length < 0 || length > 1<<20 {
		return "", fmt.Errorf("无效的 OCR 响应长度")
	}
	body := make([]byte, length)
	_, err = io.ReadFull(w.output, body)
	return string(body), err
}

func (w *ocrWorker) close() {
	_ = w.input.Close()
	_ = w.cmd.Process.Kill()
	_ = w.cmd.Wait()
}
