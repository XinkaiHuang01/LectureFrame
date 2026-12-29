package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

func trashAfterExport(path string, original os.FileInfo, move func(string) error) error {
	now, err := os.Lstat(path)
	if err != nil || !original.Mode().IsRegular() || !now.Mode().IsRegular() ||
		!os.SameFile(original, now) || original.Size() != now.Size() || !original.ModTime().Equal(now.ModTime()) {
		return errors.New("PDF 已保存。原录像已变化或是链接，已跳过移至" + trashName() + "。")
	}
	if err := move(path); err != nil {
		return fmt.Errorf("PDF 已保存，原录像移动失败：%w", err)
	}
	return nil
}

type savedPDF struct {
	path     string
	original os.FileInfo
}

func checkDestination(input, output string) error {
	if !strings.EqualFold(filepath.Ext(output), ".pdf") {
		return errors.New("请使用 .pdf 扩展名保存。")
	}
	if dest, err := os.Stat(output); err == nil {
		src, err := os.Stat(input)
		if err != nil {
			return err
		}
		if os.SameFile(src, dest) {
			return errors.New("导出路径指向原录像，请选择其他位置。")
		}
	}
	return nil
}

func (s *studio) exportPDF(trash bool) {
	if !s.editable() {
		return
	}
	r := s.active
	v := r.video
	pages, err := r.exportPages()
	if err != nil {
		s.failed(err)
		return
	}
	parent := s.win
	ctx := s.startTask("正在导出 PDF")
	async(s, func() (savedPDF, error) {
		source, err := os.Lstat(v.Path)
		if err != nil {
			return savedPDF{}, fmt.Errorf("无法访问原录像，%w", err)
		}
		name := strings.TrimSuffix(v.Name, filepath.Ext(v.Name)) + ".pdf"
		path, err := s.saveAs(mygo.SaveDialogOptions{Parent: parent, Title: "导出 PDF", DefaultPath: filepath.Join(filepath.Dir(v.Path), name),
			ButtonLabel: "保存 PDF", Filters: []mygo.FileFilter{{Name: "PDF", Extensions: []string{"pdf"}}}, CreateDirectories: true})
		if err != nil || path == "" {
			return savedPDF{}, err
		}
		if err = checkDestination(v.Path, path); err != nil {
			return savedPDF{}, err
		}
		err = writePDFProgress(ctx, s.media, path, v, pages, func(done int) { s.percent.Store(int32(100 * done / len(pages))) })
		return savedPDF{path, source}, err
	}, func(result savedPDF, err error) {
		s.finishTask()
		if err != nil {
			s.failed(err)
			return
		}
		if result.path == "" {
			return
		}
		r.Exported = result.path
		r.Dirty = false
		msg := fmt.Sprintf("已保存 %d 页 PDF。", len(pages))
		if trash {
			if err := trashAfterExport(v.Path, result.original, mygo.Shell.TrashItem); err != nil {
				s.failed(err)
				s.notice.Action = "显示文件"
				s.notice.OnAction = func() { mygo.Shell.ShowItemInFolder(result.path) }
				return
			}
			r.Trashed = true
			s.preview.clear()
			s.thumbs.clear()
			msg += "原录像已移至" + trashName() + "。"
		}
		s.say(msg)
		s.notice.Action = "显示文件"
		s.notice.OnAction = func() { mygo.Shell.ShowItemInFolder(result.path) }
	})
}
